package interpreter

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
)

// playgroundDepthLimit is the limit the playground sets (cmd/playground).
const playgroundDepthLimit = 10_000

// runWithDepthLimit runs source with the given limit on how deep calls may go,
// and room for the million steps of a long tail call.
func runWithDepthLimit(t *testing.T, source string, limit int) (string, error) {
	t.Helper()
	prog := parseForTest(t, source)
	ti, checkErrs := checker.New().Check(prog)
	if len(checkErrs) > 0 {
		t.Fatalf("checker errors: %v", checkErrs)
	}
	var buf bytes.Buffer
	interp := New(&buf)
	interp.SetTypeInfo(ti)
	interp.SetDepthLimit(limit)
	interp.SetStepLimit(100_000_000)
	err := interp.RunSafe(prog)
	return buf.String(), err
}

// The program of #321: a recursion whose call sits under `levels` negations,
// one inside another (the parser allows a thousand levels), so that each call
// stacks that many evalExpr frames besides its own. The calls alone are under
// the limit; the frames together are not.
func nestedRecursion(levels, calls int) string {
	return "meow down(n int) int {\n" +
		"  sniff (n == 0) { 0 } scratch { " +
		"1 + " + strings.Repeat("- ", levels) + "down(n - 1)" +
		" }\n}\n" +
		"nya(down(" + strconv.Itoa(calls) + "))\n"
}

// A call inside deeply nested expressions is a defect, as a runaway recursion
// is, and not the Go stack overflow that takes the process (and, in the
// playground, the tab) down with it. Run alone, this was a fatal error.
func TestDeeplyNestedExpressionsInARecursionAreADefect(t *testing.T) {
	out, err := runWithDepthLimit(t, nestedRecursion(900, 9000), playgroundDepthLimit)
	if out != "" {
		t.Errorf("printed %q", out)
	}
	if err == nil || !strings.Contains(err.Error(), "recursion depth exceeded (10000 calls deep)") {
		t.Errorf("err = %v, want the recursion defect", err)
	}
}

// The default limit is the playground's, so the guarantee holds wherever the
// interpreter is used: with no SetDepthLimit, the program of #321 is a defect.
func TestDefaultLimitStopsDeeplyNestedRecursion(t *testing.T) {
	out, err := runMeowErr(t, nestedRecursion(900, 5_000_000))
	if out != "" {
		t.Errorf("printed %q", out)
	}
	if err == nil || !strings.Contains(err.Error(), "recursion depth exceeded (10000 calls deep)") {
		t.Errorf("err = %v, want the recursion defect at 10000 calls", err)
	}
}

// A recursion deeper than the limit is a defect the program cannot catch, not
// Go's fatal stack overflow, which takes the whole process (2-D10). Every form
// a body's value can take is tried, since each nests a different amount of Go
// stack per Meow call.
func TestRunawayRecursionIsADefect(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"if else value", `meow down(n int) int {
  sniff (n == 0) { 0 } scratch { 1 + down(n - 1) }
}
`},
		{"peek arm", `meow down(n int) int {
  peek(n) {
    0 => 0
    _ => 1 + down(n - 1)
  }
}
`},
		{"block lambda", `nyan down = paw(n) {
  nyan m = n
  sniff (m == 0) { 0 } scratch { 1 + down(m - 1) }
}
`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := runMeowErr(t, tt.src+"nya(down(1000))\nnya(down(5000000))\n")
			if out != "1000\n" {
				t.Errorf("printed %q", out)
			}
			if err == nil || !strings.Contains(err.Error(), "recursion depth exceeded") {
				t.Errorf("err = %v, want the defect", err)
			}
		})
	}
}

// An ordinary deep recursion, with the call in the middle of an expression of
// a few levels, goes as deep as the limit of the calls: counting the
// expressions does not take any of it away.
func TestOrdinaryDeepRecursionIsNotCutShort(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"if else value", `meow down(n int) int {
  sniff (n == 0) { 0 } scratch { 1 + down(n - 1) }
}
`},
		{"peek arm", `meow down(n int) int {
  peek(n) {
    0 => 0
    _ => 1 + down(n - 1)
  }
}
`},
		{"three levels around the call", `meow down(n int) int {
  sniff (n == 0) { 0 } scratch { 1 + (down(n - 1) * 1) }
}
`},
		{"block lambda", `nyan down = paw(n) {
  nyan m = n
  sniff (m == 0) { 0 } scratch { 1 + down(m - 1) }
}
`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := runWithDepthLimit(t, tt.src+"nya(down(9000))\n", playgroundDepthLimit)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if out != "9000\n" {
				t.Errorf("printed %q, want 9000", out)
			}
		})
	}
}

// A function's call of itself as the last thing it does takes no depth, so it
// goes on as long as it must, however low the limit.
func TestSelfTailCallsAreNotCounted(t *testing.T) {
	src := `meow count(n int, acc int) int {
  sniff (n == 0) { acc } scratch { count(n - 1, acc + 1) }
}
nya(count(1000000, 0))
`
	out, err := runWithDepthLimit(t, src, playgroundDepthLimit)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if out != "1000000\n" {
		t.Errorf("printed %q", out)
	}
}

// A defect leaves the expressions it passed through uncounted, and a later run
// of the same interpreter must not start with their weight.
func TestDepthStartsAtZeroEachRun(t *testing.T) {
	prog := parseForTest(t, nestedRecursion(900, 9000))
	ti, errs := checker.New().Check(prog)
	if len(errs) > 0 {
		t.Fatalf("checker errors: %v", errs)
	}
	var buf bytes.Buffer
	interp := New(&buf)
	interp.SetTypeInfo(ti)
	interp.SetDepthLimit(playgroundDepthLimit)
	if err := interp.RunSafe(prog); err == nil {
		t.Fatal("the first run did not fail")
	}
	again := parseForTest(t, "meow f(n int) int { n + 1 }\nnya(f(1))\n")
	ti2, _ := checker.New().Check(again)
	interp.SetTypeInfo(ti2)
	if err := interp.RunSafe(again); err != nil {
		t.Fatalf("the second run: %v", err)
	}
	if buf.String() != "2\n" {
		t.Errorf("printed %q", buf.String())
	}
}
