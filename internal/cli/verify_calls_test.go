package cli

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A callee that promises nothing can still fail, and a caller that depends on
// it is not proved while it is not.
func TestACallerOfAnUnprovedCalleeWithNoEnsuresIsNotProved(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Whisker, `pure fn helper(x int) int
  requires x >= 0
{
  return 10 / x
}
pure fn f(x int) int
  requires x >= 0
  ensures result == 0
{
  let y = helper(x)
  return 0
}
`)
	if strings.Contains(out, "proved: f") || code == 0 {
		t.Errorf("code %d:\n%s", code, out)
	}
}

// A counterexample found against what a callee promises, not what it does, is
// not reported as a real one.
func TestACounterexampleThroughACalleesContractIsInconclusive(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Whisker, `pure fn helper(x int) int
  requires x >= 0
  ensures result >= 0
{
  return x
}
pure fn f(x int) int
  requires x >= 0
  ensures result == x
{
  return helper(x)
}
`)
	if strings.Contains(out, "counterexample: f") || !strings.Contains(out, "unknown: f") || !strings.Contains(out, "may not be a real counterexample") || code == 0 {
		t.Errorf("code %d:\n%s", code, out)
	}
}
