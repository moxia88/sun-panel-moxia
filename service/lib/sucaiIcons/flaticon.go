package sucaiIcons

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Flaticon search via the official API (api.flaticon.com/v3) using the
// user's own API key. The key is exchanged for a bearer token (valid 24h,
// cached per key until shortly before expiry), then icons are searched and
// previews embedded as data URIs. Free Flaticon icons require attribution.

type flaticonToken struct {
	token   string
	expires time.Time
}

var flaticonTokens sync.Map // apiKey -> flaticonToken

func flaticonAuth(client *http.Client, apiKey string) (string, error) {
	if cached, ok := flaticonTokens.Load(apiKey); ok {
		entry := cached.(flaticonToken)
		if time.Until(entry.expires) > 5*time.Minute {
			return entry.token, nil
		}
	}
	payload, _ := json.Marshal(map[string]string{"apikey": apiKey})
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
		req, err := http.NewRequest(http.MethodPost, "https://api.flaticon.com/v3/app/authentication", bytes.NewReader(payload))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", userAgent)
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
		resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden || resp.StatusCode == 503 {
			return "", errors.New("Flaticon API Key 无效，请在风格设置里检查后重新保存")
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("http %d", resp.StatusCode)
			continue
		}
		var parsed map[string]interface{}
		if err := json.Unmarshal(body, &parsed); err != nil {
			return "", errors.New("Flaticon 返回数据异常，请稍后再试")
		}
		token := findString(parsed, "token")
		if token == "" {
			return "", errors.New("Flaticon API Key 无效，请在风格设置里检查后重新保存")
		}
		expires := time.Now().Add(23 * time.Hour)
		if exp := findNumber(parsed, "expires"); exp > 0 {
			// expires may be a unix timestamp or a duration in seconds.
			if exp > 1e9 {
				expires = time.Unix(int64(exp), 0)
			} else {
				expires = time.Now().Add(time.Duration(exp) * time.Second)
			}
		}
		flaticonTokens.Store(apiKey, flaticonToken{token: token, expires: expires})
		return token, nil
	}
	_ = lastErr
	return "", errors.New("Flaticon 连接超时，已重试3次，请稍后再试或先用 Iconify")
}

func SearchFlaticon(apiKey, keyword string) ([]Icon, error) {
	apiKey = strings.TrimSpace(apiKey)
	keyword = strings.TrimSpace(keyword)
	if apiKey == "" {
		return nil, errors.New("未配置 Flaticon API Key，请到风格设置里填写（在 api.flaticon.com 申请）")
	}
	if keyword == "" {
		return nil, errors.New("keyword is empty")
	}
	if cached, ok := searchCache.Load("flaticon:" + keyword); ok {
		entry := cached.(cacheEntry)
		if time.Since(entry.at) < 10*time.Minute {
			return entry.icons, nil
		}
	}
	client := iconifyClient()
	token, err := flaticonAuth(client, apiKey)
	if err != nil {
		return nil, err
	}
	searchURL := "https://api.flaticon.com/v3/search/icons/priority?q=" + url.QueryEscape(keyword) + "&limit=48"
	var body []byte
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
		req, err := http.NewRequest(http.MethodGet, searchURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", userAgent)
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		body, _ = io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
		resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized {
			flaticonTokens.Delete(apiKey)
			token, err = flaticonAuth(client, apiKey)
			if err != nil {
				return nil, err
			}
			continue
		}
		if resp.StatusCode != http.StatusOK {
			body = nil
			continue
		}
		break
	}
	if body == nil {
		return nil, errors.New("Flaticon 连接超时，已重试3次，请稍后再试或先用 Iconify")
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, errors.New("Flaticon 返回数据异常，请稍后再试")
	}
	rawList := findIconList(parsed)
	icons := make([]Icon, len(rawList))
	sem := make(chan struct{}, 16)
	var wg sync.WaitGroup
	for i, raw := range rawList {
		item, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		id := fmt.Sprintf("%v", item["id"])
		title := firstString(item, "description", "name", "title", "pack_name")
		if title == "" {
			title = keyword
		}
		imageURL := flaticonImageURL(item)
		if imageURL == "" {
			continue
		}
		wg.Add(1)
		go func(i int, id, title, imageURL string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			preview := imageURL
			if img, err := fetchWithRetry(client, imageURL, 512*1024); err == nil && len(img) > 0 {
				preview = "data:" + http.DetectContentType(img) + ";base64," + base64.StdEncoding.EncodeToString(img)
			}
			icons[i] = Icon{ID: id, Title: title, Preview: preview, DetailURL: imageURL}
		}(i, id, title, imageURL)
	}
	wg.Wait()
	result := []Icon{}
	for _, icon := range icons {
		if icon.ID != "" && icon.Preview != "" {
			result = append(result, icon)
		}
	}
	searchCache.Store("flaticon:"+keyword, cacheEntry{icons: result, at: time.Now()})
	return result, nil
}

func findString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok && v != "" {
		return v
	}
	for _, v := range m {
		if nested, ok := v.(map[string]interface{}); ok {
			if found := findString(nested, key); found != "" {
				return found
			}
		}
	}
	return ""
}

func findNumber(m map[string]interface{}, key string) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	for _, v := range m {
		if nested, ok := v.(map[string]interface{}); ok {
			if found := findNumber(nested, key); found != 0 {
				return found
			}
		}
	}
	return 0
}

func findIconList(m map[string]interface{}) []interface{} {
	if list, ok := m["data"].([]interface{}); ok {
		return list
	}
	if list, ok := m["icons"].([]interface{}); ok {
		return list
	}
	for _, v := range m {
		if nested, ok := v.(map[string]interface{}); ok {
			if list := findIconList(nested); list != nil {
				return list
			}
		}
	}
	return nil
}

func firstString(m map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if v, ok := m[key].(string); ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func flaticonImageURL(item map[string]interface{}) string {
	if images, ok := item["images"].(map[string]interface{}); ok {
		// Prefer 256, then 128/512/64, then any.
		for _, size := range []string{"256", "128", "512", "64", "32", "24", "16"} {
			if v, ok := images[size].(string); ok && strings.HasPrefix(v, "http") {
				return v
			}
		}
		best, bestSize := "", 0
		for k, v := range images {
			if s, ok := v.(string); ok && strings.HasPrefix(s, "http") {
				if n, err := strconv.Atoi(k); err == nil && n > bestSize {
					best, bestSize = s, n
				} else if best == "" {
					best = s
				}
			}
		}
		if best != "" {
			return best
		}
	}
	for _, key := range []string{"image", "png", "svg", "url", "preview"} {
		if v, ok := item[key].(string); ok && strings.HasPrefix(v, "http") {
			return v
		}
	}
	return ""
}
