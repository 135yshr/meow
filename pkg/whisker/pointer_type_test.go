package whisker_test

import (
	"strings"
	"testing"
)

// A pointer is not a type a program writes: a Go pointer to a number comes
// across as a value and its target is read with .deref().
func TestPointerTypeCannotBeWritten(t *testing.T) {
	for _, src := range []string{
		"fn f(p *Int) Int { 1 }\n",
		"fn f(p Int) *Int { p }\n",
		"n *Int := 1\n",
		"xs List[*String] := []\n",
		"type K struct { p *Int }\n",
	} {
		got := parseErrs(src)
		if !strings.Contains(got, "a pointer type cannot be written") || !strings.Contains(got, ".deref()") {
			t.Errorf("%q: got %q", src, got)
		}
	}
}
