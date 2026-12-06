package checker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

// tailCallLines answers the lines of the returns recorded as self tail calls: a
// call that is the last expression of a path.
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
  sniff (n == 0) { acc } scratch sniff (n > 5) {
    walk(n - 2, acc)
  } scratch {
    walk(n - 1, acc)
  }
}`)
	for _, line := range []int{3, 5} {
		if !lines[line] {
			t.Errorf("line %d is a self tail call", line)
		}
	}
	if len(lines) != 2 {
		t.Errorf("expected 2 tail calls, got %v", lines)
	}
}

func TestOnlySelfTailCallsAreRecorded(t *testing.T) {
	lines := tailCallLines(t, `meow other(n int) int { n }
meow fact(n int) int {
  sniff (n <= 1) { 1 } scratch { n * fact(n - 1) }
}
meow calls_other(n int) int {
  other(n)
}
meow partial(a int, b int) int {
  nyan f = paw(x int) { partial(x, b) }
  f(a - 1)
}
meow shadowed(n int) int {
  nyan shadowed = paw(x int) { x }
  shadowed(n)
}
meow outer(n int) int {
  meow outer(m int) int { m }
  outer(n)
}`)
	if len(lines) != 0 {
		t.Errorf("none of these is a self tail call, got lines %v", lines)
	}
}

func TestTailCallsRecordTheReturnOfTheCall(t *testing.T) {
	info, errs := check(t, `meow loop(n int) int {
  sniff (n == 0) { 0 } scratch {
    loop(n - 1)
  }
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
