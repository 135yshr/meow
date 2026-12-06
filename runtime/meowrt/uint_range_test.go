package meowrt

import (
	"math"
	"testing"
)

func TestMatchRangeValueUInt(t *testing.T) {
	u := func(x uint64) Value { return NewUInt(x) }
	tests := []struct {
		name         string
		v, low, high Value
		want         bool
	}{
		{"inside", u(2), u(1), u(3), true},
		{"low edge", u(1), u(1), u(3), true},
		{"high edge", u(3), u(1), u(3), true},
		{"below", u(0), u(1), u(3), false},
		{"above", u(4), u(1), u(3), false},
		{"past 2^53, exact", u(math.MaxUint64), u(math.MaxUint64 - 1), u(math.MaxUint64), true},
		{"past 2^53, just out", u(math.MaxUint64 - 2), u(math.MaxUint64 - 1), u(math.MaxUint64), false},
		{"mixed with an Int bound", u(2), NewInt(1), NewInt(3), false},
		{"an Int subject, UInt bounds", NewInt(2), u(1), u(3), false},
	}
	for _, tt := range tests {
		if got := MatchRangeValue(tt.v, tt.low, tt.high); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
