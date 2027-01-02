package router

import (
	"bufio"
	"compress/gzip"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Two pools by payload kind: API JSON is generated per request, so
// BestSpeed keeps CPU off the NAS; hashed /assets/ files are immutable
// and re-served for a year, so DefaultCompression's smaller bytes win
// on every repeat visit (and the level is still cheap for JS/CSS).
var gzipPool = sync.Pool{
	New: func() interface{} {
		w, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
		return w
	},
}

var gzipPoolAssets = sync.Pool{
	New: func() interface{} {
		w, _ := gzip.NewWriterLevel(io.Discard, gzip.DefaultCompression)
		return w
	},
}

// gzipMinSize is the smallest body worth compressing; smaller responses
// (most API replies) are sent as-is instead of paying gzip framing.
const gzipMinSize = 1024

// acceptsGzip parses Accept-Encoding properly: "gzip;q=0" means the
// client refuses gzip even though the token is present, and "*" counts
// only when gzip itself is not listed.
func acceptsGzip(header string) bool {
	gzipQ, starQ := -1.0, -1.0
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, params, _ := strings.Cut(part, ";")
		name = strings.ToLower(strings.TrimSpace(name))
		q := 1.0
		for _, param := range strings.Split(params, ";") {
			param = strings.TrimSpace(param)
			if strings.HasPrefix(strings.ToLower(param), "q=") {
				if v, err := strconv.ParseFloat(strings.TrimSpace(param[2:]), 64); err == nil {
					q = v
				}
			}
		}
		switch name {
		case "gzip":
			gzipQ = q
		case "*":
			starQ = q
		}
	}
	if gzipQ >= 0 {
		return gzipQ > 0
	}
	return starQ > 0
}

type gzipMode int

const (
	gzipUndecided gzipMode = iota
	gzipRaw
	gzipOn
)

// gzipWriter buffers the start of a 200 response until it is large enough
// to be worth compressing. Non-200 statuses (404, 304, 206, redirects,
// errors) are forwarded immediately and never compressed, and no status
// is preset: handlers and http.ServeContent keep full control, so
// conditional (304) and Range (206) replies survive intact.
type gzipWriter struct {
	gin.ResponseWriter
	gz            *gzip.Writer
	status        int // 0 = handler has not chosen one yet
	mode          gzipMode
	buf           []byte
	headerWritten bool
	bodyBytes     int
}

func (w *gzipWriter) forwardHeader() {
	if w.headerWritten {
		return
	}
	if w.status == 0 {
		w.status = http.StatusOK
	}
	w.headerWritten = true
	w.ResponseWriter.WriteHeader(w.status)
	w.ResponseWriter.WriteHeaderNow()
}

func (w *gzipWriter) startRaw() {
	if w.mode != gzipUndecided {
		return
	}
	w.mode = gzipRaw
	w.forwardHeader()
	if len(w.buf) > 0 {
		_, _ = w.ResponseWriter.Write(w.buf)
		w.buf = nil
	}
}

func (w *gzipWriter) startGzip() {
	if w.mode != gzipUndecided {
		return
	}
	w.mode = gzipOn
	header := w.Header()
	header.Del("Content-Length")
	header.Set("Content-Encoding", "gzip")
	if !strings.Contains(header.Get("Vary"), "Accept-Encoding") {
		header.Add("Vary", "Accept-Encoding")
	}
	w.gz.Reset(w.ResponseWriter)
	w.forwardHeader()
	if len(w.buf) > 0 {
		_, _ = w.gz.Write(w.buf)
		w.buf = nil
	}
}

// compressible reports whether the buffered 200 response may be gzipped.
func (w *gzipWriter) compressible() bool {
	if w.status != http.StatusOK {
		return false
	}
	header := w.Header()
	if header.Get("Content-Encoding") != "" || header.Get("ETag") != "" {
		return false
	}
	contentType := strings.ToLower(strings.TrimSpace(strings.Split(header.Get("Content-Type"), ";")[0]))
	switch {
	case contentType == "", strings.HasPrefix(contentType, "text/"),
		contentType == "application/json", contentType == "application/javascript",
		contentType == "application/xml", contentType == "image/svg+xml":
		return true
	default:
		return false
	}
}

func (w *gzipWriter) WriteHeader(code int) {
	if w.headerWritten || code <= 0 {
		return
	}
	w.status = code
	if code != http.StatusOK {
		// Only 200 is ever compressed; anything else goes out now so
		// error/redirect/304 handling (including gin Recovery) works.
		// A still-buffered partial 200 body is dropped, not sent under
		// the error status.
		w.buf = nil
		w.startRaw()
	}
}

func (w *gzipWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	w.bodyBytes += len(data)
	switch w.mode {
	case gzipRaw:
		return w.ResponseWriter.Write(data)
	case gzipOn:
		return w.gz.Write(data)
	default:
		w.buf = append(w.buf, data...)
		if len(w.buf) >= gzipMinSize {
			if w.compressible() {
				w.startGzip()
			} else {
				w.startRaw()
			}
		}
		return len(data), nil
	}
}

func (w *gzipWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

// finish flushes a still-buffered (small) response uncompressed.
func (w *gzipWriter) finish() {
	if w.mode == gzipUndecided {
		w.startRaw()
	}
}

func (w *gzipWriter) Flush() {
	if w.mode == gzipUndecided {
		if w.status == http.StatusOK && len(w.buf) > 0 && w.compressible() {
			w.startGzip()
		} else {
			w.startRaw()
		}
	}
	if w.mode == gzipOn {
		_ = w.gz.Flush()
	}
	w.ResponseWriter.Flush()
}

func (w *gzipWriter) WriteHeaderNow() {
	if w.mode == gzipUndecided {
		w.startRaw()
		return
	}
	w.forwardHeader()
}

func (w *gzipWriter) Status() int {
	if w.status != 0 {
		return w.status
	}
	return w.ResponseWriter.Status()
}

func (w *gzipWriter) Size() int {
	if !w.headerWritten && w.bodyBytes == 0 {
		return -1
	}
	return w.bodyBytes
}

func (w *gzipWriter) Written() bool {
	return w.headerWritten
}

func (w *gzipWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return w.ResponseWriter.Hijack()
}

// Gzip compresses large-enough 200 text-like responses (API JSON,
// JS/CSS/HTML/SVG). Already compressed media (images, fonts, archives),
// uploads, Range requests and HEAD are passed through untouched.
func Gzip() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodHead ||
			c.GetHeader("Range") != "" ||
			!acceptsGzip(c.GetHeader("Accept-Encoding")) {
			c.Next()
			return
		}
		path := strings.ToLower(c.Request.URL.Path)
		if strings.HasPrefix(path, "/uploads/") {
			c.Next()
			return
		}
		for _, ext := range []string{
			".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".avif",
			".woff2", ".woff", ".ttf", ".ico", ".mp4", ".zip", ".gz",
		} {
			if strings.HasSuffix(path, ext) {
				c.Next()
				return
			}
		}
		pool := &gzipPool
		if strings.HasPrefix(path, "/assets/") {
			pool = &gzipPoolAssets
		}
		gz := pool.Get().(*gzip.Writer)
		writer := &gzipWriter{ResponseWriter: c.Writer, gz: gz}
		c.Writer = writer
		defer func() {
			if writer.mode == gzipOn {
				_ = gz.Close()
			}
			pool.Put(gz)
		}()
		c.Next()
		writer.finish()
	}
}

// cacheHeaderWriter applies the long-cache rule at the moment the status
// is actually written, and only for 200: a 404/304 must not inherit a
// year-long immutable cache header.
type cacheHeaderWriter struct {
	gin.ResponseWriter
	cacheControl string
	applied      bool
}

func (w *cacheHeaderWriter) WriteHeader(code int) {
	if !w.applied {
		w.applied = true
		if code == http.StatusOK && w.cacheControl != "" {
			w.Header().Set("Cache-Control", w.cacheControl)
		}
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *cacheHeaderWriter) Write(data []byte) (int, error) {
	if !w.applied {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}

func (w *cacheHeaderWriter) WriteHeaderNow() {
	if !w.applied {
		w.WriteHeader(w.ResponseWriter.Status())
	}
	w.ResponseWriter.WriteHeaderNow()
}

func (w *cacheHeaderWriter) Flush() {
	w.WriteHeaderNow()
	w.ResponseWriter.Flush()
}

func (w *cacheHeaderWriter) WriteString(s string) (int, error) {
	if !w.applied {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.WriteString(s)
}

// CacheHeaders gives hashed build assets a long immutable cache lifetime
// and uploads a private one (they are user files, not shared-cache
// material); the entry HTML must always be revalidated so a new release
// is picked up immediately. Long cache headers are only sent on 200.
func CacheHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		switch {
		case strings.HasPrefix(path, "/assets/"):
			c.Writer = &cacheHeaderWriter{ResponseWriter: c.Writer, cacheControl: "public, max-age=31536000, immutable"}
		case strings.HasPrefix(path, "/uploads/"):
			c.Writer = &cacheHeaderWriter{ResponseWriter: c.Writer, cacheControl: "private, max-age=2592000"}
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
