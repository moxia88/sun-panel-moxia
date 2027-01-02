package lowresource

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		raw     string
		enabled bool
		ok      bool
	}{
		{"", false, true},
		{"true", true, true},
		{" TRUE ", true, true},
		{"1", true, true},
		{"Yes", true, true},
		{"on", true, true},
		{"false", false, true},
		{"0", false, true},
		{"no", false, true},
		{" OFF ", false, true},
		{"ture", false, false},
		{"2", false, false},
	}
	for _, tc := range cases {
		enabled, ok := Parse(tc.raw)
		if enabled != tc.enabled || ok != tc.ok {
			t.Errorf("Parse(%q) = (%v,%v), want (%v,%v)", tc.raw, enabled, ok, tc.enabled, tc.ok)
		}
	}
}
