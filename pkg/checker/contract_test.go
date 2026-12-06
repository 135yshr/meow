package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

func parseOnly(t *testing.T, src string) *ast.Program {
	t.Helper()
	prog, errs := parser.New(lexer.New(src, "test.nyan").Tokens()).Parse()
	if len(errs) > 0 {
		t.Fatalf("parse errors: %v", errs)
	}
	return prog
}

// contractErrs checks a meow program and returns its errors as text.
func contractErrs(t *testing.T, src string) string {
	t.Helper()
	l := parseOnly(t, src)
	_, errs := checker.New().Check(l)
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error() + "\n")
	}
	return b.String()
}

func TestContractMustBeBool(t *testing.T) {
	got := contractErrs(t, "meow f(x int) int\n  beg x + 1\n{\n  bring x\n}\n")
	if !strings.Contains(got, "A contract must be a bool, got int") {
		t.Errorf("errors:\n%s", got)
	}
}

func TestContractIsHeldToPurity(t *testing.T) {
	got := contractErrs(t, "pounce meow noisy(x int) bool {\n  nya(x)\n  bring yarn\n}\nmeow f(x int) int\n  beg noisy(x)\n  beg nya(x) == nya(x)\n{\n  bring x\n}\n")
	if !strings.Contains(got, "a contract clause must be pure, so it cannot call noisy") || !strings.Contains(got, "a contract clause must be pure, so it cannot call nya") {
		t.Errorf("errors:\n%s", got)
	}
}

// Any function without effects may be called in a contract.
func TestContractMayCallAPureFunction(t *testing.T) {
	got := contractErrs(t, "meow positive(x int) bool {\n  bring x > 0\n}\nmeow f(x int) int\n  beg positive(x)\n  vow positive(prey)\n{\n  bring x\n}\n")
	if got != "" {
		t.Errorf("errors:\n%s", got)
	}
}

func TestResultIsTheReturnType(t *testing.T) {
	got := contractErrs(t, "meow f(x int) int\n  vow prey >= 0\n{\n  bring x\n}\n")
	if got != "" {
		t.Errorf("errors:\n%s", got)
	}
	// result is an int, so using it as a string is a type error.
	got = contractErrs(t, "meow f(x int) int\n  vow prey + \"a\" == \"a\"\n{\n  bring x\n}\n")
	if got == "" {
		t.Error("result should be an int, so adding a string is an error")
	}
}

func TestResultOnlyInEnsures(t *testing.T) {
	got := contractErrs(t, "meow f(x int) int\n  beg result > 0\n{\n  bring x\n}\n")
	if !strings.Contains(got, "can only be used in an") {
		t.Errorf("errors:\n%s", got)
	}
}

func TestResultInAFunctionWithNoValue(t *testing.T) {
	got := contractErrs(t, "pounce meow f(x int)\n  vow prey > 0\n{\n  nya(x)\n}\n")
	if !strings.Contains(got, "cannot be used in the vow clause of a function that returns no value") {
		t.Errorf("errors:\n%s", got)
	}
	// An ensures that does not mention result is fine without a return value.
	if got := contractErrs(t, "pounce meow f(x int)\n  vow x > 0\n{\n  nya(x)\n}\n"); got != "" {
		t.Errorf("errors:\n%s", got)
	}
}

func TestParameterNamedResultClashes(t *testing.T) {
	got := contractErrs(t, "meow f(result int) int\n  vow prey >= 0\n{\n  bring result\n}\n")
	if !strings.Contains(got, "parameter result clashes with prey in the vow clause") {
		t.Errorf("errors:\n%s", got)
	}
	// With no ensures, a parameter called result is an ordinary parameter.
	if got := contractErrs(t, "meow f(result int) int\n  beg result > 0\n{\n  bring result\n}\n"); got != "" {
		t.Errorf("errors:\n%s", got)
	}
}

func TestContractSeesParametersAndTopLevelNames(t *testing.T) {
	got := contractErrs(t, "nyan limit = 10\nmeow f(x int) int\n  beg x < limit\n  vow prey <= limit\n{\n  bring x\n}\n")
	if got != "" {
		t.Errorf("errors:\n%s", got)
	}
}

func TestContractCannotSeeALocalOfTheBody(t *testing.T) {
	got := contractErrs(t, "meow f(x int) int\n  beg y > 0\n{\n  nyan y = 1\n  bring x\n}\n")
	if !strings.Contains(got, "undefined variable y") {
		t.Errorf("errors:\n%s", got)
	}
}

func TestAFunctionThatIsNotPureMayCarryAContract(t *testing.T) {
	got := contractErrs(t, "pounce meow f(x int) int\n  beg x > 0\n{\n  nya(x)\n  bring x\n}\n")
	if got != "" {
		t.Errorf("errors:\n%s", got)
	}
}

func TestContractMessagesSpeakWhisker(t *testing.T) {
	prog, perrs := whisker.Parse("effect fn f(x Int)\n  ensures result > 0\n{\n  print(x)\n}\nfn g(x Int) Int\n  requires result > 0\n{\n  return x\n}\n", "t.wsk")
	if len(perrs) > 0 {
		t.Fatal(perrs)
	}
	_, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error() + "\n")
	}
	got := b.String()
	if !strings.Contains(got, "result cannot be used in the ensures clause of a function that returns no value") ||
		!strings.Contains(got, "result can only be used in an ensures clause") {
		t.Errorf("errors:\n%s", got)
	}
}
