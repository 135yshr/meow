package cli

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// Under -strict every pure function is verified, not only the ones with a
// contract: a contract-less function that divides by what may be zero fails.
func TestVerifyStrictProvesTheDivisionsOfAFunctionWithNoContract(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Meow, "meow f(x int) int {\n  10 / x\n}\n", "-strict")
	if code != 1 || !strings.Contains(out, "counterexample: f (x = 0)") || !strings.Contains(out, "the divisor in 10 / x is not zero") {
		t.Errorf("-strict verifies a contract-less function; code %d:\n%s", code, out)
	}
	out, code = verifyFile(t, dialect.Whisker, "fn f(x Int) Int {\n  10 / x\n}\n", "-strict")
	if code != 1 || !strings.Contains(out, "counterexample: f (x = 0)") {
		t.Errorf("whisker: -strict verifies a contract-less function; code %d:\n%s", code, out)
	}
}

// Without -strict a contract-less function is not selected at all: nothing
// changes.
func TestVerifyWithoutStrictLeavesAFunctionWithNoContractAlone(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Meow, "meow f(x int) int {\n  10 / x\n}\n")
	if code != 0 || strings.Contains(out, "f (") || strings.Contains(out, "proved: f") ||
		!strings.Contains(out, "No functions to verify: a function needs to be pure and to have a contract") {
		t.Errorf("without -strict; code %d:\n%s", code, out)
	}
}

// A contract-less function that proves its divisions is reported as proved,
// trivially so when it has nothing to prove.
func TestVerifyStrictProvesAContractlessFunctionWithNothingToProve(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Meow, "meow g(x int) int {\n  x\n}\n", "-strict")
	if code != 0 || !strings.Contains(out, "proved: g") {
		t.Errorf("code %d:\n%s", code, out)
	}
}

// A contract-less function that calls a function with a requires that the
// argument may break fails: its own call is not proved to meet it.
func TestVerifyStrictChecksTheRequiresOfACalleeWithNoContract(t *testing.T) {
	needZ3(t)
	src := "fn pos(x Int) Int\n  requires x > 0\n{\n  x\n}\nfn g(x Int) Int {\n  pos(x)\n}\n"
	out, code := verifyFile(t, dialect.Whisker, src, "-strict")
	if code != 1 || !strings.Contains(out, "proved: pos") || !strings.Contains(out, "unknown: g") {
		t.Errorf("-strict; code %d:\n%s", code, out)
	}
	out, code = verifyFile(t, dialect.Whisker, src)
	if code != 0 || !strings.Contains(out, "proved: pos") || strings.Contains(out, "g (") {
		t.Errorf("without -strict g is not selected; code %d:\n%s", code, out)
	}
}

// A contract-less function that cannot be translated is reported as skipped,
// but that alone does not fail under -strict, and there is no refusal note.
func TestVerifyStrictReportsASkippedFunctionWithNoContractWithoutFailing(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Meow, "meow f(n int) int {\n  nyan t = voice(n)\n  n\n}\n", "-strict")
	if code != 0 || !strings.Contains(out, "skipped: f (") || strings.Contains(out, "-strict refuses") {
		t.Errorf("code %d:\n%s", code, out)
	}
	out, code = verifyFile(t, dialect.Whisker, "fn s(x Int) Int {\n  t := toString(x)\n  x\n}\n", "-strict")
	if code != 0 || !strings.Contains(out, "skipped: s (") || strings.Contains(out, "-strict refuses") {
		t.Errorf("whisker: code %d:\n%s", code, out)
	}
}

// Effect functions are never verified, under -strict or not.
func TestVerifyStrictDoesNotVerifyEffectFunctions(t *testing.T) {
	needZ3(t)
	src := "effect fn f(x Int) Int {\n  10 / x\n}\n"
	out, code := verifyFile(t, dialect.Whisker, src, "-strict")
	if code != 0 || strings.Contains(out, "f (") || strings.Contains(out, "proved: f") ||
		!strings.Contains(out, "No functions to verify: a function needs to be pure, nya~") {
		t.Errorf("-strict; code %d:\n%s", code, out)
	}
}
