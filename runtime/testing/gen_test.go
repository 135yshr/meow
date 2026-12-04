package meowtest

import (
	"math"
	"testing"
	"unicode/utf8"

	"github.com/135yshr/meow/runtime/meowrt"
)

func genN(t *testing.T, name string, seed uint64, n int) []meowrt.Value {
	t.Helper()
	g, ok := GenFor(name)
	if !ok {
		t.Fatalf("no generator for %s", name)
	}
	r := NewRand(seed)
	out := make([]meowrt.Value, n)
	for i := range out {
		out[i] = g.Generate(r, i)
	}
	return out
}

func strs(vs []meowrt.Value) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = v.String()
	}
	return out
}

func TestGenSameSeedSameSequence(t *testing.T) {
	for _, name := range []string{"int", "float", "bool", "string", "list", "int8", "uint64"} {
		a, b := strs(genN(t, name, 42, 100)), strs(genN(t, name, 42, 100))
		for i := range a {
			if a[i] != b[i] {
				t.Fatalf("%s: seed 42 gave different values at %d: %q vs %q", name, i, a[i], b[i])
			}
		}
	}
}

func TestGenInt8Range(t *testing.T) {
	var lo, hi bool
	for _, v := range genN(t, "int8", 1, 10000) {
		n := meowrt.AsSized[int64](v)
		if n < -128 || n > 127 {
			t.Fatalf("int8 out of range: %d", n)
		}
		lo = lo || n == -128
		hi = hi || n == 127
	}
	if !lo || !hi {
		t.Errorf("int8 missed an end: -128=%v 127=%v", lo, hi)
	}
}

func TestGenUint64(t *testing.T) {
	var zero, top bool
	for _, v := range genN(t, "uint64", 1, 1000) {
		s := v.String()
		if s[0] == '-' {
			t.Fatalf("uint64 negative: %s", s)
		}
		zero = zero || s == "0"
		top = top || s == "18446744073709551615"
	}
	if !zero || !top {
		t.Errorf("uint64 missed an end: 0=%v max=%v", zero, top)
	}
}

func TestGenIntEdges(t *testing.T) {
	seen := map[int64]bool{}
	for _, v := range genN(t, "int", 7, 100) {
		seen[v.(*meowrt.Int).Val] = true
	}
	for _, e := range []int64{0, -1, 1, math.MinInt64, math.MaxInt64} {
		if !seen[e] {
			t.Errorf("int edge %d missing", e)
		}
	}
}

func TestGenStringEdgesAndMultibyte(t *testing.T) {
	var empty, multi bool
	for _, v := range genN(t, "string", 7, 100) {
		s := v.(*meowrt.String).Val
		if n := utf8.RuneCountInString(s); n > MaxLen {
			t.Fatalf("string too long: %d", n)
		}
		empty = empty || s == ""
		multi = multi || len(s) > utf8.RuneCountInString(s)
	}
	if !empty || !multi {
		t.Errorf("empty=%v multibyte=%v", empty, multi)
	}
}

func TestGenListEdgesAndLength(t *testing.T) {
	var empty bool
	for _, v := range genN(t, "list", 7, 100) {
		n := len(v.(*meowrt.List).Items)
		if n > MaxLen {
			t.Fatalf("list too long: %d", n)
		}
		empty = empty || n == 0
	}
	if !empty {
		t.Error("empty list missing")
	}
}

func TestGenForUnknown(t *testing.T) {
	if _, ok := GenFor("nope"); ok {
		t.Error("GenFor(nope) should fail")
	}
}
