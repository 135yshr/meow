package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/whisker"
)

// A | after the type of a binding, parameter or field says where it does
// belong, instead of "expected := but got |" (#239).
func TestABarWhereNoResultTypeIsSaysWhereItBelongs(t *testing.T) {
	for name, src := range map[string]string{
		"binding":   "x int | error := 1\n",
		"parameter": "fn f(x int | error) int {\n  return 1\n}\n",
		"field":     "type Box struct { n int | error }\n",
	} {
		_, errs := whisker.Parse(src, "prog.wsk")
		if len(errs) == 0 || !strings.Contains(errs[0].Error(), "result type of a function") {
			t.Errorf("%s: got %v, want a message that | error belongs to a function's result type", name, errs)
		}
	}
}
