package siteFavicon

import (
	"net/http"
	"net/http/httptest"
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
	if urls := ThirdPartyFaviconURLs("example.com"); len(urls) != 2 {
		t.Fatalf("expected two third-party fallbacks, got %v", urls)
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
