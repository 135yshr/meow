package verify_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/verify"
)

// (In meow, which keeps snake_case names.) A parameter called x_1 and a local called x must not become the same symbol.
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
	_, err := translate(t, `fn a(n Int) Int
  ensures b(result) > 0
{
  n
}
fn b(n Int) Int
  ensures a(result) > 0
{
  n
}
fn f(n Int) Int
  ensures result == a(n)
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
	v, err := translate(t, `fn f(x Int) Int
  ensures result == 0
{
  match x {
    0 => 0,
    1 if 10 / (x - 1) > 0 => 0,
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
	v, err := translate(t, `fn helper(x Int) Int
  requires x >= 0
{
  10 / x
}
fn f(x Int) Int
  requires x >= 0
  ensures result == 0
{
  y := helper(x)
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
