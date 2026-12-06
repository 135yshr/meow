package meowrt

import "testing"

func ints(ns ...int64) *List {
	vs := make([]Value, len(ns))
	for i, n := range ns {
		vs[i] = NewInt(n)
	}
	return NewList(vs...)
}

func TestRange(t *testing.T) {
	if got := Range(NewInt(2), NewInt(5)).String(); got != "[2, 3, 4]" {
		t.Errorf("range(2, 5) = %s", got)
	}
	for _, c := range [][2]int64{{3, 3}, {5, 2}} {
		l, ok := Range(NewInt(c[0]), NewInt(c[1])).(*List)
		if !ok || l.Len() != 0 {
			t.Errorf("range(%d, %d) = %v, want an empty list", c[0], c[1], l)
		}
	}
}

func TestRangeNeedsInts(t *testing.T) {
	if _, ok := defectAsFurball(func() Value { return Range(NewString("a"), NewInt(2)) }).(*Furball); !ok {
		t.Error("range(\"a\", 2) should be a defect")
	}
	if _, ok := defectAsFurball(func() Value { return Range(NewInt(0), NewFloat(2)) }).(*Furball); !ok {
		t.Error("range(0, 2.0) should be a defect")
	}
}

func TestFlatMap(t *testing.T) {
	dup := NewFuncWithArity("dup", 1, func(a ...Value) Value {
		return NewList(a[0], a[0])
	})
	if got := FlatMap(ints(1, 2), dup).String(); got != "[1, 1, 2, 2]" {
		t.Errorf("flat_map = %s", got)
	}
	notList := NewFuncWithArity("id", 1, func(a ...Value) Value { return a[0] })
	if _, ok := defectAsFurball(func() Value { return FlatMap(ints(1), notList) }).(*Furball); !ok {
		t.Error("flat_map with a function that answers a non-list should be a defect")
	}
}

func TestEachCallsInOrder(t *testing.T) {
	var seen []int64
	f := NewFuncWithArity("note", 1, func(a ...Value) Value {
		seen = append(seen, a[0].(*Int).Val)
		return NewUnit()
	})
	if _, ok := Each(ints(3, 1, 2), f).(*UnitValue); !ok {
		t.Error("each should give back nil")
	}
	if len(seen) != 3 || seen[0] != 3 || seen[1] != 1 || seen[2] != 2 {
		t.Errorf("each called with %v", seen)
	}
}

func TestKeys(t *testing.T) {
	m := NewMap(map[string]Value{"b": NewInt(2), "a": NewInt(1), "c": NewInt(3)})
	if got := Keys(m).String(); got != "[a, b, c]" {
		t.Errorf("keys = %s", got)
	}
	if l, ok := Keys(NewMap(nil)).(*List); !ok || l.Len() != 0 {
		t.Errorf("scent of an empty basket = %v, want an empty list", l)
	}
	if _, ok := defectAsFurball(func() Value { return Keys(NewInt(1)) }).(*Furball); !ok {
		t.Error("keys(1) should be a defect")
	}
}
