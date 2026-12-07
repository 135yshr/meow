package linter

import "testing"

// meow has no :=, and its rules are as they were.
func TestMeowHasNoShadowsOuterRule(t *testing.T) {
	diags := only(lint(t, `meow f(n int) int {
  nyan total = 0
  sniff (n > 0) {
    nyan total = n
    nya(total)
  }
  total
}
nya(f(1))`), "shadows-outer")
	if len(diags) != 0 {
		t.Errorf("expected nothing, got %v", diags)
	}
}
