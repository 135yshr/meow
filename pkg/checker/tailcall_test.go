package checker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

// tailCallLines answers the lines of the bring statements recorded as self
// tail calls.
func tailCallLines(t *testing.T, src string) map[int]bool {
	t.Helper()
	info, errs := check(t, src)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	lines := map[int]bool{}
	for s := range info.TailCalls {
		lines[s.Pos().Line] = true
	}
	return lines
}

func TestSelfTailCallsAreRecorded(t *testing.T) {
	lines := tailCallLines(t, `meow walk(n int, acc int) int {
  sniff (n == 0) { bring acc }
  purr i (2) {
    bring walk(n - 1, acc + i)
  }
  sniff (n > 5) {
    bring walk(n - 2, acc)
  } scratch {
    bring walk(n - 1, acc)
  }
}`)
	for _, line := range []int{4, 7, 9} {
		if !lines[line] {
			t.Errorf("line %d is a self tail call", line)
		}
	}
	if len(lines) != 3 {
		t.Errorf("expected 3 tail calls, got %v", lines)
	}
}

func TestOnlySelfTailCallsAreRecorded(t *testing.T) {
	lines := tailCallLines(t, `meow other(n int) int { bring n }
meow fact(n int) int {
  sniff (n <= 1) { bring 1 }
  bring n * fact(n - 1)
}
meow calls_other(n int) int {
  bring other(n)
}
meow partial(a int, b int) int {
  sniff (a == 0) { bring b }
  nyan f = paw(x int) { bring partial(x, b) }
  bring f(a - 1)
}
meow shadowed(n int) int {
  nyan shadowed = paw(x int) { x }
  bring shadowed(n)
}
meow outer(n int) int {
  meow outer(m int) int { bring m }
  bring outer(n)
}`)
	if len(lines) != 0 {
		t.Errorf("none of these is a self tail call, got lines %v", lines)
	}
}

func TestTailCallsRecordTheReturnStatement(t *testing.T) {
	info, errs := check(t, `meow loop(n int) int {
  sniff (n == 0) { bring 0 }
  bring loop(n - 1)
}`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	for s := range info.TailCalls {
		call, ok := s.Value.(*ast.CallExpr)
		if !ok || call.Fn.(*ast.Ident).Name != "loop" {
			t.Errorf("recorded %v, which does not call loop", s.Value)
		}
	}
	if len(info.TailCalls) != 1 {
		t.Errorf("expected one tail call, got %d", len(info.TailCalls))
	}
}
