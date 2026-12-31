package sucaiIcons

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestSanitizeSVG(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(
		`<svg id="svg" onload="alert(1)"><script>alert(2)</script><a href="javascript:alert(3)"><path d="M0 0"/></a></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	html, err := goquery.OuterHtml(sanitizeSVG(doc.Find("svg").First()))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"script", "onload", "javascript:"} {
		if strings.Contains(html, bad) {
			t.Fatalf("sanitized svg still contains %q: %s", bad, html)
		}
	}
	if !strings.Contains(html, "<path") {
		t.Fatalf("path lost: %s", html)
	}
}

func TestRecolorDark(t *testing.T) {
	in := `<svg><path fill="#000" stroke="#64748b"/><path fill="#ff5000"/><path style="fill:#333333"/></svg>`
	out := recolorDark(in)
	if strings.Contains(out, "#000") || strings.Contains(out, "#64748b") || strings.Contains(out, "#333333") {
		t.Fatalf("dark colors remain: %s", out)
	}
	if !strings.Contains(out, "#ff5000") {
		t.Fatalf("brand color lost: %s", out)
	}
}
