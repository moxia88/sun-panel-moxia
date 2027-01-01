package panel

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sun-panel/api/api_v1/common/apiData/commonApiStructs"
	"sun-panel/api/api_v1/common/apiData/panelApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/lib/cmn"
	"sun-panel/lib/iconColors"
	"sun-panel/lib/siteFavicon"
	"sun-panel/lib/sucaiIcons"
	"sun-panel/models"
	"sun-panel/models/datatype"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

type ItemIcon struct {
}

// normalizeItemIcon prepares the JSON-backed fields for storage and removes
// blank/duplicate additional links. The primary Url/LanUrl stay untouched.
func normalizeItemIcon(item *models.ItemIcon) {
	item.Title = strings.TrimSpace(item.Title)
	item.Url = strings.TrimSpace(item.Url)
	item.LanUrl = strings.TrimSpace(item.LanUrl)

	if encoded, err := json.Marshal(item.Icon); err == nil {
		item.IconJson = string(encoded)
	}

	seen := map[string]bool{}
	if item.Url != "" {
		seen[strings.ToLower(item.Url)] = true
	}
	urls := make([]datatype.ItemIconUrl, 0, len(item.Urls))
	for _, link := range item.Urls {
		link.Name = strings.TrimSpace(link.Name)
		link.Url = strings.TrimSpace(link.Url)
		link.LanUrl = strings.TrimSpace(link.LanUrl)
		if link.Url == "" && link.LanUrl == "" {
			continue
		}
		key := strings.ToLower(link.Url + "\x00" + link.LanUrl)
		if seen[key] || (link.Url != "" && seen[strings.ToLower(link.Url)] && link.LanUrl == "") {
			continue
		}
		seen[key] = true
		if link.Name == "" {
			link.Name = fmt.Sprintf("备用链接%d", len(urls)+1)
		}
		urls = append(urls, link)
	}
	// Tags: trim, drop blanks, de-duplicate (case-insensitive).
	tagSeen := map[string]bool{}
	tags := make([]string, 0, len(item.Tags))
	for _, tag := range item.Tags {
		tag = strings.TrimSpace(tag)
		if tag == "" || tagSeen[strings.ToLower(tag)] {
			continue
		}
		tagSeen[strings.ToLower(tag)] = true
		tags = append(tags, tag)
	}
	item.Tags = tags
	if len(tags) == 0 {
		item.TagsJson = ""
	} else if encoded, err := json.Marshal(tags); err == nil {
		item.TagsJson = string(encoded)
	}

	item.Urls = urls
	if len(urls) == 0 {
		item.UrlsJson = ""
	} else if encoded, err := json.Marshal(urls); err == nil {
		item.UrlsJson = string(encoded)
	}
}

func decodeItemIcon(item *models.ItemIcon) {
	_ = json.Unmarshal([]byte(item.IconJson), &item.Icon)
	item.Urls = nil
	if strings.TrimSpace(item.UrlsJson) != "" {
		_ = json.Unmarshal([]byte(item.UrlsJson), &item.Urls)
	}
	item.Tags = nil
	if strings.TrimSpace(item.TagsJson) != "" {
		_ = json.Unmarshal([]byte(item.TagsJson), &item.Tags)
	}
}

func (a *ItemIcon) Edit(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := models.ItemIcon{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if req.ItemIconGroupId == 0 {
		apiReturn.ErrorParamFomat(c, "Group is mandatory")
		return
	}

	req.UserId = userInfo.ID
	normalizeItemIcon(&req)

	if req.ID != 0 {
		updateField := []string{"IconJson", "Title", "Url", "LanUrl", "UrlsJson", "TagsJson", "Description", "OpenMethod", "ItemIconGroupId"}
		if req.Sort != 0 {
			updateField = append(updateField, "Sort")
		}
		result := global.Db.Model(&models.ItemIcon{}).
			Select(updateField).
			Where("id=? AND user_id=?", req.ID, userInfo.ID).
			Updates(&req)
		if result.Error != nil {
			apiReturn.ErrorDatabase(c, result.Error.Error())
			return
		}
		if result.RowsAffected == 0 {
			apiReturn.Error(c, "item not found")
			return
		}
	} else {
		if req.Sort == 0 {
			req.Sort = 9999
		}
		if err := global.Db.Create(&req).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
	}

	apiReturn.SuccessData(c, req)
}

// AddMultiple adds many icons in one request (used by JSON/HTML import).
func (a *ItemIcon) AddMultiple(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := []models.ItemIcon{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	for i := range req {
		if req[i].ItemIconGroupId == 0 {
			apiReturn.ErrorParamFomat(c, "Group is mandatory")
			return
		}
		req[i].ID = 0
		req[i].UserId = userInfo.ID
		if req[i].Sort == 0 {
			req[i].Sort = 9999
		}
		normalizeItemIcon(&req[i])
	}

	if len(req) > 0 {
		if err := global.Db.Create(&req).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
	}
	apiReturn.SuccessData(c, req)
}

func (a *ItemIcon) GetListByGroupId(c *gin.Context) {
	req := models.ItemIcon{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	userInfo, _ := base.GetCurrentUserInfo(c)
	itemIcons := []models.ItemIcon{}
	if err := global.Db.Order("sort ,created_at").Find(&itemIcons, "item_icon_group_id = ? AND user_id=?", req.ItemIconGroupId, userInfo.ID).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	for i := range itemIcons {
		decodeItemIcon(&itemIcons[i])
	}
	apiReturn.SuccessListData(c, itemIcons, 0)
}

func (a *ItemIcon) Deletes(c *gin.Context) {
	req := commonApiStructs.RequestDeleteIds[uint]{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	userInfo, _ := base.GetCurrentUserInfo(c)
	if err := global.Db.Delete(&models.ItemIcon{}, "id in ? AND user_id=?", req.Ids, userInfo.ID).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.Success(c)
}

func (a *ItemIcon) SaveSort(c *gin.Context) {
	req := panelApiStructs.ItemIconSaveSortRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	userInfo, _ := base.GetCurrentUserInfo(c)
	transactionErr := global.Db.Transaction(func(tx *gorm.DB) error {
		for _, v := range req.SortItems {
			if err := tx.Model(&models.ItemIcon{}).Where("user_id=? AND id=? AND item_icon_group_id=?", userInfo.ID, v.Id, req.ItemIconGroupId).Update("sort", v.Sort).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if transactionErr != nil {
		apiReturn.ErrorDatabase(c, transactionErr.Error())
		return
	}
	apiReturn.Success(c)
}

// GetSiteFavicon tries, in order: icons declared by the site, the site's
// /favicon.ico, then DuckDuckGo and Google favicon services (public hosts
// only). The first downloadable image is cached on this server. If every
// download fails but a third-party URL exists, that URL is returned so the
// browser can still display an icon.
func (a *ItemIcon) GetSiteFavicon(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := panelApiStructs.ItemIconGetSiteFaviconReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	siteURL, err := siteFavicon.NormalizeSiteURL(req.Url)
	if err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}
	candidates, err := siteFavicon.FaviconCandidates(siteURL.String())
	if err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}

	configUpload := global.Config.GetValueString("base", "source_path")
	now := time.Now()
	savePath := filepath.Join(configUpload, fmt.Sprintf("%d", now.Year()), fmt.Sprintf("%d", int(now.Month())), fmt.Sprintf("%d", now.Day()))
	if err := os.MkdirAll(savePath, 0o755); err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}

	var lastErr error
	for _, candidate := range candidates {
		imgInfo, downloadErr := siteFavicon.DownloadImage(candidate, savePath, 1024*1024)
		if downloadErr != nil {
			lastErr = downloadErr
			global.Logger.Debug("favicon candidate failed:", candidate, downloadErr)
			continue
		}
		fileName := imgInfo.Name()
		_ = imgInfo.Close()

		mFile := models.File{}
		if _, err := mFile.AddFile(userInfo.ID, siteURL.Host, filepath.Ext(fileName), fileName); err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		resp := panelApiStructs.ItemIconGetSiteFaviconResp{IconUrl: "/" + filepath.ToSlash(strings.TrimPrefix(fileName, "./"))}
		apiReturn.SuccessData(c, resp)
		return
	}

	// Downloading failed (for example the server cannot reach the icon CDN),
	// but a public third-party icon URL can still be hot-linked by the browser.
	if thirdParty := siteFavicon.ThirdPartyFaviconURLs(siteURL.Hostname()); len(thirdParty) > 0 {
		// Google is last because it returns a generic globe image even for
		// unknown domains, whereas DuckDuckGo may return an empty body.
		resp := panelApiStructs.ItemIconGetSiteFaviconResp{IconUrl: thirdParty[len(thirdParty)-1]}
		apiReturn.SuccessData(c, resp)
		return
	}
	if lastErr != nil {
		apiReturn.Error(c, "acquisition failed: "+lastErr.Error())
		return
	}
	apiReturn.Error(c, "acquisition failed: favicon not found")
}

// GetSiteFaviconCandidates returns every icon choice for a site (declared
// icons, /favicon.ico, DuckDuckGo, Google) so the user can pick one instead
// of always getting the first downloadable candidate.
func (a *ItemIcon) GetSiteFaviconCandidates(c *gin.Context) {
	req := panelApiStructs.ItemIconGetSiteFaviconReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	siteURL, err := siteFavicon.NormalizeSiteURL(req.Url)
	if err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}
	candidates, err := siteFavicon.VerifiedFaviconCandidates(siteURL.String())
	if err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}
	if len(candidates) == 0 {
		apiReturn.Error(c, "acquisition failed: favicon not found")
		return
	}
	type candidate struct {
		Url    string `json:"url"`
		Source string `json:"source"`
	}
	list := []candidate{}
	for _, u := range candidates {
		source := "site"
		switch {
		case strings.Contains(u, "icons.duckduckgo.com"):
			source = "DuckDuckGo"
		case strings.Contains(u, "google.com/s2/favicons"):
			source = "Google"
		case strings.HasSuffix(u, "/favicon.ico"):
			source = "favicon.ico"
		}
		list = append(list, candidate{Url: u, Source: source})
	}
	apiReturn.SuccessData(c, gin.H{"list": list})
}

// DownloadSiteFavicon caches one user-chosen candidate icon on this server.
func (a *ItemIcon) DownloadSiteFavicon(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := panelApiStructs.ItemIconGetSiteFaviconReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if !siteFavicon.IsHTTPURL(req.Url) {
		apiReturn.Error(c, "acquisition failed: unsupported url")
		return
	}
	configUpload := global.Config.GetValueString("base", "source_path")
	now := time.Now()
	savePath := filepath.Join(configUpload, fmt.Sprintf("%d", now.Year()), fmt.Sprintf("%d", int(now.Month())), fmt.Sprintf("%d", now.Day()))
	if err := os.MkdirAll(savePath, 0o755); err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}
	imgInfo, err := siteFavicon.DownloadImage(req.Url, savePath, 1024*1024)
	if err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}
	fileName := imgInfo.Name()
	_ = imgInfo.Close()
	mFile := models.File{}
	if _, err := mFile.AddFile(userInfo.ID, "favicon", filepath.Ext(fileName), fileName); err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, panelApiStructs.ItemIconGetSiteFaviconResp{
		IconUrl: "/" + filepath.ToSlash(strings.TrimPrefix(fileName, "./")),
	})
}


// GetIconColors extracts dominant/palette colours from an icon on the
// server, for cross-origin icons the browser canvas cannot read.
func (a *ItemIcon) GetIconColors(c *gin.Context) {
	var req struct {
		Url string `json:"url"`
	}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := iconColors.Fetch(req.Url)
	if err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}
	dominant, palette, err := iconColors.Extract(data)
	if err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"dominant": dominant, "palette": palette})
}



// CheckDuplicate lists the user's existing cards whose primary/alternate
// link shares the given URL's hostname (www. stripped), so the UI can warn
// before adding the same site twice.
func (a *ItemIcon) CheckDuplicate(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	var req struct {
		Url       string `json:"url"`
		ExcludeId uint   `json:"excludeId"`
	}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	hostOf := func(raw string) string {
		raw = strings.TrimSpace(raw)
		if !strings.Contains(raw, "://") {
			raw = "https://" + raw
		}
		u, err := url.Parse(raw)
		if err != nil {
			return ""
		}
		return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	}
	target := hostOf(req.Url)
	if target == "" {
		apiReturn.SuccessData(c, gin.H{"list": []any{}})
		return
	}
	var items []models.ItemIcon
	global.Db.Where("user_id=?", userInfo.ID).Find(&items)
	type dup struct {
		Id              uint   `json:"id"`
		Title           string `json:"title"`
		Url             string `json:"url"`
		ItemIconGroupId int    `json:"itemIconGroupId"`
		Exact           bool   `json:"exact"`
	}
	list := []dup{}
	normalize := func(raw string) string {
		return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "/")
	}
	for _, it := range items {
		if req.ExcludeId != 0 && it.ID == req.ExcludeId {
			continue
		}
		matched := hostOf(it.Url) == target || hostOf(it.LanUrl) == target
		exact := normalize(it.Url) == normalize(req.Url)
		if !matched {
			var urls []datatype.ItemIconUrl
			json.Unmarshal([]byte(it.UrlsJson), &urls)
			for _, u := range urls {
				if hostOf(u.Url) == target || hostOf(u.LanUrl) == target {
					matched = true
				}
				if normalize(u.Url) == normalize(req.Url) {
					exact = true
				}
			}
		}
		if matched {
			list = append(list, dup{Id: it.ID, Title: it.Title, Url: it.Url, ItemIconGroupId: it.ItemIconGroupId, Exact: exact})
		}
	}
	apiReturn.SuccessData(c, gin.H{"list": list})
}

// GetSiteTitle fetches a page title (and description) for auto-filling.
func (a *ItemIcon) GetSiteTitle(c *gin.Context) {
	var req struct {
		Url string `json:"url"`
	}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	title, desc, err := siteFavicon.FetchSiteTitle(req.Url)
	if err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"title": title, "description": desc})
}

// SearchSucaiIcons searches the public sucai999 (菜鸟图标) icon library.
func (a *ItemIcon) SearchSucaiIcons(c *gin.Context) {
	var req struct {
		Keyword string `json:"keyword"`
	}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	icons, err := sucaiIcons.Search(req.Keyword)
	if err != nil {
		apiReturn.Error(c, "search failed: "+err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"list": icons})
}

// SaveSucaiIcon caches one sucai999 icon's SVG on this server.
func (a *ItemIcon) SaveSucaiIcon(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	var req struct {
		ID string `json:"id"`
	}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	svg, _, err := sucaiIcons.FetchSVG(req.ID)
	if err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}
	configUpload := global.Config.GetValueString("base", "source_path")
	now := time.Now()
	savePath := filepath.Join(configUpload, fmt.Sprintf("%d", now.Year()), fmt.Sprintf("%d", int(now.Month())), fmt.Sprintf("%d", now.Day()))
	if err := os.MkdirAll(savePath, 0o755); err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}
	fileName := filepath.Join(savePath, cmn.Md5("sucai999-"+req.ID+time.Now().String())+".svg")
	if err := os.WriteFile(fileName, []byte(svg), 0o644); err != nil {
		apiReturn.Error(c, "acquisition failed: "+err.Error())
		return
	}
	mFile := models.File{}
	if _, err := mFile.AddFile(userInfo.ID, "sucai999", ".svg", fileName); err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, panelApiStructs.ItemIconGetSiteFaviconResp{
		IconUrl: "/" + filepath.ToSlash(strings.TrimPrefix(fileName, "./")),
	})
}

// SearchIcons8Icons searches igoutu.cn (Icons8) icons.
func (a *ItemIcon) SearchIcons8Icons(c *gin.Context) {
	var req struct {
		Keyword string `json:"keyword"`
	}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	icons, err := sucaiIcons.SearchIcons8(req.Keyword)
	if err != nil {
		apiReturn.Error(c, "search failed: "+err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"list": icons})
}

// SearchIconifyIcons proxies Iconify search server-side with embedded
// data-URI previews so the grid renders on networks that cannot reach
// api.iconify.design from the browser.
func (a *ItemIcon) SearchIconifyIcons(c *gin.Context) {
	var req struct {
		Keyword string `json:"keyword"`
	}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	icons, err := sucaiIcons.SearchIconify(req.Keyword)
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"list": icons})
}

func flaticonKeyOf(userID uint) string {
	cfg := models.UserConfig{}
	if err := global.Db.First(&cfg, "user_id=?", userID).Error; err != nil {
		return ""
	}
	return cfg.FlaticonApiKey
}

func maskKey(key string) string {
	if key == "" {
		return ""
	}
	if len(key) <= 8 {
		return "****"
	}
	return key[:4] + "****" + key[len(key)-4:]
}

// FlaticonKeyStatus reports whether a key is configured (masked only).
func (a *ItemIcon) FlaticonKeyStatus(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	key := flaticonKeyOf(userInfo.ID)
	apiReturn.SuccessData(c, gin.H{"configured": key != "", "masked": maskKey(key)})
}

// SetFlaticonKey saves (or clears, when empty) the user's Flaticon API key.
func (a *ItemIcon) SetFlaticonKey(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	var req struct {
		ApiKey string `json:"apiKey"`
	}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	key := strings.TrimSpace(req.ApiKey)
	cfg := models.UserConfig{}
	if err := global.Db.First(&cfg, "user_id=?", userInfo.ID).Error; err != nil {
		cfg = models.UserConfig{UserId: userInfo.ID, FlaticonApiKey: key, PanelJson: "{}", SearchEngineJson: "{}"}
		if err := global.Db.Create(&cfg).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
	} else if err := global.Db.Model(&models.UserConfig{}).Where("user_id=?", userInfo.ID).Update("FlaticonApiKey", key).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"configured": key != "", "masked": maskKey(key)})
}

// SearchFlaticonIcons searches Flaticon with the user's own API key.
func (a *ItemIcon) SearchFlaticonIcons(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	var req struct {
		Keyword string `json:"keyword"`
	}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	icons, err := sucaiIcons.SearchFlaticon(flaticonKeyOf(userInfo.ID), req.Keyword)
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"list": icons})
}

// FillMissingIcons fetches a favicon for every card of the current user that
// has no image icon yet (text/empty icon, e.g. after a JSON import).
// dryRun only reports counts. Icons are fetched concurrently with per-host
// de-duplication; existing background/font/scale settings are preserved.
func (a *ItemIcon) FillMissingIcons(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	var req struct {
		DryRun bool `json:"dryRun"`
		Force  bool `json:"force"`
	}
	_ = c.ShouldBindBodyWith(&req, binding.JSON)

	var items []models.ItemIcon
	if err := global.Db.Where("user_id=?", userInfo.ID).Find(&items).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	missing := []models.ItemIcon{}
	for _, it := range items {
		decodeItemIcon(&it)
		src := strings.TrimSpace(it.Icon.Src)
		// Broken local icon (e.g. imported JSON pointing at uploads that do
		// not exist on this server) renders as a fallback letter: count it.
		brokenLocal := false
		if strings.HasPrefix(src, "/uploads/") || strings.HasPrefix(src, "uploads/") {
			if _, err := os.Stat(strings.TrimPrefix(src, "/")); err != nil {
				brokenLocal = true
			}
		}
		if req.Force || (it.Icon.ItemType != 2 && it.Icon.ItemType != 3) || src == "" || brokenLocal {
			if strings.TrimSpace(it.Url) != "" || strings.TrimSpace(it.LanUrl) != "" {
				missing = append(missing, it)
			}
		}
	}
	result := gin.H{"total": len(items), "missing": len(missing), "filled": 0, "failed": 0, "failedTitles": []string{}}
	if req.DryRun || len(missing) == 0 {
		apiReturn.SuccessData(c, result)
		return
	}

	type outcome struct {
		item  models.ItemIcon
		icon  string
		err   error
	}
	// De-duplicate by host so mirror cards share one fetch.
	hosts := map[string][]models.ItemIcon{}
	order := []string{}
	for _, it := range missing {
		u := it.Url
		if u == "" {
			u = it.LanUrl
		}
		host := u
		if parsed, err := url.Parse(u); err == nil && parsed.Host != "" {
			host = parsed.Host
		}
		if _, ok := hosts[host]; !ok {
			order = append(order, host)
		}
		hosts[host] = append(hosts[host], it)
	}
	sem := make(chan struct{}, 8)
	done := make(chan outcome, len(order))
	for _, host := range order {
		go func(host string) {
			sem <- struct{}{}
			defer func() { <-sem }()
			first := hosts[host][0]
			u := first.Url
			if u == "" {
				u = first.LanUrl
			}
			icon, err := fetchAndCacheFavicon(userInfo.ID, u)
			done <- outcome{item: first, icon: icon, err: err}
		}(host)
	}
	filled, failed := 0, 0
	failedTitles := []string{}
	for range order {
		o := <-done
		host := o.item.Url
		if host == "" {
			host = o.item.LanUrl
		}
		if parsed, err := url.Parse(host); err == nil && parsed.Host != "" {
			host = parsed.Host
		}
		for _, it := range hosts[host] {
			if o.err != nil || o.icon == "" {
				failed++
				if len(failedTitles) < 50 {
					failedTitles = append(failedTitles, it.Title)
				}
				continue
			}
			it.Icon.ItemType = 2
			it.Icon.Src = o.icon
			normalizeItemIcon(&it)
			if err := global.Db.Model(&models.ItemIcon{}).Where("id=? AND user_id=?", it.ID, userInfo.ID).Update("IconJson", it.IconJson).Error; err != nil {
				failed++
				continue
			}
			filled++
		}
	}
	result["filled"] = filled
	result["failed"] = failed
	result["failedTitles"] = failedTitles
	apiReturn.SuccessData(c, result)
}

// fetchAndCacheFavicon mirrors GetSiteFavicon: site icon first, third-party
// hot-link as fallback for public hosts.
func fetchAndCacheFavicon(userID uint, rawURL string) (string, error) {
	siteURL, err := siteFavicon.NormalizeSiteURL(rawURL)
	if err != nil {
		return "", err
	}
	candidates, err := siteFavicon.FaviconCandidates(siteURL.String())
	if err != nil {
		return "", err
	}
	configUpload := global.Config.GetValueString("base", "source_path")
	now := time.Now()
	savePath := filepath.Join(configUpload, fmt.Sprintf("%d", now.Year()), fmt.Sprintf("%d", int(now.Month())), fmt.Sprintf("%d", now.Day()))
	if err := os.MkdirAll(savePath, 0o755); err != nil {
		return "", err
	}
	var lastErr error
	for _, candidate := range candidates {
		imgInfo, downloadErr := siteFavicon.DownloadImage(candidate, savePath, 1024*1024)
		if downloadErr != nil {
			lastErr = downloadErr
			continue
		}
		fileName := imgInfo.Name()
		_ = imgInfo.Close()
		mFile := models.File{}
		if _, err := mFile.AddFile(userID, siteURL.Host, filepath.Ext(fileName), fileName); err != nil {
			return "", err
		}
		return "/" + filepath.ToSlash(strings.TrimPrefix(fileName, "./")), nil
	}
	if thirdParty := siteFavicon.ThirdPartyFaviconURLs(siteURL.Hostname()); len(thirdParty) > 0 {
		return thirdParty[len(thirdParty)-1], nil
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", fmt.Errorf("favicon not found")
}
