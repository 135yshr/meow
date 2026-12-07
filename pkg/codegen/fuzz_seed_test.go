package codegen_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/codegen"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

// The checker refuses a fuzz seed that is not a literal of its parameter's
// type. Generated without the checker, one is an internal error and not, as it
// once was, an entry of 0.
func TestAFuzzSeedTheCheckerWouldRefuseIsNeverTurnedIntoZero(t *testing.T) {
	for name, src := range map[string]string{
		"not a literal": "meow fuzz_a(x int) {\n  seed(1 + 2)\n}\n",
		"wrong type":    "meow fuzz_a(x uint) {\n  seed(7)\n}\n",
		"wrong count":   "meow fuzz_a(x int) {\n  seed(1, 2)\n}\n",
		"litter":        "meow fuzz_a(x litter) {\n  seed([1])\n}\n",
	} {
		l := lexer.New(src, "test.nyan")
		prog, errs := parser.New(l.Tokens()).Parse()
		if len(errs) > 0 {
			t.Fatalf("%s: parse errors: %v", name, errs)
		}
		_, _, _, err := codegen.New().GenerateFuzz(prog)
		if err == nil || !strings.Contains(err.Error(), "internal error") {
			t.Errorf("%s: got %v, want an internal error", name, err)
		}
	}
}
