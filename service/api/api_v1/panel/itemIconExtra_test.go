package panel

import (
	"errors"
	"reflect"
	"sun-panel/api/api_v1/common/apiData/commonApiStructs"
	"testing"
)

var errTestNeg = errors.New("boom")

func TestDedupeSortItemsLastWins(t *testing.T) {
	in := []commonApiStructs.SortRequestItem{
		{Id: 1, Sort: 10},
		{Id: 2, Sort: 20},
		{Id: 1, Sort: 99},
		{Id: 3, Sort: 30},
		{Id: 2, Sort: 88},
	}
	want := []commonApiStructs.SortRequestItem{
		{Id: 1, Sort: 99},
		{Id: 3, Sort: 30},
		{Id: 2, Sort: 88},
	}
	if got := dedupeSortItems(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("dedupeSortItems = %v, want %v", got, want)
	}
	if got := dedupeSortItems(nil); len(got) != 0 {
		t.Fatalf("nil input should stay empty, got %v", got)
	}
}

func TestFaviconNegCache(t *testing.T) {
	host := "dead.example.invalid"
	if err := faviconNegLookup(host); err != nil {
		t.Fatalf("fresh host should not be cached: %v", err)
	}
	faviconNegStore(host, errTestNeg)
	if err := faviconNegLookup(host); err == nil || err.Error() != errTestNeg.Error() {
		t.Fatalf("stored failure should be returned, got %v", err)
	}
	// Expired entries are dropped on lookup.
	faviconNeg.Lock()
	e := faviconNeg.m[host]
	e.exp = e.exp.Add(-2 * faviconNegTTL)
	faviconNeg.m[host] = e
	faviconNeg.Unlock()
	if err := faviconNegLookup(host); err != nil {
		t.Fatalf("expired entry should miss, got %v", err)
	}
	faviconNegStore("", errTestNeg)
	if err := faviconNegLookup(""); err != nil {
		t.Fatalf("empty host must never cache, got %v", err)
	}
}
