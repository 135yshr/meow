package verify_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/verify"
)

// What follows a branch is read in the scope the `if` is written in: a binding
// made inside the branch must not reach it.
func TestAContinuationDoesNotSeeABranchLocal(t *testing.T) {
	v, err := translate(t, `pure fn f(x int) int
  requires x == 0
  ensures result == 0
{
  if x == 0 {
    let x = 1
    if x > 5 { return 7 }
  }
  return x
}
`, "f")
	if err != nil {
		t.Fatal(err)
	}
	s := script(v)
	// The final `return x` is the parameter x, so it must not be the inner x_1.
	if !strings.Contains(s, "(define-fun result () (_ BitVec 64) (ite") || strings.Contains(s, "(ite (bvsgt x_1 (_ bv5 64)) (_ bv7 64) x_1)") {
		t.Errorf("the continuation captured the branch's binding:\n%s", s)
	}
}

// Many `if`s in a row each carry what follows them to two paths; it has to be
// translated once, not once per path.
func TestARunOfIfsIsTranslatedOnce(t *testing.T) {
	var b strings.Builder
	b.WriteString("pure fn f(x int) int\n  ensures result == x\n{\n")
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&b, "  if x == %d { return x }\n  if x < 0 { let y = x }\n", i)
	}
	b.WriteString("  return x\n}\n")
	v, err := translate(t, b.String(), "f")
	if err != nil {
		t.Fatal(err)
	}
	if n := len(script(v)); n > 200000 {
		t.Errorf("the script grew to %d bytes", n)
	}
}

// A parameter called x_1 and a local called x must not become the same symbol.
func TestSymbolsAreUniqueAcrossParametersAndLocals(t *testing.T) {
	v, err := translate(t, "pure fn f(x_1 int) int\n  ensures result == x_1\n{\n  let x = x_1\n  return x\n}\n", "f")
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
	_, err := translate(t, `pure fn a(n int) int
  ensures b(result) > 0
{
  return n
}
pure fn b(n int) int
  ensures a(result) > 0
{
  return n
}
pure fn f(n int) int
  ensures result == a(n)
{
  return a(n)
}
`, "f")
	var u *verify.Unsupported
	if !errors.As(err, &u) || !strings.Contains(u.Reason, "depends on itself") {
		t.Errorf("want a refusal, got %v", err)
	}
}

// A guard is tested on the path that reaches its own arm.
func TestAGuardIsReadOnItsOwnPath(t *testing.T) {
	v, err := translate(t, `pure fn f(x int) int
  ensures result == 0
{
  return match x {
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

// A bound the matched type cannot hold is refused, not wrapped into range.
func TestAPatternBoundThatDoesNotFitIsRefused(t *testing.T) {
	_, err := translate(t, "pure fn f(x int8) int\n  ensures result == 0\n{\n  return match x {\n    128..128 => 1,\n    _ => 0\n  }\n}\n", "f")
	var u *verify.Unsupported
	if !errors.As(err, &u) || !strings.Contains(u.Reason, "does not fit") {
		t.Errorf("want a refusal, got %v", err)
	}
}

// The functions a proof calls are named, whether or not they promise anything.
func TestEveryCalleeIsRecorded(t *testing.T) {
	v, err := translate(t, `pure fn helper(x int) int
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
`, "f")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Calls) != 1 || v.Calls[0] != "helper" {
		t.Errorf("calls: %v", v.Calls)
	}
}
