package checker_test

import (
	"strings"
	"testing"
)

// A contract cannot call a function through a variable: what the variable
// holds was written outside any pure body, and nothing has checked it.
func TestAContractCannotCallThroughAVariable(t *testing.T) {
	got := contractErrs(t, `meow noisy() bool {
  nya("side effect")
  bring yarn
}
nyan predicate = noisy
meow f() int
  beg predicate()
{
  bring 1
}
`)
	if !strings.Contains(got, "must not call predicate") {
		t.Errorf("errors:\n%s", got)
	}
	// A variable that takes a builtin's name is still a variable.
	got = contractErrs(t, `meow noisy() bool {
  nya("side effect")
  bring yarn
}
nyan len = noisy
meow f() int
  beg len()
{
  bring 1
}
`)
	if !strings.Contains(got, "must not call len") {
		t.Errorf("errors:\n%s", got)
	}
	// The builtin itself is still fine.
	if got := contractErrs(t, "meow f(s string) int\n  beg len(s) > 0\n{\n  bring 1\n}\n"); got != "" {
		t.Errorf("errors:\n%s", got)
	}
	// A pure function called by name is still fine.
	if got := contractErrs(t, "trill meow ok() bool {\n  bring yarn\n}\nmeow f() int\n  beg ok()\n{\n  bring 1\n}\n"); got != "" {
		t.Errorf("errors:\n%s", got)
	}
}
