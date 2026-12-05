package checker_test

import (
	"strings"
	"testing"
)

func TestAnIfWithAnElseIsTheTypeOfItsBranches(t *testing.T) {
	for name, src := range map[string]string{
		"a binding":              "x int := if true { 1 } else { 2 }\nprint(x + 1)\n",
		"else if chain":          "x := if true { 1 } else if false { 2 } else { 3 }\nprint(x + 1)\n",
		"an argument":            "print(if true { \"a\" } else { \"b\" } + \"c\")\n",
		"a lambda body":          "f := fn(c bool) { if c { 1 } else { 2 } }\nprint(f(true) + 1)\n",
		"a branch of statements": "x := if true {\n  y := 1\n  y + 1\n} else {\n  0\n}\nprint(x)\n",
		"a match arm":            "print(match 1 { 1 => if true { 1 } else { 2 }, _ => 3 })\n",
		"unit branches":          "if true { print(1) } else { print(2) }\n",
	} {
		t.Run(name, func(t *testing.T) {
			if got := wskErrs(t, src); got != "" {
				t.Errorf("errors %q, want none", got)
			}
		})
	}
}

func TestBranchesOfDifferentTypesAreRefused(t *testing.T) {
	got := wskErrs(t, "x := if true { 1 } else { \"a\" }\nprint(x)\n")
	if !strings.Contains(got, "Branches of the if have inconsistent types: int vs string") {
		t.Errorf("errors %q, want the branches' types named", got)
	}
}

func TestABranchThatMayFailMakesAResult(t *testing.T) {
	src := `fn parse(s string) Result[int, string] { return Ok(1) }
fn pick(c bool) Result[int, string] {
  if c { parse("1") } else { Ok(2) }
}
fn viaBinding(c bool) Result[int, string] {
  r := if c { parse("1") } else { Ok(2) }
  return r
}
`
	if got := wskErrs(t, src); got != "" {
		t.Errorf("errors %q, want none", got)
	}
	// The value is a result, so it is not an int until it is handled.
	got := wskErrs(t, "fn parse(s string) Result[int, string] { return Ok(1) }\nx int := if true { parse(\"1\") } else { Ok(2) }\nprint(x)\n")
	if !strings.Contains(got, "declared as int") {
		t.Errorf("errors %q, want the result refused as an int", got)
	}
}

func TestAnIfWithNoElseHasNoValue(t *testing.T) {
	for name, src := range map[string]string{
		"a binding":      "x := if true { 1 }\nprint(x)\n",
		"an argument":    "print(if true { \"a\" })\n",
		"a function end": "fn f(c bool) int {\n  if c { 1 }\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			got := wskErrs(t, src)
			if !strings.Contains(got, "if without else has no value; add an else branch") {
				t.Errorf("errors %q, want the missing else named", got)
			}
		})
	}
	// With nothing to give, it is a statement, and it is unit.
	if got := wskErrs(t, "if true { print(1) }\nx := if true { print(1) }\n"); got != "" {
		t.Errorf("errors %q, want none for an if whose branch has no value", got)
	}
}

func TestAnIfWithNoElseSaysSniffInMeow(t *testing.T) {
	got := checkErrors(t, "nyan x = sniff (yarn) { 1 }\nnya(x)\n")
	if !strings.Contains(got, "sniff without scratch has no value; add a scratch branch") {
		t.Errorf("errors %q, want meow's words", got)
	}
}

func TestBringIsRefusedInAnIfThatIsAValue(t *testing.T) {
	got := wskErrs(t, "fn f(c bool) int {\n  x := if c { return 1 } else { 2 }\n  x\n}\n")
	if !strings.Contains(got, "return is not allowed inside an if that is a value") {
		t.Errorf("errors %q, want return refused", got)
	}
}

func TestATryIsRefusedInABranchOfAnIfValue(t *testing.T) {
	src := "fn parse(s string) Result[int, string] { return Ok(1) }\nfn f(c bool) Result[int, string] {\n  x := if c { parse(\"1\")? } else { 2 }\n  Ok(x)\n}\n"
	if got := wskErrs(t, src); !strings.Contains(got, "? cannot be used here") {
		t.Errorf("errors %q, want ? refused in a branch", got)
	}
}

func TestTheLastExpressionOfALongerBodyIsItsResult(t *testing.T) {
	src := "effect fn f(x int) int {\n  print(x)\n  x\n}\neffect fn g(c bool) int {\n  print(1)\n  if c { 1 } else { 2 }\n}\nprint(f(1) + g(true))\n"
	if got := wskErrs(t, src); got != "" {
		t.Errorf("errors %q, want none", got)
	}
}

func TestABodyMayMixReturnAndAValue(t *testing.T) {
	src := "fn f(n int) int {\n  if n < 0 { return 0 }\n  if n > 10 { 10 } else { n }\n}\n"
	if got := wskErrs(t, src); got != "" {
		t.Errorf("errors %q, want none", got)
	}
}

func TestABodyThatEndsInAStatementWithAResultTypeIsRefused(t *testing.T) {
	got := wskErrs(t, "fn f(x int) int {\n  y := x\n}\n")
	if !strings.Contains(got, "does not return on all paths") {
		t.Errorf("errors %q, want the missing return named", got)
	}
}

func TestUnitIsAType(t *testing.T) {
	for name, src := range map[string]string{
		"declared":        "effect fn f(x int) unit {\n  print(x)\n}\nf(1)\n",
		"a function type": "effect fn f(g effect fn(int) unit, x int) {\n  g(x)\n}\n",
		"print is unit":   "x unit := print(1)\n",
	} {
		t.Run(name, func(t *testing.T) {
			if got := wskErrs(t, src); got != "" {
				t.Errorf("errors %q, want none", got)
			}
		})
	}
	if got := wskErrs(t, "fn f() unit { return 1 }\n"); !strings.Contains(got, "unit") {
		t.Errorf("errors %q, want a mismatch naming unit", got)
	}
	if got := wskErrs(t, "x int := print(1)\n"); !strings.Contains(got, "unit") {
		t.Errorf("errors %q, want a mismatch naming unit", got)
	}
}

func TestUnitIsAKeywordInMeow(t *testing.T) {
	if got := checkErrors(t, "pounce meow f(x int) unit {\n  nya(x)\n}\nf(1)\n"); got != "" {
		t.Errorf("errors %q, want none", got)
	}
}
