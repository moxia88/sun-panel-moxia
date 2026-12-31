package sucaiIcons

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const baseURL = "https://icon.sucai999.com"
const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36"

type Icon struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Preview   string `json:"preview"`
	DetailURL string `json:"detailUrl"`
}

func fetchPage(pageURL string) (*goquery.Document, error) {
	req, err := http.NewRequest(http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	client := &http.Client{Timeout: 15 * time.Second}
	var resp *http.Response
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt*2) * time.Second)
		}
		var err error
		resp, err = client.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusTooManyRequests {
			break
		}
		resp.Body.Close()
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("请求太频繁被限流（HTTP 429），稍等一分钟再搜，或先用 Iconify / Icons8")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 4*1024*1024))
}

// Search queries the public sucai999 (菜鸟图标) search page. The site has no
// public API; results are parsed from its server-rendered search page,
// which needs no login. Only the first page is returned, capped.
var searchCache sync.Map // keyword -> cacheEntry

type cacheEntry struct {
	icons []Icon
	at    time.Time
}

func Search(keyword string) ([]Icon, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return nil, errors.New("keyword is empty")
	}
	if cached, ok := searchCache.Load("sucai:" + keyword); ok {
		entry := cached.(cacheEntry)
		if time.Since(entry.at) < 10*time.Minute {
			return entry.icons, nil
		}
	}
	searchURL := baseURL + "/s-" + url.PathEscape(keyword) + "-1.html"
	doc, err := fetchPage(searchURL)
	if err != nil {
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
	searchCache.Store("sucai:"+keyword, cacheEntry{icons: icons, at: time.Now()})
	return icons, nil
}

// FetchSVG downloads one icon's SVG from its detail page, sanitized.
func FetchSVG(id string) (string, string, error) {
	if _, err := strconv.Atoi(id); err != nil {
		return "", "", errors.New("invalid icon id")
	}
	doc, err := fetchPage(baseURL + "/detail/" + id + ".html")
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
