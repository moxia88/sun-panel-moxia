package router

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func testEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CacheHeaders(), Gzip())
	r.GET("/big", func(c *gin.Context) {
		c.Header("Content-Type", "text/plain")
		c.String(http.StatusOK, strings.Repeat("hello world ", 500))
	})
	r.GET("/small", func(c *gin.Context) { c.String(http.StatusOK, "hi") })
	r.GET("/missing", func(c *gin.Context) { c.String(http.StatusNotFound, strings.Repeat("nope ", 500)) })
	r.GET("/assets/app.js", func(c *gin.Context) {
		c.Header("Content-Type", "application/javascript")
		c.String(http.StatusOK, strings.Repeat("x=1;", 1000))
	})
	r.GET("/assets/gone.js", func(c *gin.Context) { c.AbortWithStatus(http.StatusNotFound) })
	r.GET("/uploads/pic.txt", func(c *gin.Context) { c.String(http.StatusOK, "data") })
	return r
}

func doReq(r *gin.Engine, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestGzipLarge200(t *testing.T) {
	rec := doReq(testEngine(), "/big", map[string]string{"Accept-Encoding": "gzip"})
	if rec.Code != 200 || rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("code=%d enc=%q", rec.Code, rec.Header().Get("Content-Encoding"))
	}
	zr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(zr)
	if len(body) != 6000 {
		t.Fatalf("decompressed len=%d", len(body))
	}
}

func TestGzipSmallNotCompressed(t *testing.T) {
	rec := doReq(testEngine(), "/small", map[string]string{"Accept-Encoding": "gzip"})
	if rec.Code != 200 || rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != "hi" {
		t.Fatalf("code=%d enc=%q body=%q", rec.Code, rec.Header().Get("Content-Encoding"), rec.Body.String())
	}
}

func TestGzip404NotPresetTo200(t *testing.T) {
	rec := doReq(testEngine(), "/missing", map[string]string{"Accept-Encoding": "gzip"})
	if rec.Code != 404 || rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("code=%d enc=%q", rec.Code, rec.Header().Get("Content-Encoding"))
	}
	if !strings.HasPrefix(rec.Body.String(), "nope") {
		t.Fatalf("body=%q", rec.Body.String()[:20])
	}
}

func TestGzipQZeroRefused(t *testing.T) {
	for _, ae := range []string{"gzip;q=0", "br, gzip;q=0.0", "*;q=0", "identity"} {
		rec := doReq(testEngine(), "/big", map[string]string{"Accept-Encoding": ae})
		if rec.Header().Get("Content-Encoding") != "" {
			t.Fatalf("Accept-Encoding %q still gzipped", ae)
		}
	}
	rec := doReq(testEngine(), "/big", map[string]string{"Accept-Encoding": "br, *;q=0.5"})
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatal("wildcard q>0 should allow gzip")
	}
}

func TestCacheHeadersOnlyOn200(t *testing.T) {
	r := testEngine()
	rec := doReq(r, "/assets/app.js", map[string]string{"Accept-Encoding": "gzip"})
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Fatalf("assets 200 cache-control=%q", cc)
	}
	rec = doReq(r, "/assets/gone.js", map[string]string{"Accept-Encoding": "gzip"})
	if rec.Code != 404 || rec.Header().Get("Cache-Control") != "" {
		t.Fatalf("assets 404 code=%d cache-control=%q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	rec = doReq(r, "/uploads/pic.txt", nil)
	if cc := rec.Header().Get("Cache-Control"); !strings.HasPrefix(cc, "private") {
		t.Fatalf("uploads cache-control=%q", cc)
	}
}

func TestStaticRangeAndConditional(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	content := strings.Repeat("abcdefghij", 500)
	if err := os.WriteFile(filepath.Join(dir, "app.js"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.Use(CacheHeaders(), Gzip())
	r.GET("/assets/*filepath", staticHandler(dir, "/assets"))

	// Range: 206, uncompressed, exact slice.
	rec := doReq(r, "/assets/app.js", map[string]string{
		"Accept-Encoding": "gzip", "Range": "bytes=10-19",
	})
	if rec.Code != 206 || rec.Body.String() != content[10:20] || rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("range code=%d body=%q enc=%q", rec.Code, rec.Body.String(), rec.Header().Get("Content-Encoding"))
	}

	// Conditional: 304 with no body and no long-cache header.
	mod := time.Now().UTC().Add(time.Hour).Format(http.TimeFormat)
	rec = doReq(r, "/assets/app.js", map[string]string{
		"Accept-Encoding": "gzip", "If-Modified-Since": mod,
	})
	if rec.Code != 304 || rec.Body.Len() != 0 || rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("conditional code=%d bodylen=%d enc=%q", rec.Code, rec.Body.Len(), rec.Header().Get("Content-Encoding"))
	}
	if cc := rec.Header().Get("Cache-Control"); strings.Contains(cc, "immutable") {
		t.Fatalf("304 must not carry immutable cache, got %q", cc)
	}

	// Plain large static file still gzips with immutable cache.
	rec = doReq(r, "/assets/app.js", map[string]string{"Accept-Encoding": "gzip"})
	if rec.Code != 200 || rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("static gzip code=%d enc=%q", rec.Code, rec.Header().Get("Content-Encoding"))
	}
}
