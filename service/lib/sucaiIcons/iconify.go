package sucaiIcons

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// SearchIconify proxies the Iconify search API server-side and embeds each
// icon's SVG as a data URI preview, so the result grid renders even when
// the browser cannot reach api.iconify.design directly. DetailURL keeps the
// remote SVG URL for the existing download-and-save flow.
func SearchIconify(keyword string) ([]Icon, error) {
	return SearchIconifyContext(context.Background(), keyword)
}

func SearchIconifyContext(ctx context.Context, keyword string) ([]Icon, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return nil, errors.New("keyword is empty")
	}
	if entry, ok := searchCache.get("iconify:"+keyword, 10*time.Minute); ok {
		return entry.icons, entry.err
	}
	client := sharedClient
	searchURL := "https://api.iconify.design/search?query=" + url.QueryEscape(keyword) + "&limit=64"
	body, err := fetchWithRetry(ctx, client, searchURL, 2*1024*1024)
	if err != nil {
		err = fmt.Errorf("Iconify 连接超时，已重试3次，请稍后再试或先用 igoutu")
		searchCache.put("iconify:"+keyword, cacheEntry{err: err, at: time.Now()})
		return nil, err
	}
	var data struct {
		Icons []string `json:"icons"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("Iconify 返回数据异常，请稍后再试")
	}
	names := data.Icons
	if len(names) > 64 {
		names = names[:64]
	}

	icons := make([]Icon, len(names))
	sem := make(chan struct{}, 16)
	var wg sync.WaitGroup
	for i, name := range names {
		parts := strings.SplitN(name, ":", 2)
		if len(parts) != 2 {
			continue
		}
		svgURL := "https://api.iconify.design/" + parts[0] + "/" + parts[1] + ".svg?color=%23ffffff"
		wg.Add(1)
		go func(i int, name, svgURL string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			svg, err := fetchWithRetry(ctx, client, svgURL, 256*1024)
			if err != nil || !strings.Contains(string(svg), "<svg") {
				return
			}
			icons[i] = Icon{
				ID:        name,
				Title:     name,
				Preview:   "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(svg),
				DetailURL: svgURL,
			}
		}(i, name, svgURL)
	}
	wg.Wait()

	result := []Icon{}
	for _, icon := range icons {
		if icon.ID != "" {
			result = append(result, icon)
		}
	}
	// Partial success (some previews failed, e.g. rate limited) gets
	// only the short cache TTL; empty results are not cached at all.
	searchCache.put("iconify:"+keyword, cacheEntry{
		icons:   result,
		partial: len(result) < len(names),
		at:      time.Now(),
	})
	return result, nil
}

func fetchWithRetry(ctx context.Context, client *http.Client, rawURL string, maxBytes int64) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-time.After(time.Duration(attempt) * time.Second):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", userAgent)
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("http %d", resp.StatusCode)
			continue
		}
		return body, nil
	}
	return nil, lastErr
}
