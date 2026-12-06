package interpreter

import (
	"strings"
	"testing"
)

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
