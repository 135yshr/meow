package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/whisker"
)

// wskErrs checks Whisker source and says what the checker reported, one error
// to a line. A source that does not parse fails the test.
func wskErrs(t *testing.T, src string) string {
	t.Helper()
	prog, perrs := whisker.Parse(src, "t.wsk")
	if len(perrs) > 0 {
		t.Fatalf("parse: %v\n%s", perrs, src)
	}
	_, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error() + "\n")
	}
	return b.String()
}

const wskKinds = `type ParseError struct {
  Empty
  BadDigit(ch string)
}
type LookupError struct {
  NotFound
}
`

func TestResultTypesAreAccepted(t *testing.T) {
	for name, src := range map[string]string{
		"error":           "fn f(b int) int | error {\n  if b == 0 { return err(\"zero\") }\n  return b\n}\n",
		"a function type": "fn parse(s string) int | error {\n  if s == \"\" { return err(\"empty\") }\n  return 1\n}\nf fn(string) int | error := parse\nprint(f(\"a\") catch 0)\n",
		"a method":        "type Box struct { n int }\nfn (b Box) get() int | error {\n  if b.n == 0 { return err(\"empty\") }\n  return b.n\n}\nprint(Box(1).get() catch 0)\n",
		"a method result": "type Box struct { n int }\nfn (b Box) get() int | error {\n  if b.n == 0 { return err(\"empty\") }\n  return b.n\n}\nfn use(b Box) int | error {\n  return b.get()? + 1\n}\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

func TestOnlyAnErrorTypeMayFollowTheBar(t *testing.T) {
	for name, src := range map[string]string{
		"a string":    "fn f() int | string {\n  return 1\n}\n",
		"an int":      "fn f() int | int {\n  return 1\n}\n",
		"a list":      "fn f() int | list {\n  return 1\n}\n",
		"a func type": "fn f() int | fn() int {\n  return 1\n}\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "the right of | can only be error") {
			t.Errorf("%s: errors = %q, want one saying only error can follow |", name, got)
		}
	}
	if got := wskErrs(t, "fn f() int | Nope {\n  return 1\n}\n"); !strings.Contains(got, "Unknown type Nope") {
		t.Errorf("an unknown name says %q", got)
	}
}

func TestErrorCannotBeOnTheLeftOfTheBar(t *testing.T) {
	got := wskErrs(t, "fn f() error | error {\n  return err(\"x\")\n}\n")
	if !strings.Contains(got, "the left of |") {
		t.Errorf("errors = %q", got)
	}
}

// Meow's furball is Whisker's error.
func TestMeowWritesFurballWhereWhiskerWritesError(t *testing.T) {
	src := "meow f(b int) int | furball {\n  sniff (b == 0) { bring hiss(\"zero\") }\n  bring b\n}\nmeow g(b int) int {\n  bring f(b)\n}\nmeow h(b int) int | furball {\n  bring f(b)\n}\n"
	got := checkErrors(t, src)
	if !strings.Contains(got, "int | furball") || !strings.Contains(got, "it may fail") {
		t.Errorf("errors = %q, want one for g naming int | furball", got)
	}
	if strings.Count(got, "Hiss!") != 1 {
		t.Errorf("errors = %q, want one for g and none for f or h", got)
	}
	wsk := wskErrs(t, "fn f(b int) int | error {\n  if b == 0 { return err(\"zero\") }\n  return b\n}\nfn g(b int) int {\n  return f(b)\n}\n")
	if !strings.Contains(wsk, "int | error") || strings.Contains(wsk, "furball") {
		t.Errorf("errors = %q, want it to speak Whisker", wsk)
	}
}

func TestATypedFunctionMustHandleOrPassOnACalleeThatFails(t *testing.T) {
	callee := "fn parse(s string) int | error {\n  if s == \"\" { return err(\"empty\") }\n  return 1\n}\n"
	got := wskErrs(t, callee+"fn f(s string) int {\n  return parse(s) + 1\n}\n")
	if !strings.Contains(got, "parse may fail") || !strings.Contains(got, "?") || !strings.Contains(got, "x catch err { ... }") {
		t.Errorf("errors = %q, want one pointing at ? or catch", got)
	}
	for name, src := range map[string]string{
		"a default":       callee + "fn f(s string) int {\n  return parse(s) catch 0\n}\n",
		"a handler":       callee + "fn f(s string) int {\n  return parse(s) catch err { 0 }\n}\n",
		"it flows":        callee + "fn f(s string) int | error {\n  return parse(s)\n}\n",
		"passed on":       callee + "fn f(s string) int | error {\n  n := parse(s)? + 1\n  return n\n}\n",
		"inside a catch":  callee + "fn f(s string) int {\n  return (parse(s) catch 0) + 1\n}\n",
		"not called":      callee + "fn f(s string) int {\n  g := parse\n  return 0\n}\n",
		"not applied yet": "fn two(a int, b int) int | error {\n  return err(\"x\")\n}\nfn f() int {\n  g := two(1)\n  return 0\n}\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

// A handler's block runs as part of the function around it, so a failure there
// flows out of it.
func TestAHandlersFailureFlowsOutOfTheFunction(t *testing.T) {
	callee := "fn parse(s string) int | error {\n  if s == \"\" { return err(\"empty\") }\n  return 1\n}\n"
	got := wskErrs(t, callee+"fn f(s string) int {\n  return parse(s) catch e { err(\"again\") }\n}\n")
	if !strings.Contains(got, "Function f declares return type int but calls err") {
		t.Errorf("errors = %q, want f to be refused for the err in its handler", got)
	}
	if got := wskErrs(t, callee+"fn f(s string) int | error {\n  return parse(s) catch e { err(\"again\") }\n}\n"); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

func TestWhereNothingIsDeclaredNothingIsChecked(t *testing.T) {
	src := `fn parse(s string) int | error {
  if s == "" { return err("empty") }
  return 1
}
fn caller(s string) {
  parse(s)?
}
f := fn() { err("in a lambda") }
g := fn(s) { parse(s) }
n := parse("a")
`
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

func TestOperationFailuresAreNotCounted(t *testing.T) {
	src := "fn f(a int, b int, xs list) int {\n  return a / b + xs[3]\n}\n"
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

func TestAnErrorFunctionMayFailWithAnyKind(t *testing.T) {
	src := wskKindsParse + `fn f(b int) int | error {
  if b == 0 { return err("words") }
  if b == 1 { return err(Empty) }
  return err(NotFound)
}
`
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

// A failure is a value, so a pure function may be declared to return one.
func TestAPureFunctionMayBeDeclaredToFail(t *testing.T) {
	for name, src := range map[string]string{
		"error": "fn f(x int) int | error {\n  return x\n}\n",
		"bare":  "fn f(x int) error {\n  return ()\n}\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
	if got := checkErrors(t, "meow f(x int) int | furball {\n  bring x\n}\n"); got != "" {
		t.Errorf("meow says %q", got)
	}
}

func TestAFunctionOfErrorAloneReturnsNoValueAndMayFail(t *testing.T) {
	src := `fn validate(x int) error {
  if x < 0 { return err("negative") }
}
fn check(x int) error {
  validate(x)?
}
validate(1) catch print("never")
`
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
	got := wskErrs(t, "fn validate(x int) error {\n  return x\n}\n")
	if !strings.Contains(got, "returns no value on success") {
		t.Errorf("errors = %q", got)
	}
	got = wskErrs(t, "fn validate(x int) error {\n  return err(\"x\")\n}\nfn f(x int) int {\n  validate(x)?\n  return x\n}\n")
	if !strings.Contains(got, "? passes a failure on from function f, which cannot fail") {
		t.Errorf("errors = %q", got)
	}
	// Meow: furball alone is the same.
	if got := checkErrors(t, "meow validate(x int) furball {\n  sniff (x < 0) { bring hiss(\"negative\") }\n}\n"); got != "" {
		t.Errorf("meow: unexpected errors:\n%s", got)
	}
}

// Only error is special: another type is returned as a value.
func TestANamedTypeResultIsAPlainValue(t *testing.T) {
	src := wskKinds + "fn make() ParseError {\n  return Empty\n}\nfn use() int {\n  e := make()\n  return 1\n}\n"
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

func TestReturningAnErrorFailsWithIt(t *testing.T) {
	callee := "fn parse(s string) int | error {\n  if s == \"\" { return err(\"empty\") }\n  return 1\n}\n"
	src := callee + "fn f(s string) int | error {\n  return parse(s) catch err { return err }\n}\n"
	// A return in a handler's block is refused for now (#238), so the error is
	// returned from the function's own body.
	if got := wskErrs(t, src); !strings.Contains(got, "return is not allowed in the block of") {
		t.Errorf("errors = %q", got)
	}
	src = callee + "fn f(s string) int | error {\n  return err(\"again\")\n}\n"
	prog, perrs := whisker.Parse(src, "t.wsk")
	if len(perrs) > 0 {
		t.Fatal(perrs)
	}
	info, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	// The err(...) that parse returns, and the one f returns.
	if len(info.FailReturns) != 2 {
		t.Errorf("FailReturns = %v, want the return of each err(...)", info.FailReturns)
	}
}

// A function with no declared result gives unit, and so does a call of it.
func TestAFunctionWithNoResultTypeGivesUnit(t *testing.T) {
	info, errs := check(t, "meow quiet() {\n  nyan x = 1\n}\nnyan r = quiet()\nnyan u = ()\nnyan same = r == u\n")
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if got := info.VarTypes["r"].String(); got != "unit" {
		t.Errorf("a call of quiet has type %s, want unit", got)
	}
	if got := checkErrors(t, "meow quiet() {\n  nyan x = 1\n}\nnyan n int = quiet()\n"); !strings.Contains(got, "declared as int") {
		t.Errorf("a unit is not an int: %q", got)
	}
	if got := checkErrors(t, "meow f() {\n  bring 1\n}\n"); !strings.Contains(got, "no return type") {
		t.Errorf("returning a value from a function with no result type: %q", got)
	}
}

// get answers with an Option.
func TestGetGivesAnOptionOfTheBasket(t *testing.T) {
	info, errs := check(t, "nyan m = {\"a\": 1}\nnyan o = get(m, \"a\")\nnyan n int = unwrap_or(o, 0)\n")
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if got := info.VarTypes["o"].String(); !strings.HasPrefix(got, "Option") {
		t.Errorf("get gives %s, want an Option", got)
	}
}
