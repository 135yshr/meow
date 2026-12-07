package parser_test

import (
	"strings"
	"testing"
)

// A pointer is not a type a program writes: a Go pointer to a number comes
// across as a value and its target is read with .deref().
func TestPointerTypeCannotBeWritten(t *testing.T) {
	for _, src := range []string{
		"meow f(p *int) int {\n  1\n}\n",
		"meow f(p int) *int {\n  p\n}\n",
		"nyan n *int = 1\n",
		"nyan xs litter[*string] = []\n",
		"kitty K { p: *int }\n",
	} {
		got := parseErrorText(src)
		if !strings.Contains(got, "a pointer type cannot be written") || !strings.Contains(got, ".deref()") {
			t.Errorf("%q: got %q", src, got)
		}
	}
}
