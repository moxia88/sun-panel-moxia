package siteFavicon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sun-panel/lib/sharedhttp"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Candidate caps apply on every path that builds a candidate list: a
// page declaring dozens of icons must not turn one lookup into dozens
// of downloads. Declared icons are capped first so the /favicon.ico and
// third-party fallbacks always fit in the total.
const (
	maxFaviconCandidates = 16
	maxDeclaredIcons     = 11
)

const browserUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36"

func httpClient() *http.Client {
	return sharedhttp.Client(12 * time.Second)
}

func IsHTTPURL(rawURL string) bool {
	match, err := regexp.MatchString(`^(http://|https://|//)`, rawURL)
	return err == nil && match
}

// NormalizeSiteURL accepts the bare hosts users commonly paste in Sun-Panel.
func NormalizeSiteURL(rawURL string) (*url.URL, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil, errors.New("url is empty")
	}
	if strings.HasPrefix(rawURL, "//") {
		rawURL = "https:" + rawURL
	} else if !strings.Contains(rawURL, "://") {
		rawURL = "https://" + rawURL
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("unsupported url: %s", rawURL)
	}
	return parsed, nil
}

// IsPrivateHost reports whether a host must never be sent to a third-party
// favicon service (LAN names, loopback and private IP ranges).
func IsPrivateHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".lan") || strings.HasSuffix(host, ".internal") {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
	}
	// A single-label name is an intranet hostname, not a public domain.
	return !strings.Contains(host, ".")
}

// ThirdPartyFaviconURLs returns public fallback services in preference order.
// DuckDuckGo is first (no size choice, original format); Google S2 second
// (consistent 64px PNG, but returns a generic globe for unknown domains);
// Yandex third (16px PNG, 1x1 transparent placeholder for unknown domains);
// icon.horse last (up to 256px PNG, generated letter placeholder for unknown
// domains, marked with the X-Icon-Fallback header). Bing has no public
// favicon service (bing.com/s2/favicons returns 404), so it is not included.
func ThirdPartyFaviconURLs(host string) []string {
	host = strings.ToLower(strings.TrimSpace(host))
	if IsPrivateHost(host) {
		return nil
	}
	return []string{
		"https://icons.duckduckgo.com/ip3/" + url.PathEscape(host) + ".ico",
		"https://www.google.com/s2/favicons?domain=" + url.QueryEscape(host) + "&sz=64",
		"https://favicon.yandex.net/favicon/" + url.PathEscape(host),
		"https://icon.horse/icon/" + url.PathEscape(host),
	}
}

// FaviconCandidates builds the full ordered candidate list for a site:
// icons declared by the page itself, then /favicon.ico, then third-party
// fallbacks for public hosts. A failure to fetch/parse the page is not fatal.
func FaviconCandidates(rawURL string) ([]string, error) {
	return FaviconCandidatesContext(context.Background(), rawURL)
}

func FaviconCandidatesContext(ctx context.Context, rawURL string) ([]string, error) {
	siteURL, err := NormalizeSiteURL(rawURL)
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	candidates := []string{}
	add := func(candidate string) {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" || strings.HasPrefix(candidate, "data:") {
			return
		}
		resolved, resolveErr := siteURL.Parse(candidate)
		if resolveErr != nil || (resolved.Scheme != "http" && resolved.Scheme != "https") {
			return
		}
		value := resolved.String()
		if !seen[value] {
			seen[value] = true
			candidates = append(candidates, value)
		}
	}

	if declared, declaredErr := getFaviconURLContext(ctx, siteURL.String()); declaredErr == nil {
		for _, candidate := range declared {
			if len(candidates) >= maxDeclaredIcons {
				break
			}
			add(candidate)
		}
	}
	add(siteURL.Scheme + "://" + siteURL.Host + "/favicon.ico")
	for _, candidate := range ThirdPartyFaviconURLs(siteURL.Hostname()) {
		add(candidate)
	}
	if len(candidates) > maxFaviconCandidates {
		candidates = candidates[:maxFaviconCandidates]
	}
	if len(candidates) == 0 {
		return nil, errors.New("favicon not found")
	}
	return candidates, nil
}

// VerifiedFaviconCandidates prefers the site's own icons: declared icons
// and /favicon.ico are probed first, and only when none of them downloads
// as a real image are the third-party services (DuckDuckGo, Google) called.
// Broken links and the generic placeholder images DuckDuckGo and Google
// return (with HTTP 404) for unknown domains are dropped, and duplicates
// are removed by content. A candidate the server merely cannot reach
// (network error, for example Google being unreachable from the server
// while the user's browser can load it) is kept as a fallback, and the
// picker hides it only if the browser also fails to load the preview.
func VerifiedFaviconCandidates(rawURL string) ([]string, error) {
	return VerifiedFaviconCandidatesContext(context.Background(), rawURL)
}

func VerifiedFaviconCandidatesContext(ctx context.Context, rawURL string) ([]string, error) {
	candidates, err := FaviconCandidatesContext(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	siteCandidates := []string{}
	thirdPartyCandidates := []string{}
	for _, candidate := range candidates {
		if isThirdPartyFavicon(candidate) {
			thirdPartyCandidates = append(thirdPartyCandidates, candidate)
		} else {
			siteCandidates = append(siteCandidates, candidate)
		}
	}

	siteResults := probeAll(ctx, siteCandidates)
	siteOK := collectCandidates(siteCandidates, siteResults, true)
	if len(siteOK) > 0 {
		// The site itself provided icons; third parties are not called.
		return siteOK, nil
	}

	thirdPartyResults := probeAll(ctx, thirdPartyCandidates)
	thirdParty := collectCandidates(thirdPartyCandidates, thirdPartyResults, false)
	if len(thirdParty) > 0 {
		// Site icons could not be obtained; fall back to third parties,
		// keeping any site candidate that was merely unreachable first.
		siteUnreachable := collectCandidates(siteCandidates, siteResults, false)
		return append(siteUnreachable, thirdParty...), nil
	}
	if len(thirdPartyCandidates) == 0 {
		// Private/LAN host: no third party exists, so keep unreachable
		// site candidates for the browser to try.
		return collectCandidates(siteCandidates, siteResults, false), nil
	}
	return []string{}, nil
}

func isThirdPartyFavicon(candidate string) bool {
	parsed, err := url.Parse(candidate)
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "icons.duckduckgo.com" || host == "favicon.yandex.net" || host == "icon.horse" ||
		(host == "www.google.com" && strings.HasPrefix(parsed.Path, "/s2/favicons"))
}

type probeResult struct {
	hash  string
	state probeState
}

func probeAll(ctx context.Context, candidates []string) []probeResult {
	// A page can declare dozens of icon links; probing all of them is
	// wasted bandwidth. The first entries are the largest/best ones.
	if len(candidates) > 12 {
		candidates = candidates[:12]
	}
	results := make([]probeResult, len(candidates))
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	for i, candidate := range candidates {
		wg.Add(1)
		go func(index int, candidateURL string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				results[index] = probeResult{state: probeDrop}
				return
			}
			hash, state := probeImage(ctx, candidateURL)
			results[index] = probeResult{hash: hash, state: state}
		}(i, candidate)
	}
	wg.Wait()
	return results
}

// collectCandidates keeps verified images (de-duplicated by content) and,
// unless okOnly is set, candidates that were merely unreachable.
func collectCandidates(candidates []string, results []probeResult, okOnly bool) []string {
	seen := map[string]bool{}
	collected := []string{}
	for i, r := range results {
		switch r.state {
		case probeOK:
			if seen[r.hash] {
				continue
			}
			seen[r.hash] = true
		case probeUnreachable:
			if okOnly {
				continue
			}
		default:
			continue
		}
		collected = append(collected, candidates[i])
	}
	return collected
}

type probeState int

const (
	probeDrop        probeState = iota // server answered: not a usable icon
	probeOK                            // downloaded a real image
	probeUnreachable                   // network error: browser may still load it
)

// isPlaceholderImage detects the 1x1 transparent PNG Yandex returns for
// unknown domains (a real favicon is never 1x1).
func isPlaceholderImage(body []byte) bool {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(body))
	return err == nil && cfg.Width <= 1 && cfg.Height <= 1
}

func probeImage(ctx context.Context, rawURL string) (string, probeState) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", probeDrop
	}
	req.Header.Set("User-Agent", browserUserAgent)
	req.Header.Set("Accept", "image/avif,image/webp,image/png,image/svg+xml,image/*,*/*;q=0.8")
	client := sharedhttp.Client(8 * time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return "", probeUnreachable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", probeDrop
	}
	if strings.EqualFold(resp.Header.Get("X-Icon-Fallback"), "true") {
		// icon.horse generated placeholder for an unknown domain.
		return "", probeDrop
	}
	contentType := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
	if contentType != "" && !strings.HasPrefix(contentType, "image/") && contentType != "application/octet-stream" {
		return "", probeDrop
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024+1))
	if err != nil || len(body) == 0 || len(body) > 1024*1024 {
		return "", probeDrop
	}
	if strings.HasPrefix(http.DetectContentType(body), "text/html") {
		return "", probeDrop
	}
	if isPlaceholderImage(body) {
		return "", probeDrop
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:]), probeOK
}

func GetOneFaviconURL(rawURL string) (string, error) {
	candidates, err := FaviconCandidates(rawURL)
	if err != nil {
		return "", err
	}
	return candidates[0], nil
}

func GetOneFaviconURLAndUpload(rawURL string) (string, bool) {
	candidate, err := GetOneFaviconURL(rawURL)
	return candidate, err == nil
}

// DownloadImage downloads one candidate with a timeout and a hard size cap.
// It deliberately does not HEAD first: many favicon endpoints reject HEAD or
// omit Content-Length, which made the original implementation fail early.
func DownloadImage(rawURL, savePath string, maxSize int64) (*os.File, error) {
	return DownloadImageContext(context.Background(), rawURL, savePath, maxSize)
}

func DownloadImageContext(ctx context.Context, rawURL, savePath string, maxSize int64) (*os.File, error) {
	var resp *http.Response
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-time.After(time.Duration(attempt*2) * time.Second):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", browserUserAgent)
		req.Header.Set("Accept", "image/avif,image/webp,image/png,image/svg+xml,image/*,*/*;q=0.8")
		resp, err = httpClient().Do(req)
		if err != nil {
			if attempt == 2 {
				return nil, err
			}
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests && attempt < 2 {
			resp.Body.Close()
			continue
		}
		break
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("请求太频繁被限流（HTTP 429），稍等一分钟再试")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP request failed, status code: %d", resp.StatusCode)
	}
	if strings.EqualFold(resp.Header.Get("X-Icon-Fallback"), "true") {
		return nil, errors.New("placeholder icon (X-Icon-Fallback)")
	}
	if resp.ContentLength > maxSize {
		return nil, fmt.Errorf("文件太大，不下载。大小：%d字节", resp.ContentLength)
	}

	contentType := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
	if contentType != "" && !strings.HasPrefix(contentType, "image/") && contentType != "application/octet-stream" {
		return nil, fmt.Errorf("not an image: %s", contentType)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > maxSize {
		return nil, fmt.Errorf("文件太大，不下载。大小超过：%d字节", maxSize)
	}
	if len(body) == 0 {
		return nil, errors.New("empty image")
	}
	// Some servers label an HTML error page as an image; sniff the real type.
	if isPlaceholderImage(body) {
		return nil, errors.New("placeholder icon (1x1)")
	}
	if sniffed := http.DetectContentType(body); strings.HasPrefix(sniffed, "text/html") {
		return nil, errors.New("not an image: text/html")
	} else if contentType == "" || contentType == "application/octet-stream" {
		contentType = strings.Split(sniffed, ";")[0]
	}

	ext := extensionForImage(rawURL, contentType)
	return writeContentAddressed(savePath, body, ext)
}

func extensionForImage(rawURL, contentType string) string {
	byType := map[string]string{
		"image/png":                ".png",
		"image/jpeg":               ".jpg",
		"image/gif":                ".gif",
		"image/webp":               ".webp",
		"image/svg+xml":            ".svg",
		"image/x-icon":             ".ico",
		"image/vnd.microsoft.icon": ".ico",
		"image/avif":               ".avif",
	}
	if ext, ok := byType[contentType]; ok {
		return ext
	}
	if extensions, err := mime.ExtensionsByType(contentType); err == nil && len(extensions) > 0 {
		return extensions[0]
	}
	if parsed, err := url.Parse(rawURL); err == nil {
		switch strings.ToLower(path.Ext(parsed.Path)) {
		case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico", ".avif":
			return strings.ToLower(path.Ext(parsed.Path))
		}
	}
	return ".png"
}

type declaredIcon struct {
	href  string
	score int
}

// getFaviconURL reads <link rel="...icon..."> declarations and prefers
// larger / apple-touch icons over a tiny default favicon.
func getFaviconURLContext(ctx context.Context, rawURL string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", browserUserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("HTTP request failed with status code " + strconv.Itoa(resp.StatusCode))
	}

	// A homepage can be huge; the icon links live in <head>.
	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, err
	}

	icons := []declaredIcon{}
	doc.Find("link").Each(func(_ int, s *goquery.Selection) {
		rel, _ := s.Attr("rel")
		href, _ := s.Attr("href")
		rel = strings.ToLower(rel)
		href = strings.TrimSpace(href)
		if href == "" || !strings.Contains(rel, "icon") {
			return
		}
		score := 0
		if strings.Contains(rel, "apple-touch-icon") {
			score += 40
		}
		if sizes, ok := s.Attr("sizes"); ok {
			for _, size := range strings.Fields(sizes) {
				if widthText, _, found := strings.Cut(size, "x"); found {
					if width, parseErr := strconv.Atoi(widthText); parseErr == nil && width > score {
						score = width
					}
				}
			}
		}
		if strings.HasSuffix(strings.ToLower(href), ".svg") {
			score += 20
		}
		icons = append(icons, declaredIcon{href: href, score: score})
	})
	if len(icons) == 0 {
		return nil, errors.New("favicon not found on the page")
	}
	sort.SliceStable(icons, func(i, j int) bool { return icons[i].score > icons[j].score })

	result := make([]string, 0, len(icons))
	for _, icon := range icons {
		result = append(result, icon.href)
	}
	return result, nil
}

// FetchSiteTitle returns og:title or <title> of a page, plus meta description.
func FetchSiteTitle(rawURL string) (string, string, error) {
	return FetchSiteTitleContext(context.Background(), rawURL)
}

func FetchSiteTitleContext(ctx context.Context, rawURL string) (string, string, error) {
	parsed, err := NormalizeSiteURL(rawURL)
	if err != nil {
		return "", "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", browserUserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	resp, err := httpClient().Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return "", "", err
	}
	title := strings.TrimSpace(doc.Find(`meta[property="og:title"]`).First().AttrOr("content", ""))
	if title == "" {
		title = strings.TrimSpace(doc.Find("title").First().Text())
	}
	title = strings.Join(strings.Fields(title), " ")
	desc := strings.TrimSpace(doc.Find(`meta[name="description"]`).First().AttrOr("content", ""))
	if desc == "" {
		desc = strings.TrimSpace(doc.Find(`meta[property="og:description"]`).First().AttrOr("content", ""))
	}
	desc = strings.Join(strings.Fields(desc), " ")
	if title == "" {
		return "", "", fmt.Errorf("title not found")
	}
	return title, desc, nil
}

// SaveDataURI stores an embedded data:image/...;base64 preview (already
// fetched by the server for icon search) without re-downloading it, which
// avoids rate limits (HTTP 429) on the icon CDN.
func SaveDataURI(dataURI, savePath string, maxSize int64) (*os.File, error) {
	head, payload, ok := strings.Cut(dataURI, ",")
	if !ok || !strings.HasPrefix(head, "data:image/") || !strings.Contains(head, ";base64") {
		return nil, errors.New("unsupported data uri")
	}
	contentType := strings.TrimSuffix(strings.TrimPrefix(head, "data:"), ";base64")
	body, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return nil, err
	}
	if len(body) == 0 || int64(len(body)) > maxSize {
		return nil, errors.New("empty or oversized image")
	}
	if isPlaceholderImage(body) {
		return nil, errors.New("placeholder icon (1x1)")
	}
	if sniffed := http.DetectContentType(body); strings.HasPrefix(sniffed, "text/html") {
		return nil, errors.New("not an image: text/html")
	}
	ext := extensionForImage("", contentType)
	return writeContentAddressed(savePath, body, ext)
}

// writeContentAddressed stores body under its SHA-256 hash, so fetching
// the same icon again lands on the same path (and, via AddFile's
// same-user/same-Src reuse, the same file record) instead of piling up
// a fresh copy per fetch. An existing file of the right size is left
// untouched; the hash name means same name == same content.
func writeContentAddressed(savePath string, body []byte, ext string) (*os.File, error) {
	sum := sha256.Sum256(body)
	fileName := hex.EncodeToString(sum[:]) + ext
	if err := os.MkdirAll(savePath, 0o755); err != nil {
		return nil, err
	}
	destination := filepath.Join(savePath, fileName)
	if info, err := os.Stat(destination); err != nil || info.Size() != int64(len(body)) {
		if err := os.WriteFile(destination, body, 0o644); err != nil {
			return nil, err
		}
	}
	return os.Open(destination)
}
