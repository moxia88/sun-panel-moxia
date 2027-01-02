package router

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var gzipPool = sync.Pool{
	New: func() interface{} {
		w, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
		return w
	},
}

type gzipWriter struct {
	gin.ResponseWriter
	gz          *gzip.Writer
	wroteHeader bool
}

func (w *gzipWriter) WriteHeader(code int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	w.Header().Del("Content-Length")
	w.ResponseWriter.WriteHeader(code)
}

func (w *gzipWriter) Write(data []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.gz.Write(data)
}

// Gzip compresses text-like responses (API JSON, JS/CSS/HTML/SVG). Already
// compressed media (images, fonts, archives) is passed through untouched.
func Gzip() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !strings.Contains(c.GetHeader("Accept-Encoding"), "gzip") ||
			c.Request.Method == http.MethodHead {
			c.Next()
			return
		}
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/uploads/") ||
			strings.HasSuffix(path, ".png") || strings.HasSuffix(path, ".jpg") ||
			strings.HasSuffix(path, ".webp") || strings.HasSuffix(path, ".woff2") ||
			strings.HasSuffix(path, ".woff") || strings.HasSuffix(path, ".ttf") ||
			strings.HasSuffix(path, ".ico") {
			c.Next()
			return
		}
		gz := gzipPool.Get().(*gzip.Writer)
		gz.Reset(c.Writer)
		defer func() {
			gz.Close()
			gzipPool.Put(gz)
		}()
		// Gin's writer defaults to 404 until WriteHeader is called, and
		// http.ServeContent relies on the implicit 200 on first Write —
		// but the gzip writer writes straight to the underlying writer.
		// Pre-set 200; handlers can still override before writing.
		c.Writer.WriteHeader(http.StatusOK)
		c.Header("Content-Encoding", "gzip")
		c.Header("Vary", "Accept-Encoding")
		c.Writer = &gzipWriter{ResponseWriter: c.Writer, gz: gz}
		c.Next()
	}
}

// CacheHeaders gives hashed build assets and uniquely named uploads a long
// immutable cache lifetime; the entry HTML must always be revalidated so a
// new release is picked up immediately.
func CacheHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		switch {
		case strings.HasPrefix(path, "/assets/"):
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		case strings.HasPrefix(path, "/uploads/"):
			c.Header("Cache-Control", "public, max-age=2592000")
		case path == "/" || strings.HasSuffix(path, ".html"):
			c.Header("Cache-Control", "no-cache")
		}
		c.Next()
	}
}

// APILogger logs API requests only; static asset hits used to write one
// synchronous stdout line each, which dominates log volume on icon-heavy
// homepages.
func APILogger() gin.HandlerFunc {
	logger := gin.Logger()
	return func(c *gin.Context) {
		p := c.Request.URL.Path
		if p == "/" || strings.HasPrefix(p, "/assets/") ||
			strings.HasPrefix(p, "/uploads/") || strings.HasPrefix(p, "/custom/") ||
			p == "/favicon.ico" || p == "/favicon.svg" {
			c.Next()
			return
		}
		logger(c)
	}
}

func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}
