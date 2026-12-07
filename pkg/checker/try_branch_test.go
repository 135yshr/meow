package checker_test

import (
	"strings"
	"testing"
)

const meowIssue = `meow half(n int) landing[int, string] {
  sniff (n % 2 == 0) { landed(n / 2) } scratch { tumbled("odd") }
}
meow f(n int) landing[int, string] {
  nyan k = sniff (n > 0) { half(n)? } scratch { 0 }
  landed(k + 1)
}
`

func TestTheExampleOfTheIssueChecks(t *testing.T) {
	info, errs := check(t, meowIssue)
	if len(errs) > 0 {
		t.Fatalf("meow: unexpected errors: %v", errs)
	}
	if got := info.VarTypes["k"]; got == nil || got.String() != "int" {
		t.Errorf("meow: k has type %v, want int", got)
	}
}

func TestArmsThatDisagreeAreSaidInTheTypesTheyGive(t *testing.T) {
	src := meowIssue + `meow g(n int) landing[int, string] {
  nyan k = peek(n) {
    0 => half(n)?,
    _ => "x"
  }
  landed(0)
}
`
	got := checkErrors(t, src)
	if !strings.Contains(got, "Match arms have inconsistent types: int vs string") {
		t.Errorf("errors = %q, want the arms named by int and string", got)
	}
}

// A call of the function itself that the last path of the function ends in is still
// a tail call; one in a branch, which a `?` binds, is not.
func TestTheRestAfterATryInABranchKeepsItsTailCall(t *testing.T) {
	src := meowIssue + `meow loop(n int, acc int) landing[int, string] {
  nyan k = sniff (n > 1) { loop(n - 1, acc)? } scratch { half(n)? }
  sniff (n == 0) { landed(acc) } scratch {
    loop(n - 2, acc + k)
  }
}
`
	lines := tailCallLines(t, src)
	if len(lines) != 1 || !lines[11] {
		t.Errorf("tail calls on lines %v, want only line 11", lines)
	}
}
