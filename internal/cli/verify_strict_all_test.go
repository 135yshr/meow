package cli

import (
	"strings"
	"testing"
)

// Under -strict every pure function is verified, not only the ones with a
// contract: a contract-less function that divides by what may be zero fails.
func TestVerifyStrictProvesTheDivisionsOfAFunctionWithNoContract(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, "meow f(x int) int {\n  10 / x\n}\n", "-strict")
	if code != 1 || !strings.Contains(out, "counterexample: f (x = 0)") || !strings.Contains(out, "the divisor in 10 / x is not zero") {
		t.Errorf("-strict verifies a contract-less function; code %d:\n%s", code, out)
	}
}

// Without -strict a contract-less function is not selected at all: nothing
// changes.
func TestVerifyWithoutStrictLeavesAFunctionWithNoContractAlone(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, "meow f(x int) int {\n  10 / x\n}\n")
	if code != 0 || strings.Contains(out, "f (") || strings.Contains(out, "proved: f") ||
		!strings.Contains(out, "No functions to verify: a function needs to be pure and to have a contract") {
		t.Errorf("without -strict; code %d:\n%s", code, out)
	}
}

// A contract-less function that proves its divisions is reported as proved,
// trivially so when it has nothing to prove.
func TestVerifyStrictProvesAContractlessFunctionWithNothingToProve(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, "meow g(x int) int {\n  x\n}\n", "-strict")
	if code != 0 || !strings.Contains(out, "proved: g") {
		t.Errorf("code %d:\n%s", code, out)
	}
}

// A contract-less function that cannot be translated is reported as skipped,
// but that alone does not fail under -strict, and there is no refusal note.
func TestVerifyStrictReportsASkippedFunctionWithNoContractWithoutFailing(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, "meow f(n int) int {\n  nyan t = voice(n)\n  n\n}\n", "-strict")
	if code != 0 || !strings.Contains(out, "skipped: f (") || strings.Contains(out, "-strict refuses") {
		t.Errorf("code %d:\n%s", code, out)
	}
}
