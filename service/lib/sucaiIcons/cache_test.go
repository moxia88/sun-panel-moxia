package sucaiIcons

import (
	"errors"
	"testing"
	"time"
)

func icons(n int) []Icon {
	out := make([]Icon, n)
	for i := range out {
		out[i] = Icon{ID: "x"}
	}
	return out
}

func TestSearchCacheLRUEviction(t *testing.T) {
	c := newSearchCache(3)
	now := time.Now()
	c.put("a", cacheEntry{icons: icons(1), at: now})
	c.put("b", cacheEntry{icons: icons(1), at: now})
	c.put("c", cacheEntry{icons: icons(1), at: now})
	// Touch "a": it becomes most-recently-used, "b" is now LRU.
	if _, ok := c.get("a", time.Minute); !ok {
		t.Fatal("a should hit")
	}
	c.put("d", cacheEntry{icons: icons(1), at: now})
	if _, ok := c.get("b", time.Minute); ok {
		t.Error("b (LRU) should have been evicted")
	}
	for _, k := range []string{"a", "c", "d"} {
		if _, ok := c.get(k, time.Minute); !ok {
			t.Errorf("%s should still be cached", k)
		}
	}
	// Re-put also refreshes recency.
	c.put("c", cacheEntry{icons: icons(2), at: now})
	c.put("e", cacheEntry{icons: icons(1), at: now})
	if _, ok := c.get("a", time.Minute); ok {
		t.Error("a should have been evicted after c was refreshed")
	}
	if entry, ok := c.get("c", time.Minute); !ok || len(entry.icons) != 2 {
		t.Error("c should hold the updated entry")
	}
}

func TestSearchCacheEmptySuccessNotCached(t *testing.T) {
	c := newSearchCache(4)
	c.put("empty", cacheEntry{icons: []Icon{}, at: time.Now()})
	if _, ok := c.get("empty", 10*time.Minute); ok {
		t.Error("empty success must not be cached")
	}
	// Empty put also drops a previous entry.
	c.put("k", cacheEntry{icons: icons(1), at: time.Now()})
	c.put("k", cacheEntry{icons: nil, at: time.Now()})
	if _, ok := c.get("k", 10*time.Minute); ok {
		t.Error("empty put should drop previous entry")
	}
}

func TestSearchCacheNegativeAndPartialShortTTL(t *testing.T) {
	c := newSearchCache(4)
	old := time.Now().Add(-61 * time.Second)
	c.put("err", cacheEntry{err: errors.New("down"), at: old})
	if _, ok := c.get("err", 10*time.Minute); ok {
		t.Error("negative entry older than 60s must expire")
	}
	c.put("err2", cacheEntry{err: errors.New("down"), at: time.Now()})
	if _, ok := c.get("err2", 10*time.Minute); !ok {
		t.Error("fresh negative entry should hit")
	}
	c.put("partial", cacheEntry{icons: icons(1), partial: true, at: old})
	if _, ok := c.get("partial", 10*time.Minute); ok {
		t.Error("partial entry older than 60s must expire")
	}
	c.put("full", cacheEntry{icons: icons(1), at: old})
	if _, ok := c.get("full", 10*time.Minute); !ok {
		t.Error("full entry should live for the whole TTL")
	}
}
