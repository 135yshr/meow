package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/whisker"
)

// Loops were removed. The words stay reserved so that a program written the
// old way is told what to write now, once, rather than failing on a name it
// never meant.
func TestARetiredLoopWordSaysWhatReplacedIt(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{"for x in [1, 2] {\n  print(x)\n}\n", "for loops were removed; iterate with map, filter, fold, each or recursion"},
		{"for i < 3 { print(i) }\nprint(1)\n", "for loops were removed; iterate with map, filter, fold, each or recursion"},
		{"for {\n  print(1)\n}\n", "for loops were removed"},
		{"fn f() {\n  break\n}\n", "break was removed along with loops; iterate with map, filter, fold, each or recursion"},
		{"fn f() {\n  continue\n}\n", "continue was removed along with loops"},
	} {
		_, errs := whisker.Parse(tt.src, "p.wsk")
		if len(errs) != 1 {
			t.Errorf("%q: got %d errors %v, want exactly one", tt.src, len(errs), errs)
			continue
		}
		if !strings.Contains(errs[0].Message, tt.want) {
			t.Errorf("%q: says %q, want it to say %q", tt.src, errs[0].Message, tt.want)
		}
	}
}
