package codegen_test

import (
	"strings"
	"testing"
)

func TestTupleLiteralAndPatternGenerate(t *testing.T) {
	code := generateTyped(t, `meow swap(p (int, string)) (string, int) {
  bring peek(p) { (a, b) => (b, a) }
}
nyan (x, y) = swap((1, "a"))
`)
	for _, want := range []string{"meow.NewTuple(", "meow.MatchTuple(", "meow.TupleElem(", "meow.TupleOf("} {
		if !strings.Contains(code, want) {
			t.Errorf("expected %q in:\n%s", want, code)
		}
	}
}

// A self tail call in an arm that takes a tuple apart is a jump, not a frame.
func TestTailCallInATupleArmIsALoop(t *testing.T) {
	code := generateTyped(t, `meow count(p (int, int)) int {
  peek(p) {
    (0, acc) => acc,
    (n, acc) => count((n - 1, acc + 1))
  }
}`)
	for _, want := range []string{"__meow_tail:", "continue __meow_tail", "meow.MatchTuple("} {
		if !strings.Contains(code, want) {
			t.Errorf("expected %q in:\n%s", want, code)
		}
	}
}

func TestSiftCallsTheRuntime(t *testing.T) {
	code := generateTyped(t, "nyan (oks, errs) = sift([landed(1), tumbled(\"x\")])\n")
	if !strings.Contains(code, "meow.Sift(") {
		t.Errorf("expected meow.Sift in:\n%s", code)
	}
}
