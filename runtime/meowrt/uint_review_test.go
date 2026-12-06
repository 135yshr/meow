package meowrt

import (
	"math"
	"testing"
)

func TestSortUInt(t *testing.T) {
	u := func(x uint64) Value { return NewUInt(x) }
	got := Sort(NewList(u(math.MaxUint64), u(2), u(math.MaxUint64-1), u(1))).(*List)
	want := []uint64{1, 2, math.MaxUint64 - 1, math.MaxUint64}
	for i, w := range want {
		if got.Items[i].(*UInt).Val != w {
			t.Errorf("item %d = %s, want %d", i, got.Items[i], w)
		}
	}
	expectDefect(t, "sort cannot order a litter holding both UInt and number", func() Value {
		return Sort(NewList(u(1), NewInt(2)))
	})
}
