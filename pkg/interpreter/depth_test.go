package interpreter

import "testing"

// A recursion deeper than the limit is a Furball the program can catch, not
// Go's fatal stack overflow, which takes the whole process (2-D10).
func TestRunawayRecursionIsACatchableFailure(t *testing.T) {
	got := runMeow(t, `meow down(n int) int {
  sniff (n == 0) {
    bring 0
  }
  bring 1 + down(n - 1)
}
nya(down(1000))
nya(down(5000000) ~> "too deep")
`)
	if got != "1000\ntoo deep\n" {
		t.Errorf("got %q", got)
	}
}
