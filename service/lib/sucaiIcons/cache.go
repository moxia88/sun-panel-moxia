package sucaiIcons

import (
	"os"
	"strings"
	"sync"
	"time"
)

// Bounded TTL cache for icon search results. The previous sync.Map only
// ever grew: every keyword a user typed stayed in memory forever, and
// Iconify entries hold up to 64 base64 SVG previews each.
type searchCacheT struct {
	mu      sync.Mutex
	entries map[string]cacheEntry
	order   []string
	max     int
}

type cacheEntry struct {
	icons []Icon
	err   error
	at    time.Time
}

var searchCache = func() *searchCacheT {
	max := 128
	v := strings.ToLower(os.Getenv("SUN_PANEL_LOW_RESOURCE_MODE"))
	if v == "true" || v == "1" || v == "yes" {
		max = 32
	}
	return &searchCacheT{entries: map[string]cacheEntry{}, max: max}
}()

// get returns the entry when present and younger than ttl. Failures are
// cached briefly (negative cache) so a down upstream is not retried with
// the full retry ladder on every keystroke search.
func (c *searchCacheT) get(key string, ttl time.Duration) (cacheEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return entry, false
	}
	limit := ttl
	if entry.err != nil {
		limit = 60 * time.Second
	}
	if time.Since(entry.at) >= limit {
		delete(c.entries, key)
		return entry, false
	}
	return entry, true
}

func (c *searchCacheT) put(key string, entry cacheEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.entries[key]; !exists {
		c.order = append(c.order, key)
	}
	c.entries[key] = entry
	for len(c.entries) > c.max && len(c.order) > 0 {
		oldest := c.order[0]
		c.order = c.order[1:]
		delete(c.entries, oldest)
	}
	// Keep the order slice from growing without bound on re-puts.
	if len(c.order) > c.max*4 {
		c.order = append([]string{}, c.order[len(c.order)-c.max:]...)
	}
}
