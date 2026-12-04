package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// `whisker fmt` moves a program written with let, or with a bare binding, over
// to `:=` (#242).
func TestFormatWhiskerRewritesTheRetiredBindings(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"let":              {"let x = 1\n", "x := 1\n"},
		"let with a type":  {"let x int = 1\n", "x int := 1\n"},
		"let fn type":      {"let f fn(int) int = fn(x) { x * 2 }\n", "f fn(int) int := fn(x) { x * 2 }\n"},
		"bare binding":     {"x = 1\n", "x := 1\n"},
		"bare typed":       {"x uint8 = 255\n", "x uint8 := 255\n"},
		"nested let":       {"fn f() int {\n  let y = 2\n  return y\n}\n", "fn f() int {\n  y := 2\n  return y\n}\n"},
		"already new":      {"x := 1\nsize uint8 := 255\n", "x := 1\nsize uint8 := 255\n"},
		"tight":            {"x:=1\n", "x := 1\n"},
		"let after a note": {"// n\nlet x = 1 // c\n", "// n\nx := 1 // c\n"},
		"basket value":     {"let d = {\"a\": 1}\n", "d := {\"a\": 1}\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got := FormatSourceIn(dialect.Whisker, tc.in, "t.wsk")
			if got != tc.want {
				t.Errorf("formatted\n%q\nwant\n%q", got, tc.want)
			}
			if again := FormatSourceIn(dialect.Whisker, got, "t.wsk"); again != got {
				t.Errorf("not idempotent: %q then %q", got, again)
			}
		})
	}
}

// An assignment to a name that is bound is not a binding: rewriting it would
// hide the name rather than refuse the program.
func TestFormatWhiskerLeavesAReassignmentAlone(t *testing.T) {
	in := "xs := [1, 2]\ntotal := 0\nfor i in xs {\n  total = total + i\n}\nfn f(n int) int {\n  n = 3\n  return n\n}\n"
	if got := FormatSourceIn(dialect.Whisker, in, "t.wsk"); got != in {
		t.Errorf("formatted\n%s\nwant it unchanged", got)
	}
}

// A name bound in a block is not bound after it, so the same name is a
// binding again out there.
func TestFormatWhiskerScopesEndAtTheirBrace(t *testing.T) {
	in := "if true {\n  a := 1\n}\na = 2\n"
	want := "if true {\n  a := 1\n}\na := 2\n"
	if got := FormatSourceIn(dialect.Whisker, in, "t.wsk"); got != want {
		t.Errorf("formatted\n%s\nwant\n%s", got, want)
	}
}

// meow binds with nyan, and has no :=.
func TestFormatMeowKeepsNyan(t *testing.T) {
	in := "nyan x = 1\ny = 2\n"
	if got := FormatSource(in, "t.nyan"); got != in {
		t.Errorf("formatted\n%s\nwant it unchanged", got)
	}
}
