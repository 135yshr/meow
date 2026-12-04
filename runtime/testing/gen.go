package meowtest

import (
	"math"
	"math/rand/v2"

	"github.com/135yshr/meow/runtime/meowrt"
)

// MaxLen is the longest a generated string (in characters) or list can be.
// It is a fixed value in this first version.
const MaxLen = 20

// edgeSkip is an index past every generator's edge values.
const edgeSkip = 1000

// edgeListWindow is how many lists, after the empty one and the one-element
// one, take their elements from the element type's edge values.
const edgeListWindow = 8

// Gen makes the inputs of one type for a property, and knows how to make a
// failing one smaller. It uses nothing but the standard library.
type Gen struct {
	// Name is the type's name: "int", "string", "list", ...
	Name string
	// Generate makes the i-th input of a run. The first inputs of a run are
	// the type's edge values, so a run of a few dozen inputs always meets
	// them; the rest are drawn from r. The same r state and i give the same
	// value.
	Generate func(r *rand.Rand, i int) meowrt.Value
	// Shrink lists values simpler than v, the simplest first. It is empty
	// when v cannot be made simpler.
	Shrink func(v meowrt.Value) []meowrt.Value
}

// NewRand makes the random source of a run from its seed: the same seed gives
// the same sequence of values.
func NewRand(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
}

// GenFor returns the generator of a type by name: int, float, bool, string,
// list (of int), or a sized integer such as int8 or uint64. The bool result
// is false for a type it does not know.
func GenFor(typeName string) (Gen, bool) {
	switch typeName {
	case "int":
		return IntGen(), true
	case "float":
		return FloatGen(), true
	case "bool":
		return BoolGen(), true
	case "string":
		return StringGen(), true
	case "list":
		return ListGen(IntGen()), true
	}
	if k, ok := sizedKinds[typeName]; ok {
		return SizedGen(k), true
	}
	return Gen{}, false
}

// pick returns the i-th edge value while there are some left, and reports
// whether it did.
func pick[T any](edges []T, i int) (T, bool) {
	if i >= 0 && i < len(edges) {
		return edges[i], true
	}
	var zero T
	return zero, false
}

// IntGen generates ints. Edges: 0, -1, 1, the smallest and the largest.
func IntGen() Gen {
	edges := []int64{0, -1, 1, math.MinInt64, math.MaxInt64}
	return Gen{
		Name: "int",
		Generate: func(r *rand.Rand, i int) meowrt.Value {
			if v, ok := pick(edges, i); ok {
				return meowrt.NewInt(v)
			}
			if r.IntN(2) == 0 {
				return meowrt.NewInt(int64(r.IntN(201)) - 100)
			}
			return meowrt.NewInt(int64(r.Uint64()))
		},
		Shrink: func(v meowrt.Value) []meowrt.Value {
			n, ok := v.(*meowrt.Int)
			if !ok {
				return nil
			}
			var out []meowrt.Value
			for _, c := range shrinkInt64(n.Val) {
				out = append(out, meowrt.NewInt(c))
			}
			return out
		},
	}
}

var sizedKinds = map[string]meowrt.NumKind{
	"int8": meowrt.KInt8, "int16": meowrt.KInt16, "int32": meowrt.KInt32, "int64": meowrt.KInt64,
	"uint": meowrt.KUint, "uint8": meowrt.KUint8, "uint16": meowrt.KUint16,
	"uint32": meowrt.KUint32, "uint64": meowrt.KUint64,
}

func kindWidth(k meowrt.NumKind) uint {
	switch k {
	case meowrt.KInt8, meowrt.KUint8:
		return 8
	case meowrt.KInt16, meowrt.KUint16:
		return 16
	case meowrt.KInt32, meowrt.KUint32:
		return 32
	}
	return 64
}

func kindSigned(k meowrt.NumKind) bool { return k >= meowrt.KInt8 && k <= meowrt.KInt64 }

// SizedGen generates a sized integer kind, over its whole range. Edges: 0, 1,
// the smallest and the largest, and -1 for a signed kind.
func SizedGen(k meowrt.NumKind) Gen {
	w := kindWidth(k)
	signed := kindSigned(k)
	var edges []uint64 // bit patterns; NewSized truncates them to the width
	if signed {
		edges = []uint64{0, ^uint64(0), 1, uint64(1) << (w - 1), uint64(1)<<(w-1) - 1}
	} else {
		maxv := ^uint64(0)
		if w < 64 {
			maxv = uint64(1)<<w - 1
		}
		edges = []uint64{0, 1, maxv}
	}
	return Gen{
		Name: k.String(),
		Generate: func(r *rand.Rand, i int) meowrt.Value {
			if b, ok := pick(edges, i); ok {
				return meowrt.NewSized(k, b)
			}
			if r.IntN(2) == 0 {
				return meowrt.NewSized(k, uint64(r.IntN(201))-100)
			}
			return meowrt.NewSized(k, r.Uint64())
		},
		Shrink: func(v meowrt.Value) []meowrt.Value {
			if _, ok := v.(*meowrt.Sized); !ok {
				return nil
			}
			var out []meowrt.Value
			if signed {
				for _, c := range shrinkInt64(meowrt.AsSized[int64](v)) {
					out = append(out, meowrt.NewSized(k, c))
				}
			} else {
				for _, c := range shrinkUint64(meowrt.AsSized[uint64](v)) {
					out = append(out, meowrt.NewSized(k, c))
				}
			}
			return out
		},
	}
}

// FloatGen generates finite floats. Edges: 0, 1, -1.
func FloatGen() Gen {
	edges := []float64{0, 1, -1}
	return Gen{
		Name: "float",
		Generate: func(r *rand.Rand, i int) meowrt.Value {
			if v, ok := pick(edges, i); ok {
				return meowrt.NewFloat(v)
			}
			if r.IntN(2) == 0 {
				return meowrt.NewFloat(float64(r.IntN(2001)-1000) / 10)
			}
			return meowrt.NewFloat((r.Float64()*2 - 1) * 1e9)
		},
		Shrink: func(v meowrt.Value) []meowrt.Value {
			f, ok := v.(*meowrt.Float)
			if !ok || f.Val == 0 || math.IsNaN(f.Val) || math.IsInf(f.Val, 0) {
				return nil
			}
			cands := []float64{0}
			if t := math.Trunc(f.Val); t != f.Val {
				cands = append(cands, t)
			}
			if f.Val < 0 {
				cands = append(cands, -f.Val)
			}
			cands = append(cands, f.Val/2)
			var out []meowrt.Value
			for _, c := range cands {
				out = append(out, meowrt.NewFloat(c))
			}
			return out
		},
	}
}

// BoolGen generates bools; false is the simpler one.
func BoolGen() Gen {
	return Gen{
		Name: "bool",
		Generate: func(r *rand.Rand, i int) meowrt.Value {
			if i >= 0 && i < 2 {
				return meowrt.NewBool(i == 1)
			}
			return meowrt.NewBool(r.IntN(2) == 1)
		},
		Shrink: func(v meowrt.Value) []meowrt.Value {
			if b, ok := v.(*meowrt.Bool); ok && b.Val {
				return []meowrt.Value{meowrt.NewBool(false)}
			}
			return nil
		},
	}
}

var multibyte = []rune("éüñあいう日本語猫ニャ🐱😺")

// StringGen generates strings of 0 to MaxLen characters, some with
// multi-byte characters. Edges: the empty string, a lone multi-byte one.
func StringGen() Gen {
	edges := []string{"", "猫", " ", "a"}
	return Gen{
		Name: "string",
		Generate: func(r *rand.Rand, i int) meowrt.Value {
			if s, ok := pick(edges, i); ok {
				return meowrt.NewString(s)
			}
			rs := make([]rune, r.IntN(MaxLen+1))
			for j := range rs {
				if r.IntN(4) == 0 {
					rs[j] = multibyte[r.IntN(len(multibyte))]
				} else {
					rs[j] = rune(0x20 + r.IntN(0x5f))
				}
			}
			return meowrt.NewString(string(rs))
		},
		Shrink: func(v meowrt.Value) []meowrt.Value {
			s, ok := v.(*meowrt.String)
			if !ok {
				return nil
			}
			var out []meowrt.Value
			for _, c := range shrinkSlice([]rune(s.Val), func(r rune) []rune {
				if r == 'a' {
					return nil
				}
				return []rune{'a'}
			}) {
				out = append(out, meowrt.NewString(string(c)))
			}
			return out
		},
	}
}

// ListGen generates lists of 0 to MaxLen elements made by elem. Edges: the
// empty list, a one-element list.
func ListGen(elem Gen) Gen {
	return Gen{
		Name: "list",
		Generate: func(r *rand.Rand, i int) meowrt.Value {
			n := r.IntN(MaxLen + 1)
			switch i {
			case 0:
				n = 0
			case 1:
				n = 1
			}
			items := make([]meowrt.Value, n)
			for j := range items {
				// The first lists after the two length edges walk through the
				// element's edge values, so that a list meets them too.
				idx := edgeSkip
				if i >= 2 && i < 2+edgeListWindow {
					idx = i - 2 + j
				}
				items[j] = elem.Generate(r, idx)
			}
			return meowrt.NewList(items...)
		},
		Shrink: func(v meowrt.Value) []meowrt.Value {
			l, ok := v.(*meowrt.List)
			if !ok {
				return nil
			}
			var out []meowrt.Value
			for _, c := range shrinkSlice(l.Items, elem.Shrink) {
				out = append(out, meowrt.NewList(c...))
			}
			return out
		},
	}
}

// shrinkSlice lists smaller slices than xs, the smallest first: empty, the
// halves, each element dropped, then each element replaced by a simpler one.
func shrinkSlice[T any](xs []T, shrinkElem func(T) []T) [][]T {
	if len(xs) == 0 {
		return nil
	}
	out := [][]T{{}}
	if len(xs) > 2 {
		out = append(out, append([]T(nil), xs[:len(xs)/2]...), append([]T(nil), xs[len(xs)/2:]...))
	}
	for i := range xs {
		c := make([]T, 0, len(xs)-1)
		c = append(c, xs[:i]...)
		c = append(c, xs[i+1:]...)
		out = append(out, c)
	}
	for i := range xs {
		for _, e := range shrinkElem(xs[i]) {
			c := append([]T(nil), xs...)
			c[i] = e
			out = append(out, c)
		}
	}
	return out
}
