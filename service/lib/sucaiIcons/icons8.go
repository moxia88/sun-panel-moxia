package sucaiIcons

import (
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// SearchIcons8 queries the public igoutu.cn (Icons8) search page and
// returns PNG previews from its image CDN. Free Icons8 use requires
// attribution; the UI notes this.
func SearchIcons8(keyword string) ([]Icon, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return nil, errors.New("keyword is empty")
	}
	if cached, ok := searchCache.Load("icons8:" + keyword); ok {
		entry := cached.(cacheEntry)
		if time.Since(entry.at) < 10*time.Minute {
			return entry.icons, nil
		}
	}
	doc, err := fetchPage("https://igoutu.cn/icons/set/" + url.PathEscape(keyword))
	if err != nil {
		return nil, err
	}
	icons := []Icon{}
	seen := map[string]bool{}
	doc.Find("img[data-image-id]").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		if len(icons) >= 48 {
			return false
		}
		id, _ := s.Attr("data-image-id")
		if id == "" || seen[id] {
			return true
		}
		seen[id] = true
		alt, _ := s.Attr("alt")
		icons = append(icons, Icon{
			ID:        id,
			Title:     alt,
			Preview:   "https://img.icons8.com/?size=100&id=" + url.QueryEscape(id) + "&format=png",
			DetailURL: "https://igoutu.cn/icons/set/" + url.PathEscape(keyword),
		})
		return true
	})
	searchCache.Store("icons8:"+keyword, cacheEntry{icons: icons, at: time.Now()})
	return icons, nil
}
