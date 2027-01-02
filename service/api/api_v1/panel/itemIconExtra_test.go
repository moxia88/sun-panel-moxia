package panel

import (
	"reflect"
	"sun-panel/api/api_v1/common/apiData/commonApiStructs"
	"testing"
)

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
