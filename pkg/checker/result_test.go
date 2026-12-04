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
		"error": "fn f(b int) int | error {\n  if b == 0 { fail(\"zero\") }\n  return b\n}\n",
		"a type of the program's own": wskKinds +
			"fn f(b int) int | ParseError {\n  if b == 0 { fail(Empty) }\n  return b\n}\n",
		"a struct":        "type Bad struct { line int }\nfn f(b int) int | Bad {\n  if b == 0 { fail(Bad(1)) }\n  return b\n}\n",
		"a new type":      "type Code int\nfn f(b int) int | Code {\n  if b == 0 { fail(Code(4)) }\n  return b\n}\n",
		"a function type": "fn parse(s string) int | error {\n  if s == \"\" { fail(\"empty\") }\n  return 1\n}\nf fn(string) int | error := parse\nprint(f(\"a\") catch 0)\n",
		"a method":        "type Box struct { n int }\nfn (b Box) get() int | error {\n  if b.n == 0 { fail(\"empty\") }\n  return b.n\n}\nprint(Box(1).get() catch 0)\n",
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
		if !strings.Contains(got, "the right of | can only be an error type") {
			t.Errorf("%s: errors = %q, want one saying only an error type can follow |", name, got)
		}
	}
	if got := wskErrs(t, "fn f() int | Nope {\n  return 1\n}\n"); !strings.Contains(got, "Unknown type Nope") {
		t.Errorf("an unknown name says %q", got)
	}
}

func TestErrorCannotBeOnTheLeftOfTheBar(t *testing.T) {
	got := wskErrs(t, "fn f() error | error {\n  fail(\"x\")\n}\n")
	if !strings.Contains(got, "the left of |") {
		t.Errorf("errors = %q", got)
	}
}

// Meow's furball is Whisker's error.
func TestMeowWritesFurballWhereWhiskerWritesError(t *testing.T) {
	src := "meow f(b int) int | furball {\n  sniff (b == 0) { hiss(\"zero\") }\n  bring b\n}\nmeow g(b int) int {\n  bring f(b)\n}\nmeow h(b int) int | furball {\n  bring f(b)\n}\n"
	got := checkErrors(t, src)
	if !strings.Contains(got, "Function g declares return type int") || !strings.Contains(got, "int | furball") {
		t.Errorf("errors = %q, want one for g naming int | furball", got)
	}
	if strings.Contains(got, "Function h") || strings.Contains(got, "Function f") {
		t.Errorf("errors = %q, want none for f or h", got)
	}
	wsk := wskErrs(t, "fn f(b int) int | error {\n  if b == 0 { fail(\"zero\") }\n  return b\n}\nfn g(b int) int {\n  return f(b)\n}\n")
	if !strings.Contains(wsk, "int | error") || strings.Contains(wsk, "furball") {
		t.Errorf("errors = %q, want it to speak Whisker", wsk)
	}
}

func TestATypedFunctionThatFailsMustSayItMay(t *testing.T) {
	got := wskErrs(t, "fn f(b int) int {\n  if b == 0 { fail(\"zero\") }\n  return b\n}\n")
	if !strings.Contains(got, "Function f declares return type int but calls fail") || !strings.Contains(got, "int | error") {
		t.Errorf("errors = %q, want one that points at int | error", got)
	}
}

func TestATypedFunctionMustHandleOrDeclareACalleeThatFails(t *testing.T) {
	callee := "fn parse(s string) int | error {\n  if s == \"\" { fail(\"empty\") }\n  return 1\n}\n"
	got := wskErrs(t, callee+"fn f(s string) int {\n  return parse(s)\n}\n")
	if !strings.Contains(got, "Function f declares return type int but calls parse, which may fail, without handling it") ||
		!strings.Contains(got, "int | error") || !strings.Contains(got, "x catch err { ... }") {
		t.Errorf("errors = %q, want one pointing at | error or catch", got)
	}
	for name, src := range map[string]string{
		"a default":       callee + "fn f(s string) int {\n  return parse(s) catch 0\n}\n",
		"a handler":       callee + "fn f(s string) int {\n  return parse(s) catch err { 0 }\n}\n",
		"it flows":        callee + "fn f(s string) int | error {\n  return parse(s)\n}\n",
		"a deeper call":   callee + "fn f(s string) int | error {\n  n := parse(s) + 1\n  return n\n}\n",
		"inside a catch":  callee + "fn f(s string) int {\n  return parse(s) + 1 catch 0\n}\n",
		"in a try":        callee + "fn f(s string) int {\n  r := try(fn() { parse(s) })\n  return 0\n}\n",
		"not called":      callee + "fn f(s string) int {\n  g := parse\n  return 0\n}\n",
		"not applied yet": "fn two(a int, b int) int | error {\n  fail(\"x\")\n  return a\n}\nfn f() int {\n  g := two(1)\n  return 0\n}\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

// A handler's block runs as part of the function around it, so a failure there
// flows out of it.
func TestAHandlersFailureFlowsOutOfTheFunction(t *testing.T) {
	callee := "fn parse(s string) int | error {\n  if s == \"\" { fail(\"empty\") }\n  return 1\n}\n"
	got := wskErrs(t, callee+"fn f(s string) int {\n  return parse(s) catch err { fail(\"again\") }\n}\n")
	if !strings.Contains(got, "Function f declares return type int but calls fail") {
		t.Errorf("errors = %q, want f to be refused for the fail in its handler", got)
	}
	if got := wskErrs(t, callee+"fn f(s string) int | error {\n  return parse(s) catch err { fail(\"again\") }\n}\n"); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

func TestWhereNothingIsDeclaredNothingIsChecked(t *testing.T) {
	src := `fn parse(s string) int | error {
  if s == "" { fail("empty") }
  return 1
}
fn plain(s string) {
  fail("no return type")
}
fn caller(s string) {
  parse(s)
}
f := fn() { fail("in a lambda") }
g := fn(s) { parse(s) }
parse("")
n := parse("")
`
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

func TestATypedBindingMustHandleACallThatMayFail(t *testing.T) {
	callee := "fn parse(s string) int | error {\n  if s == \"\" { fail(\"empty\") }\n  return 1\n}\n"
	got := wskErrs(t, callee+"n int := parse(\"a\")\n")
	if !strings.Contains(got, "n is declared as int but its value comes from a call that may fail") {
		t.Errorf("errors = %q", got)
	}
	if got := wskErrs(t, callee+"n int := parse(\"a\") catch 0\n"); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
	// Written without a type, the binding says nothing about its value.
	if got := wskErrs(t, callee+"n := parse(\"a\")\n"); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

func TestOperationFailuresAreNotCounted(t *testing.T) {
	src := "fn f(a int, b int, xs list) int {\n  return a / b + xs[3]\n}\n"
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

func TestAFunctionThatFailsWithOneTypeFailsWithOnlyThat(t *testing.T) {
	for name, src := range map[string]string{
		"a message":  wskKinds + "fn f(b int) int | ParseError {\n  fail(\"words\")\n  return b\n}\n",
		"two values": wskKinds + "fn f(b int) int | ParseError {\n  fail(Empty, Empty)\n  return b\n}\n",
		"no value":   wskKinds + "fn f(b int) int | ParseError {\n  fail()\n  return b\n}\n",
		"another type": wskKinds +
			"fn f(b int) int | ParseError {\n  fail(NotFound)\n  return b\n}\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "Function f fails with ParseError only") {
			t.Errorf("%s: errors = %q, want one saying f fails with ParseError only", name, got)
		}
	}
	for name, src := range map[string]string{
		"a variant": wskKinds + "fn f(b int) int | ParseError {\n  fail(BadDigit(\"x\"))\n  return b\n}\n",
		"a bound":   wskKinds + "fn f(b int) int | ParseError {\n  e := Empty\n  fail(e)\n  return b\n}\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

func TestAnErrorFunctionMayFailWithAnyKind(t *testing.T) {
	src := wskKinds + `fn f(b int) int | error {
  if b == 0 { fail("words") }
  if b == 1 { fail(Empty) }
  fail(NotFound)
  return b
}
`
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

func TestAFunctionThatFailsWithOneTypeMayCallOnlyThatKind(t *testing.T) {
	kinds := wskKinds + "fn look(s string) int | LookupError {\n  fail(NotFound)\n  return 1\n}\nfn gen(s string) int | error {\n  fail(\"x\")\n  return 1\n}\nfn own(s string) int | ParseError {\n  fail(Empty)\n  return 1\n}\n"
	for name, src := range map[string]string{
		"another kind":  kinds + "fn f(s string) int | ParseError {\n  return look(s)\n}\n",
		"a plain error": kinds + "fn f(s string) int | ParseError {\n  return gen(s)\n}\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "Function f fails with ParseError only, but calls") {
			t.Errorf("%s: errors = %q", name, got)
		}
	}
	for name, src := range map[string]string{
		"the same kind": kinds + "fn f(s string) int | ParseError {\n  return own(s)\n}\n",
		"converted":     kinds + "fn f(s string) int | ParseError {\n  return look(s) catch err { fail(Empty) }\n}\n",
		"handled":       kinds + "fn f(s string) int | ParseError {\n  return look(s) catch 0\n}\n",
		"rethrown":      kinds + "fn f(s string) int | ParseError {\n  return own(s) catch err { fail(err) }\n}\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
	// An error nothing is known about is not known to be a ParseError.
	got := wskErrs(t, kinds+"fn f(s string) int | ParseError {\n  return gen(s) catch err { fail(err) }\n}\n")
	if !strings.Contains(got, "not known to carry a ParseError") {
		t.Errorf("errors = %q", got)
	}
}

func TestAPureFunctionCannotFail(t *testing.T) {
	for name, src := range map[string]string{
		"error":     "pure fn f(x int) int | error {\n  return x\n}\n",
		"bare":      "pure fn f(x int) error {\n  return nil\n}\n",
		"own types": wskKinds + "pure fn f(x int) int | ParseError {\n  return x\n}\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "pure function f cannot be declared to fail") ||
			!strings.Contains(got, "requires") || !strings.Contains(got, "sum type") {
			t.Errorf("%s: errors = %q", name, got)
		}
	}
	if got := checkErrors(t, "trill meow f(x int) int | furball {\n  bring x\n}\n"); !strings.Contains(got, "beg") {
		t.Errorf("meow says %q, want it to name beg", got)
	}
}

func TestAFunctionOfErrorAloneReturnsNoValueAndMayFail(t *testing.T) {
	src := `fn validate(x int) error {
  if x < 0 { fail("negative") }
  return nil
}
fn check(x int) error {
  validate(x)
}
fn twice(x int) error {
  r := try(fn() { validate(x) })
  return r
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
	got = wskErrs(t, "fn validate(x int) error {\n  fail(\"x\")\n}\nfn f(x int) int {\n  validate(x)\n  return x\n}\n")
	if !strings.Contains(got, "Function f declares return type int but calls validate, which may fail") {
		t.Errorf("errors = %q", got)
	}
	// Meow: furball alone is the same.
	if got := checkErrors(t, "meow validate(x int) furball {\n  sniff (x < 0) { hiss(\"negative\") }\n}\n"); got != "" {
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
	callee := "fn parse(s string) int | error {\n  if s == \"\" { fail(\"empty\") }\n  return 1\n}\n"
	src := callee + "fn f(s string) int | error {\n  return parse(s) catch err { return err }\n}\n"
	// A return in a handler's block is refused for now (#238), so the error is
	// returned from the function's own body.
	if got := wskErrs(t, src); !strings.Contains(got, "return is not allowed in the block of") {
		t.Errorf("errors = %q", got)
	}
	src = callee + "fn f(s string) int | error {\n  r := try(fn() { parse(s) })\n  return r\n}\n"
	prog, perrs := whisker.Parse(src, "t.wsk")
	if len(perrs) > 0 {
		t.Fatal(perrs)
	}
	info, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(info.FailReturns) != 1 {
		t.Errorf("FailReturns = %v, want the one return of what try gave", info.FailReturns)
	}
}
