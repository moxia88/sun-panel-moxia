package siteFavicon

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrivateHostsNeverUseThirdParty(t *testing.T) {
	for _, host := range []string{"localhost", "nas", "nas.local", "192.168.1.10", "10.0.0.2", "172.16.0.2", "127.0.0.1"} {
		if !IsPrivateHost(host) {
			t.Fatalf("%s should be private", host)
		}
		if urls := ThirdPartyFaviconURLs(host); len(urls) != 0 {
			t.Fatalf("%s should not use third-party favicons: %v", host, urls)
		}
	}
	if IsPrivateHost("example.com") {
		t.Fatal("example.com should be public")
	}
	urls := ThirdPartyFaviconURLs("example.com")
	if len(urls) != 4 {
		t.Fatalf("expected four third-party fallbacks, got %v", urls)
	}
	for i, want := range []string{"icons.duckduckgo.com", "www.google.com/s2/favicons", "favicon.yandex.net/favicon/example.com", "icon.horse/icon/example.com"} {
		if !strings.Contains(urls[i], want) {
			t.Fatalf("fallback %d should contain %s, got %s", i, want, urls[i])
		}
		if !isThirdPartyFavicon(urls[i]) {
			t.Fatalf("fallback %d not recognised as third-party: %s", i, urls[i])
		}
	}
}

func TestFaviconCandidatesPreferDeclaredIcon(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><head>
			<link rel="icon" sizes="16x16" href="/small.png">
			<link rel="apple-touch-icon" sizes="180x180" href="/large.png">
		</head></html>`))
	}))
	defer server.Close()

	candidates, err := FaviconCandidates(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) < 3 {
		t.Fatalf("expected declared icons plus /favicon.ico, got %v", candidates)
	}
	if !strings.HasSuffix(candidates[0], "/large.png") {
		t.Fatalf("largest declared icon should be first, got %v", candidates)
	}
	if !strings.HasSuffix(candidates[len(candidates)-1], "/favicon.ico") {
		t.Fatalf("private test server should end with /favicon.ico, got %v", candidates)
	}
}

func TestVerifiedFaviconCandidatesDropBrokenAndDuplicates(t *testing.T) {
	png := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 1, 2, 3}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head>
				<link rel="icon" sizes="180x180" href="/large.png">
				<link rel="icon" sizes="16x16" href="/missing.png">
			</head></html>`))
		case "/large.png", "/favicon.ico":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(png)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	verified, err := VerifiedFaviconCandidates(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	// /missing.png is broken and /favicon.ico duplicates /large.png.
	if len(verified) != 1 || !strings.HasSuffix(verified[0], "/large.png") {
		t.Fatalf("expected only the working declared icon, got %v", verified)
	}
}

func TestFaviconCandidatesCapped(t *testing.T) {
	var head strings.Builder
	head.WriteString("<html><head>")
	for i := 0; i < 40; i++ {
		head.WriteString(`<link rel="icon" href="/icon`)
		head.WriteString(strings.Repeat("x", i+1))
		head.WriteString(`.png">`)
	}
	head.WriteString("</head></html>")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(head.String()))
	}))
	defer server.Close()

	candidates, err := FaviconCandidates(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) > maxFaviconCandidates {
		t.Fatalf("candidates not capped: %d > %d", len(candidates), maxFaviconCandidates)
	}
	// /favicon.ico fallback must survive the cap.
	found := false
	for _, c := range candidates {
		if strings.HasSuffix(c, "/favicon.ico") {
			found = true
		}
	}
	if !found {
		t.Fatalf("/favicon.ico missing from capped candidates: %v", candidates)
	}
}

// Same icon bytes must land on the same content-addressed path, so a
// repeat fetch reuses the file (and its DB row) instead of piling up.
func TestSaveDataURIContentAddressedDedupe(t *testing.T) {
	dir := t.TempDir()
	// 1x1 PNG is a placeholder and rejected; use a 2x2 PNG.
	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(mustPNG(t))
	f1, err := SaveDataURI(uri, dir, 1024*1024)
	if err != nil {
		t.Fatal(err)
	}
	name1 := f1.Name()
	f1.Close()
	f2, err := SaveDataURI(uri, dir, 1024*1024)
	if err != nil {
		t.Fatal(err)
	}
	name2 := f2.Name()
	f2.Close()
	if name1 != name2 {
		t.Fatalf("same content, different paths: %s vs %s", name1, name2)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || filepath.Base(name1) != entries[0].Name() {
		t.Fatalf("expected exactly one stored file, got %d", len(entries))
	}
}

func mustPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
