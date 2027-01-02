package system

import "testing"

func TestReferencedNames(t *testing.T) {
	names := []string{
		"ABC123.PNG",
		"my icon.png",
		"中文图标.png",
		"icon (1).png",
		"unused.png",
		"a+b.jpg",
	}
	refs := []string{
		`{"src":"/uploads/2026/1/1/abc123.png"}`,                     // case-insensitive name+ext
		"/uploads/2026/1/1/my%20icon.png",                            // percent-encoded space
		"/uploads/2026/1/1/%E4%B8%AD%E6%96%87%E5%9B%BE%E6%A0%87.png", // encoded Chinese
		"see uploads\\2026\\icon (1).png here",                       // parens + backslashes
		"/uploads/a%2Bb.jpg",
	}
	found := referencedNames(names, refs)
	for _, name := range names[:4] {
		if !found[name] {
			t.Errorf("%q should be detected as referenced", name)
		}
	}
	if !found["a+b.jpg"] {
		t.Errorf("a+b.jpg should be detected via %%2B form")
	}
	if found["unused.png"] {
		t.Errorf("unused.png must not be reported as referenced")
	}
}

func TestReferencedNamesRawForms(t *testing.T) {
	names := []string{"my icon.png", "中文图标.png", "ABC123.PNG"}
	refs := []string{
		"/uploads/my icon.png",
		"头像：中文图标.png",
		"/uploads/ABC123.PNG?v=2",
	}
	found := referencedNames(names, refs)
	for _, name := range names {
		if !found[name] {
			t.Errorf("%q raw form not detected", name)
		}
	}
	if got := referencedNames(nil, refs); len(got) != 0 {
		t.Errorf("no names should match nothing, got %v", got)
	}
	if got := referencedNames(names, nil); len(got) != 0 {
		t.Errorf("no refs should match nothing, got %v", got)
	}
}
