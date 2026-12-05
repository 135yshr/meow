package meowrt_test

import (
	"math"
	"strings"
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
)

func TestIndexList(t *testing.T) {
	lst := meowrt.NewList(meowrt.NewInt(10), meowrt.NewInt(20), meowrt.NewInt(30))

	tests := []struct {
		name  string
		index int64
		want  string
	}{
		{"first", 0, "10"},
		{"middle", 1, "20"},
		{"last", 2, "30"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := defectAsFurball(func() meowrt.Value { return meowrt.Index(lst, meowrt.NewInt(tt.index)) })
			if got.String() != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got.String())
			}
		})
	}
}

func TestIndexListOutOfRange(t *testing.T) {
	lst := meowrt.NewList(meowrt.NewInt(10))

	for _, index := range []int64{-1, 1, 99} {
		got := defectAsFurball(func() meowrt.Value { return meowrt.Index(lst, meowrt.NewInt(index)) })
		f, ok := got.(*meowrt.Furball)
		if !ok {
			t.Fatalf("index %d: expected a Furball, got %T", index, got)
		}
		if !strings.Contains(f.Message, "out of range") {
			t.Errorf("index %d: expected an out-of-range message, got %q", index, f.Message)
		}
	}
}

// int is 32 bits on wasm, which backs the playground, so an index beyond its
// range must be rejected rather than silently truncated into a valid one.
func TestIndexListRejectsOutOfIntRange(t *testing.T) {
	lst := meowrt.NewList(meowrt.NewInt(10), meowrt.NewInt(20))

	for _, index := range []int64{math.MaxInt32 + 1, math.MaxInt64, math.MinInt64} {
		got := defectAsFurball(func() meowrt.Value { return meowrt.Index(lst, meowrt.NewInt(index)) })
		if _, ok := got.(*meowrt.Furball); !ok {
			t.Errorf("index %d: expected a Furball, got %s", index, got.String())
		}
	}
}

func TestIndexMap(t *testing.T) {
	m := meowrt.NewMap(map[string]meowrt.Value{
		"name": meowrt.NewString("Nyantyu"),
		"age":  meowrt.NewInt(3),
	})

	if got := meowrt.Index(m, meowrt.NewString("name")); got.String() != "Nyantyu" {
		t.Errorf("expected %q, got %q", "Nyantyu", got.String())
	}
	if got := meowrt.Index(m, meowrt.NewString("age")); got.String() != "3" {
		t.Errorf("expected %q, got %q", "3", got.String())
	}
}

// A missing key is a lookup miss, not an error: it reads as catnap so callers
// can test for it without needing to recover from a Furball.
func TestIndexMapMissingKeyIsNil(t *testing.T) {
	m := meowrt.NewMap(map[string]meowrt.Value{"name": meowrt.NewString("Nyantyu")})

	got := defectAsFurball(func() meowrt.Value { return meowrt.Index(m, meowrt.NewString("collar")) })
	if _, ok := got.(*meowrt.Furball); ok {
		t.Fatalf("expected a Nil value, got a Furball: %s", got.String())
	}
	if got.String() != "catnap" {
		t.Errorf("expected %q, got %q", "catnap", got.String())
	}
}

func TestIndexWrongKeyType(t *testing.T) {
	tests := []struct {
		name      string
		container meowrt.Value
		key       meowrt.Value
	}{
		{"list with string key", meowrt.NewList(meowrt.NewInt(1)), meowrt.NewString("a")},
		{"map with int key", meowrt.NewMap(map[string]meowrt.Value{"a": meowrt.NewInt(1)}), meowrt.NewInt(0)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := defectAsFurball(func() meowrt.Value { return meowrt.Index(tt.container, tt.key) })
			if _, ok := got.(*meowrt.Furball); !ok {
				t.Errorf("expected a Furball, got %T (%s)", got, got.String())
			}
		})
	}
}

// Indexing something that is not a container is a defect.
func TestIndexUnindexable(t *testing.T) {
	tests := []struct {
		name      string
		container meowrt.Value
	}{
		{"int", meowrt.NewInt(1)},
		{"string", meowrt.NewString("hi")},
		{"nil value", meowrt.NewNil()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := defectAsFurball(func() meowrt.Value { return meowrt.Index(tt.container, meowrt.NewInt(0)) })
			f, ok := got.(*meowrt.Furball)
			if !ok {
				t.Fatalf("expected a Furball, got %T", got)
			}
			if !strings.Contains(f.Message, "cannot index") {
				t.Errorf("expected a 'cannot index' message, got %q", f.Message)
			}
		})
	}
}
