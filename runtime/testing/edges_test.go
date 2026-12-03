package meowtest

import (
	"math"
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
)

// A list meets the element type's edge values too, not only by chance.
func TestListElementsMeetEdgeValues(t *testing.T) {
	seen := map[int64]bool{}
	for _, v := range genN(t, "list", 3, 100) {
		for _, e := range v.(*meowrt.List).Items {
			seen[e.(*meowrt.Int).Val] = true
		}
	}
	for _, edge := range []int64{math.MinInt64, math.MaxInt64} {
		if !seen[edge] {
			t.Errorf("no list held %d", edge)
		}
	}
}

// Two arguments of one run are not the same edge value twice.
func TestEdgeValuesAreNotPairedWithThemselves(t *testing.T) {
	var offDiagonal bool
	prop := func(a []meowrt.Value) *Failure {
		if a[0].String() != a[1].String() {
			offDiagonal = true
		}
		return nil
	}
	runProp("p", []string{"a", "b"}, []string{"int", "int"}, nil,
		func(args ...meowrt.Value) meowrt.Value {
			prop(args)
			return meowrt.NewNil()
		}, 1, 10, "")
	if !offDiagonal {
		t.Error("the edge phase only paired each edge value with itself")
	}
}
