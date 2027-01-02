package panel

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sun-panel/api/api_v1/common/apiData/commonApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/models"
	"sun-panel/models/datatype"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

// RecordClick increments a card's click counter (for the 常用 group).
func (a *ItemIcon) RecordClick(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	var req struct {
		Id uint `json:"id"`
	}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil || req.Id == 0 {
		apiReturn.ErrorParamFomat(c, "id is mandatory")
		return
	}
	res := global.Db.Model(&models.ItemIcon{}).
		Where("id=? AND user_id=?", req.Id, userInfo.ID).
		UpdateColumn("click_count", gorm.Expr("click_count + 1"))
	if res.Error != nil {
		apiReturn.ErrorDatabase(c, res.Error.Error())
		return
	}
	// RowsAffected==0 (unknown/other user's id) still succeeds: do not
	// leak whether the card exists.
	apiReturn.Success(c)
}

type linkCheckResult struct {
	ItemId   uint   `json:"itemId"`
	Title    string `json:"title"`
	Name     string `json:"name"`
	Url      string `json:"url"`
	Status   int    `json:"status"`
	Ms       int64  `json:"ms"`
	Ok       bool   `json:"ok"`
	Slow     bool   `json:"slow"`
	Error    string `json:"error,omitempty"`
	FinalUrl string `json:"finalUrl,omitempty"`
}

// outboundSem bounds total concurrent outbound probes/fetches across
// all requests (link checks + icon filling), so several users starting
// bulk jobs at once cannot exhaust sockets/file descriptors on a NAS.
var outboundSem = make(chan struct{}, 32)

func acquireOutbound(ctx context.Context) (func(), error) {
	select {
	case outboundSem <- struct{}{}:
		return func() { <-outboundSem }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// acquireOutboundRequest is the single-icon-endpoint wrapper: a 30s
// whole-request deadline plus one outbound slot, so a burst of icon
// fetches/searches from several users queues on the same bound as the
// bulk jobs instead of opening unbounded sockets. The caller must
// defer the returned release (which also cancels the context).
func acquireOutboundRequest(c *gin.Context) (context.Context, func(), error) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	release, err := acquireOutbound(ctx)
	if err != nil {
		cancel()
		return nil, nil, err
	}
	return ctx, func() { release(); cancel() }, nil
}

// iconColorsSem bounds concurrent colour extraction (CPU-bound decode
// of up to 16MP images) to 2, independent of the outbound bound.
var iconColorsSem = make(chan struct{}, 2)

func acquireIconColors(ctx context.Context) (func(), error) {
	select {
	case iconColorsSem <- struct{}{}:
		return func() { <-iconColorsSem }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// faviconNegCache remembers per-host favicon failures for 60s: a dead
// or icon-less site otherwise re-runs the whole candidate ladder
// (page fetch + up to 16 downloads) on every click / fill attempt.
// Successes are never cached, so a site that gains/changes its icon is
// picked up on the next fetch. Bounded: expired entries are swept on
// insert and the map is hard-capped.
const (
	faviconNegTTL = 60 * time.Second
	faviconNegMax = 512
)

type faviconNegEntry struct {
	err string
	exp time.Time
}

var faviconNeg = struct {
	sync.Mutex
	m map[string]faviconNegEntry
}{m: map[string]faviconNegEntry{}}

func faviconNegLookup(host string) error {
	if host == "" {
		return nil
	}
	faviconNeg.Lock()
	defer faviconNeg.Unlock()
	e, ok := faviconNeg.m[host]
	if !ok {
		return nil
	}
	if time.Now().After(e.exp) {
		delete(faviconNeg.m, host)
		return nil
	}
	return errors.New(e.err)
}

func faviconNegStore(host string, err error) {
	if host == "" || err == nil {
		return
	}
	faviconNeg.Lock()
	defer faviconNeg.Unlock()
	now := time.Now()
	if len(faviconNeg.m) >= faviconNegMax {
		for k, e := range faviconNeg.m {
			if now.After(e.exp) {
				delete(faviconNeg.m, k)
			}
		}
		for len(faviconNeg.m) >= faviconNegMax {
			for k := range faviconNeg.m {
				delete(faviconNeg.m, k)
				break
			}
		}
	}
	faviconNeg.m[host] = faviconNegEntry{err: err.Error(), exp: now.Add(faviconNegTTL)}
}

func errFaviconNegCached(host string, err error) error {
	return fmt.Errorf("%s (cached failure for %s, retry in up to 60s)", err.Error(), host)
}

func probeLink(ctx context.Context, client *http.Client, rawURL string) (int, string, error) {
	for _, method := range []string{http.MethodHead, http.MethodGet} {
		req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
		if err != nil {
			return 0, "", err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Sun-Panel-LinkCheck/1.0)")
		resp, err := client.Do(req)
		if err != nil {
			if method == http.MethodHead && ctx.Err() == nil {
				continue
			}
			return 0, "", err
		}
		final := resp.Request.URL.String()
		// Drain a bounded prefix so the connection can be reused
		// instead of torn down; a full drain of a huge GET body would
		// defeat the probe.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64*1024))
		resp.Body.Close()
		// Some servers reject HEAD (405/403/501): retry with GET.
		if method == http.MethodHead && (resp.StatusCode == 405 || resp.StatusCode == 403 || resp.StatusCode == 501) {
			continue
		}
		return resp.StatusCode, final, nil
	}
	return 0, "", nil
}

// CheckLinks probes every primary/alternate link of the current user.
// Shared client: a fresh Transport per check leaked idle connections.
var linkCheckClient = &http.Client{
	Timeout: 8 * time.Second,
	Transport: &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: true}, // LAN/self-signed panels
		MaxIdleConns:        64,
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout:     90 * time.Second,
	},
}

func (a *ItemIcon) CheckLinks(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	var items []models.ItemIcon
	if err := global.Db.Order("sort, id").Where("user_id=?", userInfo.ID).Find(&items).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	type job struct {
		item models.ItemIcon
		name string
		url  string
	}
	jobs := []job{}
	for _, it := range items {
		decodeItemIcon(&it)
		if strings.TrimSpace(it.Url) != "" {
			jobs = append(jobs, job{it, it.Title, it.Url})
		}
		for _, link := range it.Urls {
			if strings.TrimSpace(link.Url) != "" {
				jobs = append(jobs, job{it, link.Name, link.Url})
			}
		}
	}
	// Whole-job deadline: per-request timeouts alone let a huge library
	// of dead links run for many minutes.
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Minute)
	defer cancel()
	client := linkCheckClient
	workers := 16
	if global.LowResourceMode {
		workers = 8
	}
	if workers > len(jobs) {
		workers = len(jobs)
	}
	done := make(chan linkCheckResult, len(jobs))
	jobCh := make(chan job)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobCh {
				start := time.Now()
				release, semErr := acquireOutbound(ctx)
				var status int
				var final string
				var err error
				if semErr != nil {
					err = semErr
				} else {
					status, final, err = probeLink(ctx, client, j.url)
					release()
				}
				ms := time.Since(start).Milliseconds()
				r := linkCheckResult{ItemId: j.item.ID, Title: j.item.Title, Name: j.name, Url: j.url, Status: status, Ms: ms, FinalUrl: final}
				if err != nil {
					r.Error = err.Error()
				}
				r.Ok = err == nil && status > 0 && status < 400
				r.Slow = r.Ok && ms > 3000
				done <- r
			}
		}()
	}
	fed := 0
feed:
	for _, j := range jobs {
		select {
		case jobCh <- j:
			fed++
		case <-ctx.Done():
			break feed
		}
	}
	close(jobCh)
	wg.Wait()
	results := make([]linkCheckResult, 0, len(jobs))
	for i := 0; i < fed; i++ {
		results = append(results, <-done)
	}
	// Jobs never started because the deadline hit are reported as
	// timed out instead of silently dropped.
	for _, j := range jobs[fed:] {
		results = append(results, linkCheckResult{
			ItemId: j.item.ID, Title: j.item.Title, Name: j.name, Url: j.url,
			Error: "link check timed out",
		})
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Ok != results[j].Ok {
			return !results[i].Ok // dead first
		}
		return results[i].Ms > results[j].Ms
	})
	dead, slow := 0, 0
	for _, r := range results {
		if !r.Ok {
			dead++
		} else if r.Slow {
			slow++
		}
	}
	apiReturn.SuccessData(c, gin.H{"total": len(results), "dead": dead, "slow": slow, "list": results})
}

func normalizedHost(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

type duplicateGroup struct {
	Host  string            `json:"host"`
	Items []duplicateItem   `json:"items"`
	raw   []models.ItemIcon `json:"-"`
}
type duplicateItem struct {
	Id              uint   `json:"id"`
	Title           string `json:"title"`
	Url             string `json:"url"`
	ItemIconGroupId int    `json:"itemIconGroupId"`
}

func loadDuplicateGroups(userID uint) ([]duplicateGroup, error) {
	var items []models.ItemIcon
	if err := global.Db.Order("sort, id").Where("user_id=?", userID).Find(&items).Error; err != nil {
		return nil, err
	}
	byHost := map[string][]models.ItemIcon{}
	order := []string{}
	for _, it := range items {
		host := normalizedHost(it.Url)
		if host == "" {
			continue
		}
		if _, ok := byHost[host]; !ok {
			order = append(order, host)
		}
		decodeItemIcon(&it)
		byHost[host] = append(byHost[host], it)
	}
	groups := []duplicateGroup{}
	for _, host := range order {
		if len(byHost[host]) < 2 {
			continue
		}
		g := duplicateGroup{Host: host, raw: byHost[host]}
		for _, it := range byHost[host] {
			g.Items = append(g.Items, duplicateItem{Id: it.ID, Title: it.Title, Url: it.Url, ItemIconGroupId: it.ItemIconGroupId})
		}
		groups = append(groups, g)
	}
	return groups, nil
}

// DuplicateGroups lists same-host duplicate cards.
func (a *ItemIcon) DuplicateGroups(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	groups, err := loadDuplicateGroups(userInfo.ID)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	total := 0
	for _, g := range groups {
		total += len(g.Items) - 1
	}
	apiReturn.SuccessData(c, gin.H{"groups": groups, "groupCount": len(groups), "extraCount": total})
}

// MergeDuplicates keeps the first card of each duplicate group (or only the
// given host), folds the others' links/tags/clicks into it, deletes them.
func (a *ItemIcon) MergeDuplicates(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	var req struct {
		Host string `json:"host"`
	}
	_ = c.ShouldBindBodyWith(&req, binding.JSON)
	groups, err := loadDuplicateGroups(userInfo.ID)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	mergedGroups, removed := 0, 0
	err = global.Db.Transaction(func(tx *gorm.DB) error {
		for _, g := range groups {
			if req.Host != "" && g.Host != req.Host {
				continue
			}
			keep := g.raw[0]
			for _, other := range g.raw[1:] {
				name := other.Title
				if name == "" || name == keep.Title {
					name = g.Host
				}
				keep.Urls = append(keep.Urls, datatype.ItemIconUrl{Name: name, Url: other.Url, LanUrl: other.LanUrl})
				keep.Urls = append(keep.Urls, other.Urls...)
				keep.Tags = append(keep.Tags, other.Tags...)
				keep.ClickCount += other.ClickCount
			}
			normalizeItemIcon(&keep)
			if err := tx.Model(&models.ItemIcon{}).Where("id=? AND user_id=?", keep.ID, userInfo.ID).
				Select("UrlsJson", "TagsJson", "ClickCount").Updates(&keep).Error; err != nil {
				return err
			}
			for _, other := range g.raw[1:] {
				if err := tx.Delete(&models.ItemIcon{}, "id=? AND user_id=?", other.ID, userInfo.ID).Error; err != nil {
					return err
				}
				removed++
			}
			mergedGroups++
		}
		return nil
	})
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"mergedGroups": mergedGroups, "removed": removed})
}

// dedupeSortItems keeps the last occurrence of each id, in the order of
// those last occurrences.
func dedupeSortItems(items []commonApiStructs.SortRequestItem) []commonApiStructs.SortRequestItem {
	last := make(map[uint]int, len(items))
	for i, item := range items {
		last[item.Id] = i
	}
	out := make([]commonApiStructs.SortRequestItem, 0, len(last))
	for i, item := range items {
		if last[item.Id] == i {
			out = append(out, item)
		}
	}
	return out
}
