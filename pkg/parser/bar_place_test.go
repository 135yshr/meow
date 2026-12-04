package parser_test

import (
	"strings"
	"testing"
)

// A | after the type of a binding, parameter or field says where it does
// belong, instead of "expected = but got |" (#239).
func TestABarWhereNoResultTypeIsSaysWhereItBelongs(t *testing.T) {
	for name, src := range map[string]string{
		"binding":   "nyan x int | furball = 1\n",
		"parameter": "meow f(x int | furball) int {\n  bring 1\n}\n",
		"field":     "kitty Box {\n  n: int | furball\n}\n",
	} {
		got := parseErrorText(src)
		if !strings.Contains(got, "result type of a function") {
			t.Errorf("%s: got %q, want a message that | furball belongs to a function's result type", name, got)
		}
	}
}
