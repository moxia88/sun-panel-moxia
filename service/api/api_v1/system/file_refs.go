package system

import (
	"net/url"
	"strings"
)

// Referenced-image detection for CleanupUnusedIcons.
//
// A file must never be deleted while anything still references it, and
// references appear in many shapes: "/uploads/2026/1/1/ABC123.PNG",
// "my icon.png", "my%20icon.png", Chinese names raw or percent-encoded,
// names with parentheses, JSON-escaped forms. Tokenizing references with
// a filename regex misses exactly those shapes (spaces, uppercase
// extensions), so instead every candidate name (plus its URL-escaped
// variants) is searched, case-insensitively, in the joined reference
// text with one Aho-Corasick pass: O(text + total name length), not
// O(candidates x text). A substring hit keeps the file, which is the
// safe direction (may keep an unused file, never deletes a used one).

type refMatcher struct {
	next   []map[rune]int
	fail   []int
	output [][]string // candidate names ending at this state
}

func newRefMatcher(names []string) *refMatcher {
	m := &refMatcher{
		next:   []map[rune]int{{}},
		fail:   []int{0},
		output: [][]string{nil},
	}
	add := func(pattern, name string) {
		if pattern == "" {
			return
		}
		state := 0
		for _, r := range pattern {
			nxt, ok := m.next[state][r]
			if !ok {
				nxt = len(m.next)
				m.next[state][r] = nxt
				m.next = append(m.next, map[rune]int{})
				m.fail = append(m.fail, 0)
				m.output = append(m.output, nil)
			}
			state = nxt
		}
		m.output[state] = append(m.output[state], name)
	}
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		add(strings.ToLower(name), name)
		// Percent-encoded forms as they appear in stored URLs.
		add(strings.ToLower(url.PathEscape(name)), name)
		add(strings.ToLower(url.QueryEscape(name)), name)
	}
	// Build failure links breadth-first.
	queue := []int{}
	for _, child := range m.next[0] {
		m.fail[child] = 0
		queue = append(queue, child)
	}
	for len(queue) > 0 {
		state := queue[0]
		queue = queue[1:]
		for r, child := range m.next[state] {
			f := m.fail[state]
			for f != 0 {
				if _, ok := m.next[f][r]; ok {
					break
				}
				f = m.fail[f]
			}
			if nxt, ok := m.next[f][r]; ok && nxt != child {
				m.fail[child] = nxt
			} else {
				m.fail[child] = 0
			}
			m.output[child] = append(m.output[child], m.output[m.fail[child]]...)
			queue = append(queue, child)
		}
	}
	return m
}

// find returns the set of candidate names occurring in text
// (case-insensitive).
func (m *refMatcher) find(text string) map[string]bool {
	found := map[string]bool{}
	state := 0
	for _, r := range strings.ToLower(text) {
		for state != 0 {
			if _, ok := m.next[state][r]; ok {
				break
			}
			state = m.fail[state]
		}
		if nxt, ok := m.next[state][r]; ok {
			state = nxt
		}
		for _, name := range m.output[state] {
			found[name] = true
		}
	}
	return found
}

// referencedNames reports which of names are referenced by any of refs.
// Each reference is also URL-unescaped (best effort) so an encoded
// reference matches the raw file name and vice versa.
func referencedNames(names []string, refs []string) map[string]bool {
	if len(names) == 0 {
		return map[string]bool{}
	}
	var b strings.Builder
	for _, ref := range refs {
		b.WriteString(ref)
		b.WriteByte('\n')
		if decoded, err := url.PathUnescape(ref); err == nil && decoded != ref {
			b.WriteString(decoded)
			b.WriteByte('\n')
		}
	}
	text := strings.ReplaceAll(b.String(), "\\", "/")
	return newRefMatcher(names).find(text)
}
