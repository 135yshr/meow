package meowrt

import (
	"math"
	"testing"
)

func TestToJSONUInt(t *testing.T) {
	m := NewMap(map[string]Value{"n": NewUInt(math.MaxUint64)})
	got := ToJSON(NewList(NewUInt(0), NewUInt(7), m))
	want := `[0,7,{"n":18446744073709551615}]`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
