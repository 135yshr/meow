package compiler

import (
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

const uintConstGo = `package p

const Small = 1 << 62
const MaxInt = 1<<63 - 1
const Big = 1 << 63
const Max = 1<<64 - 1
const TooBig = 1 << 64
const MinInt = -1 << 63
const Typed uint64 = 1 << 63
const TypedInt int64 = 1 << 62
const Rune = 'x'
const F = 1 << 70 * 1.5
`

// An untyped Go integer constant past the largest Int, up to the largest
// UInt, is a UInt; every other constant keeps the type Go gives it.
func TestGoConstantsThatFitUInt64ButNotInt64AreUInt(t *testing.T) {
	m := memSource{"example.com/p": memPackage(t, "example.com/p", uintConstGo)}
	gp := newGoPackages(m, m.load)
	for written, want := range map[string]string{
		"small":     "int",
		"max_int":   "int",
		"big":       "uint",
		"max":       "uint",
		"too_big":   "int", // fits neither: the build says so, in meow's words
		"min_int":   "int",
		"typed":     "uint",
		"typed_int": "int",
		"rune":      "int",
		"f":         "float",
	} {
		got, err := gp.Member("example.com/p", written)
		if err != nil {
			t.Fatal(err)
		}
		if got.Kind != types.GoConstMember || got.Type == nil || got.Type.String() != want {
			t.Errorf("%s has type %v, want %s", written, got.Type, want)
		}
	}
}
