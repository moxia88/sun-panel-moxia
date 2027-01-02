package sucaiIcons

import (
	"container/list"
	"sync"
	"time"

	"sun-panel/lib/lowresource"
)

// Bounded LRU TTL cache for icon search results. The previous sync.Map
// only ever grew: every keyword a user typed stayed in memory forever,
// and Iconify entries hold up to 64 base64 SVG previews each.
type searchCacheT struct {
	mu      sync.Mutex
	entries map[string]*list.Element
	order   *list.List // front = most recently used
	max     int
}

type cacheEntry struct {
	key     string
	icons   []Icon
	err     error
	partial bool // incomplete success (some previews failed): short TTL
	at      time.Time
}

var searchCache = func() *searchCacheT {
	max := 128
	if lowresource.Enabled() {
		max = 32
	}
	return newSearchCache(max)
}()

func newSearchCache(max int) *searchCacheT {
	return &searchCacheT{
		entries: map[string]*list.Element{},
		order:   list.New(),
		max:     max,
	}
}

func (c *searchCacheT) removeLocked(el *list.Element) {
	entry := el.Value.(cacheEntry)
	delete(c.entries, entry.key)
	c.order.Remove(el)
}

// get returns the entry when present and younger than ttl, marking it
// most-recently-used. Failures and partial successes are cached only
// briefly (60s negative/short cache) so a down or flaky upstream is not
// retried with the full retry ladder on every keystroke search, but
// also does not stick for the full TTL.
func (c *searchCacheT) get(key string, ttl time.Duration) (cacheEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.entries[key]
	if !ok {
		return cacheEntry{}, false
	}
	entry := el.Value.(cacheEntry)
	limit := ttl
	if entry.err != nil || entry.partial {
		limit = 60 * time.Second
	}
	if time.Since(entry.at) >= limit {
		c.removeLocked(el)
		return cacheEntry{}, false
	}
	c.order.MoveToFront(el)
	return entry, true
}

func (c *searchCacheT) put(key string, entry cacheEntry) {
	// An empty success is not cached at all: it usually means the
	// upstream page changed or hiccuped, and caching it would hide
	// results for the whole TTL.
	if entry.err == nil && len(entry.icons) == 0 {
		c.mu.Lock()
		if el, ok := c.entries[key]; ok {
			c.removeLocked(el)
		}
		c.mu.Unlock()
		return
	}
	entry.key = key
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.entries[key]; ok {
		el.Value = entry
		c.order.MoveToFront(el)
	} else {
		c.entries[key] = c.order.PushFront(entry)
	}
	for len(c.entries) > c.max {
		back := c.order.Back()
		if back == nil {
			break
		}
		c.removeLocked(back)
	}
}
