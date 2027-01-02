// Package iconColors extracts dominant colours from an icon image on the
// server, for icons the browser cannot read through canvas (cross-origin
// images without CORS headers, e.g. DuckDuckGo favicons).
package iconColors

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sun-panel/lib/sharedhttp"
	"time"
)

// Fetch loads icon bytes from an http(s) URL or a local uploads path.
func Fetch(src string) ([]byte, error) {
	return FetchContext(context.Background(), src)
}

func FetchContext(ctx context.Context, src string) ([]byte, error) {
	if strings.HasPrefix(src, "/uploads/") || strings.HasPrefix(src, "uploads/") {
		clean := filepath.Clean("/" + strings.TrimPrefix(src, "/"))
		if !strings.HasPrefix(clean, "/uploads/") {
			return nil, fmt.Errorf("invalid path")
		}
		f, err := os.Open("." + clean)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return io.ReadAll(io.LimitReader(f, 2*1024*1024))
	}
	if !strings.HasPrefix(src, "http://") && !strings.HasPrefix(src, "https://") {
		return nil, fmt.Errorf("unsupported url")
	}
	client := sharedhttp.Client(12 * time.Second)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Sun-Panel)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
}

type bucket struct{ r, g, b, w float64 }

// Extract returns the dominant colour and up to 10 palette colours as hex.
func Extract(data []byte) (string, []string, error) {
	// SVG: collect fill/stop colours.
	if bytes.Contains(data[:min(len(data), 512)], []byte("<svg")) || bytes.Contains(data[:min(len(data), 512)], []byte("<?xml")) {
		return extractSVG(data)
	}
	// ICO: embedded PNG entries decode directly; find the largest PNG.
	if len(data) > 8 && data[0] == 0 && data[1] == 0 && data[2] == 1 && data[3] == 0 {
		if png := largestICOEntry(data); png != nil {
			data = png
		} else if img := decodeICOBMP(data); img != nil {
			return extractImage(img)
		}
	}
	// Reject decompression bombs before allocating the full bitmap:
	// a small compressed file can declare hundreds of megapixels.
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		if cfg.Width > 4096 || cfg.Height > 4096 || int64(cfg.Width)*int64(cfg.Height) > 16*1024*1024 {
			return "", nil, fmt.Errorf("image too large: %dx%d", cfg.Width, cfg.Height)
		}
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", nil, err
	}
	return extractImage(img)
}

func extractImage(img image.Image) (string, []string, error) {
	bounds := img.Bounds()
	stepX := max(1, bounds.Dx()/64)
	stepY := max(1, bounds.Dy()/64)
	buckets := map[[3]int]*bucket{}
	var dr, dg, db, dw float64
	for y := bounds.Min.Y; y < bounds.Max.Y; y += stepY {
		for x := bounds.Min.X; x < bounds.Max.X; x += stepX {
			r16, g16, b16, a16 := img.At(x, y).RGBA()
			a := float64(a16) / 65535
			if a < 0.5 {
				continue
			}
			r, g, b := float64(r16>>8), float64(g16>>8), float64(b16>>8)
			key := [3]int{int(r) >> 4, int(g) >> 4, int(b) >> 4}
			cur := buckets[key]
			if cur == nil {
				cur = &bucket{}
				buckets[key] = cur
			}
			cur.r += r * a
			cur.g += g * a
			cur.b += b * a
			cur.w += a
			mx := math.Max(r, math.Max(g, b))
			mn := math.Min(r, math.Min(g, b))
			sat := 0.0
			if mx > 0 {
				sat = (mx - mn) / mx
			}
			weight := a * (0.25 + sat*sat*2)
			dr += r * weight
			dg += g * weight
			db += b * weight
			dw += weight
		}
	}
	if dw == 0 {
		return "", nil, fmt.Errorf("no opaque pixels")
	}
	dominant := hex(dr/dw, dg/dw, db/dw)
	sorted := make([]*bucket, 0, len(buckets))
	for _, v := range buckets {
		sorted = append(sorted, v)
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].w > sorted[j].w })
	var palette []string
	var picked [][3]float64
	for _, c := range sorted {
		rgb := [3]float64{c.r / c.w, c.g / c.w, c.b / c.w}
		near := false
		for _, p := range picked {
			if math.Hypot(p[0]-rgb[0], math.Hypot(p[1]-rgb[1], p[2]-rgb[2])) < 48 {
				near = true
				break
			}
		}
		if near {
			continue
		}
		picked = append(picked, rgb)
		palette = append(palette, hex(rgb[0], rgb[1], rgb[2]))
		if len(palette) >= 10 {
			break
		}
	}
	return dominant, palette, nil
}

var svgColorRe = regexp.MustCompile(`(?i)(?:fill|stop-color|color)\s*[:=]\s*["']?\s*(#[0-9a-f]{3,8})`)

func extractSVG(data []byte) (string, []string, error) {
	counts := map[string]int{}
	var order []string
	for _, m := range svgColorRe.FindAllSubmatch(data, -1) {
		c := strings.ToLower(string(m[1]))
		if len(c) == 4 {
			c = "#" + string([]byte{c[1], c[1], c[2], c[2], c[3], c[3]})
		}
		if len(c) > 7 {
			c = c[:7]
		}
		if counts[c] == 0 {
			order = append(order, c)
		}
		counts[c]++
	}
	if len(order) == 0 {
		return "", nil, fmt.Errorf("no colours in svg")
	}
	sort.Slice(order, func(i, j int) bool { return counts[order[i]] > counts[order[j]] })
	if len(order) > 10 {
		order = order[:10]
	}
	return order[0], order, nil
}

func largestICOEntry(data []byte) []byte {
	count := int(data[4]) | int(data[5])<<8
	var best []byte
	for i := 0; i < count; i++ {
		off := 6 + i*16
		if off+16 > len(data) {
			break
		}
		size := int(data[off+8]) | int(data[off+9])<<8 | int(data[off+10])<<16 | int(data[off+11])<<24
		pos := int(data[off+12]) | int(data[off+13])<<8 | int(data[off+14])<<16 | int(data[off+15])<<24
		if pos+size <= len(data) && size > len(best) && bytes.HasPrefix(data[pos:], []byte{0x89, 'P', 'N', 'G'}) {
			best = data[pos : pos+size]
		}
	}
	return best
}

func hex(r, g, b float64) string {
	clamp := func(v float64) int {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return int(math.Round(v))
	}
	return fmt.Sprintf("#%02x%02x%02x", clamp(r), clamp(g), clamp(b))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// decodeICOBMP decodes the largest 32bpp BMP entry of an ICO file.
func decodeICOBMP(data []byte) image.Image {
	count := int(data[4]) | int(data[5])<<8
	var best []byte
	bestW := 0
	for i := 0; i < count; i++ {
		off := 6 + i*16
		if off+16 > len(data) {
			break
		}
		w := int(data[off])
		if w == 0 {
			w = 256
		}
		size := int(data[off+8]) | int(data[off+9])<<8 | int(data[off+10])<<16 | int(data[off+11])<<24
		pos := int(data[off+12]) | int(data[off+13])<<8 | int(data[off+14])<<16 | int(data[off+15])<<24
		if pos+size <= len(data) && w > bestW {
			best, bestW = data[pos:pos+size], w
		}
	}
	if len(best) < 40 {
		return nil
	}
	headerSize := int(best[0]) | int(best[1])<<8 | int(best[2])<<16 | int(best[3])<<24
	width := int(int32(uint32(best[4]) | uint32(best[5])<<8 | uint32(best[6])<<16 | uint32(best[7])<<24))
	height := int(int32(uint32(best[8])|uint32(best[9])<<8|uint32(best[10])<<16|uint32(best[11])<<24)) / 2
	bpp := int(best[14]) | int(best[15])<<8
	if width <= 0 || height <= 0 || width > 1024 || height > 1024 || bpp != 32 || headerSize < 40 || headerSize > len(best) {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	pix := best[headerSize:]
	for y := 0; y < height; y++ {
		srcY := height - 1 - y
		for x := 0; x < width; x++ {
			i := (srcY*width + x) * 4
			if i+4 > len(pix) {
				return img
			}
			o := img.PixOffset(x, y)
			img.Pix[o+0] = pix[i+2]
			img.Pix[o+1] = pix[i+1]
			img.Pix[o+2] = pix[i+0]
			img.Pix[o+3] = pix[i+3]
		}
	}
	return img
}
