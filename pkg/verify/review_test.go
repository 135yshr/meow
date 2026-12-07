package verify_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/verify"
)

// A parameter called x_1 and a local called x must not become the same symbol.
func TestSymbolsAreUniqueAcrossParametersAndLocals(t *testing.T) {
	v, err := translate(t, "meow f(x_1 int) int\n  vow prey == x_1\n{\n  nyan x = x_1\n  x\n}\n", "f")
	if err != nil {
		t.Fatal(err)
	}
	s := script(v)
	if strings.Count(s, "(declare-const x_1 ") != 1 || strings.Contains(s, "(define-fun x_1 ") {
		t.Errorf("x_1 is declared twice:\n%s", s)
	}
}

// Contracts that call each other cannot be read to the end.
func TestContractsThatCallEachOtherAreRefused(t *testing.T) {
	_, err := translate(t, `meow a(n int) int
  vow b(prey) > 0
{
  n
}
meow b(n int) int
  vow a(prey) > 0
{
  n
}
meow f(n int) int
  vow prey == a(n)
{
  a(n)
}
`, "f")
	var u *verify.Unsupported
	if !errors.As(err, &u) || !strings.Contains(u.Reason, "depends on itself") {
		t.Errorf("want a refusal, got %v", err)
	}
}

// A guard is tested on the path that reaches its own arm.
func TestAGuardIsReadOnItsOwnPath(t *testing.T) {
	v, err := translate(t, `meow f(x int) int
  vow prey == 0
{
  peek(x) {
    0 => 0,
    1 sniff (10 / (x - 1) > 0) => 0,
    _ => 0
  }
}
`, "f")
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range v.Obligations {
		if o.Kind != "divisor" {
			continue
		}
		// Reaching the guard means x matched 1, and no earlier arm. The goal is
		// the last assertion: the shared definitions before it mention every
		// arm, so only the goal says which path the division is on.
		lines := strings.Split(strings.TrimSpace(o.Script), "\n")
		goal := lines[len(lines)-2]
		if !strings.Contains(goal, "(= x (_ bv1 64))") || !strings.Contains(goal, "(not (= x (_ bv0 64)))") {
			t.Errorf("the guard's path should include its own pattern:\n%s", o.Script)
		}
		return
	}
	t.Error("no divisor obligation")
}

// The functions a proof calls are named, whether or not they promise anything.
func TestEveryCalleeIsRecorded(t *testing.T) {
	v, err := translate(t, `meow helper(x int) int
  beg x >= 0
{
  10 / x
}
meow f(x int) int
  beg x >= 0
  vow prey == 0
{
  nyan y = helper(x)
  0
}
`, "f")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Calls) != 1 || v.Calls[0] != "helper" {
		t.Errorf("calls: %v", v.Calls)
	}
}
