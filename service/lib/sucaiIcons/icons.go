package sucaiIcons

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// One shared transport/client for all icon-site requests: a fresh
// Transport per search leaked idle connections (no IdleConnTimeout) and
// forced a new TLS handshake every time.
var sharedTransport = &http.Transport{
	Proxy: http.ProxyFromEnvironment,
	DialContext: (&net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
	TLSHandshakeTimeout:   10 * time.Second,
	ResponseHeaderTimeout: 10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
	MaxIdleConns:          32,
	MaxIdleConnsPerHost:   4,
	IdleConnTimeout:       90 * time.Second,
}

var sharedClient = &http.Client{Timeout: 20 * time.Second, Transport: sharedTransport}

const baseURL = "https://icon.sucai999.com"
const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36"

type Icon struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Preview   string `json:"preview"`
	DetailURL string `json:"detailUrl"`
}

func fetchPage(ctx context.Context, pageURL string) (*goquery.Document, error) {
	source := "图标站"
	if strings.Contains(pageURL, "igoutu.cn") {
		source = "igoutu"
	}
	client := sharedClient

	var resp *http.Response
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			// Backoff 1s, then 2s between attempts (ctx-aware).
			select {
			case <-time.After(time.Duration(attempt) * time.Second):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		// Fresh request each attempt: a failed/timed-out request cannot be reused.
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
		if err != nil {
			return nil, fmt.Errorf("%s 请求失败，请稍后再试或先用 Iconify", source)
		}
		req.Header.Set("User-Agent", userAgent)
		req.Header.Set("Accept", "text/html,application/xhtml+xml")
		req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

		resp, err = client.Do(req)
		if err != nil {
			// Network errors (TLS handshake timeout, connection reset, DNS)
			// are transient on these sites: retry instead of giving up.
			lastErr = err
			resp = nil
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			resp.Body.Close()
			resp = nil
			lastErr = fmt.Errorf("http 429")
			continue
		}
		break
	}
	if resp == nil {
		if lastErr != nil && strings.Contains(lastErr.Error(), "429") {
			return nil, fmt.Errorf("%s 请求太频繁被限流，稍等一分钟再搜，或先用 Iconify", source)
		}
		return nil, fmt.Errorf("%s 连接超时，已重试3次，请稍后再试或先用 Iconify", source)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s 返回 HTTP %d，请稍后再试或先用 Iconify", source, resp.StatusCode)
	}
	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return nil, fmt.Errorf("%s 页面读取失败，请稍后再试或先用 Iconify", source)
	}
	return doc, nil
}

// Search queries the public sucai999 (菜鸟图标) search page. The site has no
// public API; results are parsed from its server-rendered search page,
// which needs no login. Only the first page is returned, capped.
func Search(keyword string) ([]Icon, error) {
	return SearchContext(context.Background(), keyword)
}

func SearchContext(ctx context.Context, keyword string) ([]Icon, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return nil, errors.New("keyword is empty")
	}
	if entry, ok := searchCache.get("sucai:"+keyword, 10*time.Minute); ok {
		return entry.icons, entry.err
	}
	searchURL := baseURL + "/s-" + url.PathEscape(keyword) + "-1.html"
	doc, err := fetchPage(ctx, searchURL)
	if err != nil {
		searchCache.put("sucai:"+keyword, cacheEntry{err: err, at: time.Now()})
		return nil, err
	}
	icons := []Icon{}
	doc.Find("li.icon-item").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		if len(icons) >= 48 {
			return false
		}
		id, _ := s.Attr("data-id")
		svg := s.Find(".icon-content svg").First()
		if id == "" || svg.Length() == 0 {
			return true
		}
		svgHTML, htmlErr := goquery.OuterHtml(sanitizeSVG(svg))
		if htmlErr != nil || svgHTML == "" {
			return true
		}
		svgHTML = recolorDark(svgHTML)
		title := strings.TrimSpace(s.Find("a p").First().Text())
		icons = append(icons, Icon{
			ID:        id,
			Title:     title,
			Preview:   "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svgHTML)),
			DetailURL: baseURL + "/detail/" + id + ".html",
		})
		return true
	})
	searchCache.put("sucai:"+keyword, cacheEntry{icons: icons, at: time.Now()})
	return icons, nil
}

// FetchSVG downloads one icon's SVG from its detail page, sanitized.
func FetchSVG(id string) (string, string, error) {
	return FetchSVGContext(context.Background(), id)
}

func FetchSVGContext(ctx context.Context, id string) (string, string, error) {
	if _, err := strconv.Atoi(id); err != nil {
		return "", "", errors.New("invalid icon id")
	}
	doc, err := fetchPage(ctx, baseURL+"/detail/"+id+".html")
	if err != nil {
		return "", "", err
	}
	svg := doc.Find("svg#svg").First()
	if svg.Length() == 0 {
		svg = doc.Find("svg").First()
	}
	if svg.Length() == 0 {
		return "", "", errors.New("svg not found on detail page")
	}
	svgHTML, err := goquery.OuterHtml(sanitizeSVG(svg))
	if err != nil || !strings.Contains(svgHTML, "<svg") {
		return "", "", errors.New("svg not found on detail page")
	}
	if !strings.Contains(svgHTML, "xmlns=") {
		svgHTML = strings.Replace(svgHTML, "<svg", `<svg xmlns="http://www.w3.org/2000/svg"`, 1)
	}
	// Detail pages use currentColor (black as an <img>) and a fixed 256px
	// size; normalize to white so the icon shows on Sun-Panel's dark tiles.
	svgHTML = recolorDark(svgHTML)
	title := strings.TrimSpace(doc.Find("title").First().Text())
	return svgHTML, title, nil
}

func sanitizeSVG(svg *goquery.Selection) *goquery.Selection {
	svg.Find("script, foreignObject, iframe, object, embed, link, meta, style").Remove()
	svg.Each(func(_ int, s *goquery.Selection) { cleanAttrs(s) })
	svg.Find("*").Each(func(_ int, s *goquery.Selection) { cleanAttrs(s) })
	return svg
}

func cleanAttrs(s *goquery.Selection) {
	if s.Is("svg") {
		s.RemoveAttr("width").RemoveAttr("height").RemoveAttr("style").RemoveAttr("id")
	}
	node := s.Get(0)
	if node == nil {
		return
	}
	kept := node.Attr[:0]
	for _, attr := range node.Attr {
		key := strings.ToLower(attr.Key)
		if strings.HasPrefix(key, "on") {
			continue
		}
		if (key == "href" || key == "xlink:href") && !strings.HasPrefix(strings.TrimSpace(attr.Val), "#") {
			continue
		}
		kept = append(kept, attr)
	}
	node.Attr = kept
}

var darkColorRe = regexp.MustCompile(`(?i)(fill|stroke)\s*=\s*"(currentColor|#000|#000000|#111|#111111|#222|#222222|#333|#333333|#64748b|black)"`)
var darkStyleRe = regexp.MustCompile(`(?i)(fill|stroke)\s*:\s*(currentColor|#000000|#000|#111111|#222222|#333333|#64748b|black)\b`)

// recolorDark turns black/dark-gray icon strokes and fills white so icons
// stay visible on Sun-Panel's dark tiles; brand colors are untouched.
func recolorDark(svg string) string {
	svg = darkColorRe.ReplaceAllString(svg, `$1="#ffffff"`)
	svg = darkStyleRe.ReplaceAllString(svg, `$1:#ffffff`)
	return svg
}
