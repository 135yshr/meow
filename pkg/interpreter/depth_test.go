package interpreter

import (
	"strings"
	"testing"
)

// A recursion deeper than the limit is a defect the program cannot catch, not
// Go's fatal stack overflow, which takes the whole process (2-D10).
func TestRunawayRecursionIsADefect(t *testing.T) {
	src := `meow down(n int) int {
  sniff (n == 0) {
    bring 0
  }
  bring 1 + down(n - 1)
}
nya(down(1000))
nya(down(5000000) ~> "too deep")
`
	out, err := runMeowErr(t, src)
	if out != "1000\n" {
		t.Errorf("printed %q", out)
	}
	if err == nil || !strings.Contains(err.Error(), "recursion depth exceeded") {
		t.Errorf("err = %v, want the defect", err)
	}
}
