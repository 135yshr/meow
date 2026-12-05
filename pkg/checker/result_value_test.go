package checker_test

import (
	"strings"
	"testing"
)

// The tests below are the acceptance criteria of #254: a call of a function
// that may fail is a result, which `?` or `catch` turns into the value or
// passes the failure on.

const wskKindsParse = wskKinds + `fn (e ParseError) message() string {
  return match e { Empty => "empty input", BadDigit(c) => "bad digit: " + c }
}
`

// Given fn f() int | error, n := f() followed by n + 1 is refused, and the
// message names both fixes.
func TestAResultCannotBeUsedAsTheValueItHolds(t *testing.T) {
	for name, src := range map[string]string{
		"arithmetic": wskParse + "n := parse(\"a\")\nprint(n + 1)\n",
		"direct":     wskParse + "print(parse(\"a\") + 1)\n",
		"condition":  wskParse + "if parse(\"a\") == 1 { print(1) }\n",
		"index":      wskParse + "xs := [1, 2]\nprint(xs[parse(\"a\")])\n",
		"member":     "type Box struct { n int }\neffect fn mk(s string) Box | error { return err(\"x\") }\nprint(mk(\"a\").n)\n",
		"negated":    wskParse + "print(-parse(\"a\"))\n",
		"typed":      wskParse + "n int := parse(\"a\")\n",
		"argument": wskParse + "effect fn double(x int) int { return x * 2 }\n" +
			"print(double(parse(\"a\")))\n",
		"returned": wskParse + "effect fn plain(s string) int {\n  return parse(s)\n}\n",
		"match":    wskParse + "print(match parse(\"a\") { 1 => \"one\", _ => \"other\" })\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "?") || !strings.Contains(got, "catch") || !strings.Contains(got, "| error") {
			t.Errorf("%s: errors = %q, want one naming ? and catch and the result type", name, got)
		}
	}
	// Meow says the same in its own words.
	got := checkErrors(t, nyanParse+"nyan n = parse(\"a\")\nnya(n + 1)\n")
	if !strings.Contains(got, "?") || !strings.Contains(got, "~>") || !strings.Contains(got, "int | furball") {
		t.Errorf("meow: errors = %q", got)
	}
}

// A result is a value of its own: bound, put in a list, handed to a function
// that takes one, and handled later.
func TestAResultMayBeBoundListedAndHandledLater(t *testing.T) {
	for name, src := range map[string]string{
		"bound":  wskParse + "r := parse(\"a\")\nprint(r catch 0 + 1)\n",
		"listed": wskParse + "r := parse(\"a\")\nxs := [r, parse(\"\")]\nprint(xs[0] catch 0)\n",
		"passed": wskParse + "show := fn(r) { print(r catch 0) }\nshow(parse(\"a\"))\n",
		"later":  wskParse + "r := parse(\"a\")\neffect fn g() int | error {\n  return r?\n}\n",
		"printed": wskParse +
			"print(parse(\"a\"))\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
	// Once bound, what it holds is still a result: using it as a number is the
	// same mistake.
	got := wskErrs(t, wskParse+"r := parse(\"a\")\nprint(r + 1)\n")
	if !strings.Contains(got, "r may fail") {
		t.Errorf("errors = %q, want it to name r", got)
	}
}

// a := f()? in a function that may fail is accepted and a is an int.
func TestQuestionGivesTheValueInAFunctionThatMayFail(t *testing.T) {
	src := wskParse + "effect fn load(s string) int | error {\n  a := parse(s)?\n  n int := parse(s)?\n  return a + n\n}\n"
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
	// It is an int, not a string.
	bad := wskParse + "effect fn load(s string) int | error {\n  a := parse(s)?\n  return a + \"x\"\n}\n"
	if got := wskErrs(t, bad); !strings.Contains(got, "Cannot add int and string") {
		t.Errorf("errors = %q, want a being an int", got)
	}
	// Meow.
	if got := checkErrors(t, nyanParse+"pounce meow load(s string) int | furball {\n  nyan a = parse(s)?\n  bring a + 1\n}\n"); got != "" {
		t.Errorf("meow: unexpected errors:\n%s", got)
	}
}

// ? is refused where nothing can receive the failure.
func TestQuestionIsRefusedInAFunctionThatCannotFail(t *testing.T) {
	for name, src := range map[string]string{
		"typed":  wskParse + "effect fn f(s string) int {\n  return parse(s)?\n}\n",
		"bool":   wskParse + "effect fn f(s string) bool {\n  n := parse(s)?\n  return n == 1\n}\n",
		"method": wskParse + "type Box struct { n int }\nfn (b Box) get(s string) int {\n  return parse(s)?\n}\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "? passes a failure on") || !strings.Contains(got, "cannot fail") ||
			!strings.Contains(got, "| error") {
			t.Errorf("%s: errors = %q, want one that points at | error", name, got)
		}
	}
	got := checkErrors(t, nyanParse+"pounce meow f(s string) int {\n  bring parse(s)?\n}\n")
	if !strings.Contains(got, "? passes a failure on") || !strings.Contains(got, "furball") {
		t.Errorf("meow: errors = %q", got)
	}
}

// ? is accepted at the top level, in tests and examples, in lambdas, and in a
// function that declares no return type.
func TestQuestionIsAcceptedWhereAFailureCanGoSomewhere(t *testing.T) {
	for name, src := range map[string]string{
		"top level":   wskParse + "n := parse(\"a\")?\nprint(n)\n",
		"test":        wskParse + "effect fn test_parse() {\n  n := parse(\"a\")?\n  assert_eq(n, 1)\n}\n",
		"example":     wskParse + "effect fn example_parse() {\n  n := parse(\"a\")?\n  print(n)\n  // Output:\n  // 1\n}\n",
		"typed test":  wskParse + "effect fn test_parse() int {\n  return parse(\"a\")?\n}\n",
		"lambda":      wskParse + "f := fn(s string) { return parse(s)? + 1 }\nprint(f(\"a\") catch 0)\n",
		"lambda arg":  wskParse + "print(map([\"a\"], fn(s) { parse(s)? }))\n",
		"untyped fn":  wskParse + "effect fn go(s string) {\n  n := parse(s)?\n  print(n)\n}\n",
		"in function": wskParse + "effect fn load(s string) int | error {\n  return parse(s)?\n}\n",
		"error only":  wskParse + "effect fn run(s string) error {\n  parse(s)?\n}\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
	if got := checkErrors(t, nyanParse+"nyan n = parse(\"a\")?\nnya(n)\npounce meow test_p() {\n  parse(\"a\")?\n}\n"); got != "" {
		t.Errorf("meow: unexpected errors:\n%s", got)
	}
	if got := checkErrors(t, nyanParse+"pounce meow catwalk_p() {\n  parse(\"a\")?\n}\n"); got != "" {
		t.Errorf("meow catwalk: unexpected errors:\n%s", got)
	}
}

// A handler's block is a function the catch calls, so ? in it would leave the
// block and not the code around it: it is refused for now, as bring is.
func TestQuestionIsRefusedInAHandlerBlock(t *testing.T) {
	src := wskParse + "effect fn f(s string) int | error {\n  return parse(s) catch err { parse(\"b\")? }\n}\n"
	if got := wskErrs(t, src); !strings.Contains(got, "? is not allowed in the block of") {
		t.Errorf("errors = %q", got)
	}
}

// n := f() catch 0 and f() catch e { ... } give the value, an int.
func TestCatchGivesTheValueTheResultHolds(t *testing.T) {
	for name, src := range map[string]string{
		"default": wskParse + "n := parse(\"a\") catch 0\nprint(n + 1)\n",
		"handler": wskParse + "n := parse(\"a\") catch err { 0 }\nprint(n + 1)\n",
		"typed":   wskParse + "n int := parse(\"a\") catch 0\nprint(n)\n",
		"bound":   wskParse + "r := parse(\"a\")\nn int := r catch 0\nprint(n)\n",
		"piped":   wskParse + "n int := \"a\" |> parse catch 0\nprint(n)\n",
		"piped call": wskParse + "effect fn add(s string, k int) int | error { return parse(s)? + k }\n" +
			"n int := \"a\" |> add(2) catch 0\nprint(n)\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
	if got := wskErrs(t, wskParse+"n := parse(\"a\") catch 0\nprint(n + \"x\")\n"); !strings.Contains(got, "Cannot add int and string") {
		t.Errorf("errors = %q, want n an int", got)
	}
	if got := checkErrors(t, nyanParse+"nyan n = parse(\"a\") ~> 0\nnya(n + 1)\nnyan m = parse(\"a\") ~> err { 1 }\nnya(m + 1)\n"); got != "" {
		t.Errorf("meow: unexpected errors:\n%s", got)
	}
}

// A literal cannot fail, so there is nothing to catch.
func TestCatchOfAnExpressionThatCannotFailIsRefused(t *testing.T) {
	for name, src := range map[string]string{
		"int":     "print(5 catch 0)\n",
		"string":  "print(\"a\" catch \"b\")\n",
		"list":    "print([1] catch [])\n",
		"handler": "print(5 catch err { 0 })\n",
	} {
		if got := wskErrs(t, src); !strings.Contains(got, "cannot fail") {
			t.Errorf("%s: errors = %q", name, got)
		}
	}
	if got := checkErrors(t, "nya(5 ~> 0)\n"); !strings.Contains(got, "cannot fail") {
		t.Errorf("meow: errors = %q", got)
	}
}

// A function that may fail returns its value as it is, and fails with err(...).
func TestReturningTheValueOrAFailure(t *testing.T) {
	for name, src := range map[string]string{
		"value":   "effect fn f(b int) int | error {\n  return b\n}\n",
		"message": "effect fn f(b int) int | error {\n  if b == 0 { return err(\"zero\") }\n  return b\n}\n",
		"a sum":   wskKinds + "effect fn f(b int) int | error {\n  if b == 0 { return err(Empty) }\n  return err(BadDigit(\"x\"))\n}\n",
		"a struct": "type Bad struct { line int }\n" +
			"effect fn f(b int) int | error {\n  if b == 0 { return err(Bad(1)) }\n  return b\n}\n",
		"a new type":  "type Code int\neffect fn f(b int) int | error {\n  if b == 0 { return err(Code(4)) }\n  return b\n}\n",
		"error alone": "effect fn f(b int) error {\n  if b == 0 { return err(\"zero\") }\n}\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
	for name, src := range map[string]string{
		"a number": "effect fn f(b int) int | error {\n  return err(42)\n}\n",
		"a bool":   "effect fn f(b int) int | error {\n  return err(true)\n}\n",
		"a list":   "effect fn f(b int) int | error {\n  return err([1, 2])\n}\n",
		"a float":  "effect fn f(b int) int | error {\n  return err(1.5)\n}\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "err cannot make a failure from") {
			t.Errorf("%s: errors = %q, want err refused", name, got)
		}
	}
	if got := checkErrors(t, "pounce meow f(b int) int | furball {\n  bring hiss(42)\n}\n"); !strings.Contains(got, "hiss cannot make a failure from int") {
		t.Errorf("meow: errors = %q", got)
	}
	if got := checkErrors(t, nyanKinds+"pounce meow f(b int) int | furball {\n  sniff (b == 0) { bring hiss(Empty) }\n  bring hiss(\"x\")\n}\n"); got != "" {
		t.Errorf("meow: unexpected errors:\n%s", got)
	}
}

const nyanKinds = "kitty ParseError {\n  Empty\n  BadDigit(ch: string)\n}\n"

// A value whose type has a message() method is a failure when it is returned
// from a function that may fail, with nothing around it.
func TestAValueWithAMessageMethodIsReturnedAsAFailure(t *testing.T) {
	for name, src := range map[string]string{
		"sum":   wskKindsParse + "effect fn f(b int) int | error {\n  if b == 0 { return Empty }\n  return BadDigit(\"x\")\n}\n",
		"bound": wskKindsParse + "effect fn f(b int) int | error {\n  e := Empty\n  if b == 0 { return e }\n  return b\n}\n",
		"struct": "type Bad struct { line int }\nfn (b Bad) message() string { return \"bad\" }\n" +
			"effect fn f(b int) int | error {\n  return Bad(1)\n}\n",
		"new type": "type Code int\nfn (c Code) message() string { return \"code\" }\n" +
			"effect fn f(b int) error {\n  return Code(3)\n}\n",
		"declared below": "effect fn f(b int) int | error {\n  return Empty\n}\ntype P struct { Empty }\nfn (e P) message() string { return \"e\" }\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
	meow := nyanKinds + "groom ParseError {\n  meow mew() string { bring \"parse\" }\n}\n" +
		"pounce meow f(b int) int | furball {\n  sniff (b == 0) { bring Empty }\n  bring 1\n}\n"
	if got := checkErrors(t, meow); got != "" {
		t.Errorf("meow: unexpected errors:\n%s", got)
	}
}

// A value of a type with no message() is not taken for a failure: that would
// make a typo fail silently. It stays a type error that says what to write.
func TestAValueWithoutAMessageMethodIsNotAFailure(t *testing.T) {
	for name, src := range map[string]string{
		"sum":    wskKinds + "effect fn f(b int) int | error {\n  return Empty\n}\n",
		"struct": "type Bad struct { line int }\neffect fn f(b int) int | error {\n  return Bad(1)\n}\n",
		"wrong signature": wskKinds + "fn (e ParseError) message(x int) string { return \"m\" }\n" +
			"effect fn f(b int) int | error {\n  return Empty\n}\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "Return type mismatch") || !strings.Contains(got, "err(...)") ||
			!strings.Contains(got, "message") {
			t.Errorf("%s: errors = %q, want a type error that points at err(...) and message()", name, got)
		}
	}
	got := checkErrors(t, nyanKinds+"pounce meow f(b int) int | furball {\n  bring Empty\n}\n")
	if !strings.Contains(got, "Return type mismatch") || !strings.Contains(got, "hiss(...)") || !strings.Contains(got, "mew()") {
		t.Errorf("meow: errors = %q", got)
	}
	// A function that returns no value on success says it plainly.
	got = wskErrs(t, wskKinds+"effect fn f(b int) error {\n  return Empty\n}\n")
	if !strings.Contains(got, "returns no value on success") || !strings.Contains(got, "err(...)") {
		t.Errorf("error alone: errors = %q", got)
	}
}

// Errors of any kind propagate with ?, whatever the other function fails with.
func TestAnyKindOfFailurePropagatesWithQuestion(t *testing.T) {
	src := wskKindsParse + `fn (e LookupError) message() string { return "not found" }
effect fn parse(s string) int | error {
  if s == "" { return Empty }
  return 1
}
effect fn look(s string) int | error {
  if s == "" { return NotFound }
  return 1
}
effect fn both(s string) int | error {
  a := parse(s)?
  b := look(s)?
  return a + b
}
`
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

// A kind of error written after the bar is refused, and error is what to write.
func TestAKindAfterTheBarIsRefusedAndErrorIsSuggested(t *testing.T) {
	for name, src := range map[string]string{
		"sum":      wskKinds + "effect fn f() int | ParseError {\n  return 1\n}\n",
		"struct":   "type Bad struct { line int }\neffect fn f() int | Bad {\n  return 1\n}\n",
		"new type": "type Code int\neffect fn f() int | Code {\n  return 1\n}\n",
		"in a type": wskKinds + "effect fn parse() int | error { return 1 }\n" +
			"f fn() int | ParseError := parse\n",
		"method": wskKinds + "type Box struct { n int }\nfn (b Box) get() int | ParseError { return 1 }\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "the right of | can only be error") || !strings.Contains(got, "| error") {
			t.Errorf("%s: errors = %q, want one that suggests | error", name, got)
		}
	}
	got := checkErrors(t, nyanKinds+"pounce meow f() int | ParseError {\n  bring 1\n}\n")
	if !strings.Contains(got, "can only be furball") || !strings.Contains(got, "| furball") {
		t.Errorf("meow: errors = %q", got)
	}
}

// A function of error alone succeeds when it reaches its end; a call of it as a
// statement needs ? or catch.
func TestAFunctionOfErrorAloneAndItsCalls(t *testing.T) {
	check := "effect fn check(x int) error {\n  if x < 0 { return err(\"negative\") }\n}\n"
	if got := wskErrs(t, check); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
	for name, src := range map[string]string{
		"top level": check + "check(5)\n",
		"function":  check + "effect fn run() error {\n  check(5)\n}\n",
		"untyped":   check + "effect fn run() {\n  check(5)\n}\n",
		"pipe":      check + "5 |> check\n",
		"after":     check + "check(5)\nprint(1)\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "check may fail, and its result is thrown away") ||
			!strings.Contains(got, "?") || !strings.Contains(got, "catch") {
			t.Errorf("%s: errors = %q, want one that names ? and catch", name, got)
		}
	}
	for name, src := range map[string]string{
		"question": check + "check(5)?\n",
		"catch":    check + "check(5) catch e { print(e) }\n",
		"default":  check + "check(5) catch 0\n",
		"piped":    check + "(5 |> check)?\n",
		"bound":    check + "r := check(5)\nr?\n",
		"function": check + "effect fn run() error {\n  check(5)?\n  check(6)?\n}\n",
		"returned": check + "effect fn run() error {\n  return check(5)\n}\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
	// What is left once it is handled is no value.
	got := wskErrs(t, check+"n := check(5)?\n")
	if !strings.Contains(got, "returns no value on success") {
		t.Errorf("errors = %q", got)
	}
	got = checkErrors(t, "pounce meow check(x int) furball {\n  sniff (x < 0) { bring hiss(\"negative\") }\n}\ncheck(5)\n")
	if !strings.Contains(got, "check may fail, and its result is thrown away") || !strings.Contains(got, "~>") {
		t.Errorf("meow: errors = %q", got)
	}
	if got := checkErrors(t, "pounce meow check(x int) furball {\n  sniff (x < 0) { bring hiss(\"negative\") }\n}\ncheck(5)?\n"); got != "" {
		t.Errorf("meow: unexpected errors:\n%s", got)
	}
}

// Code without a type is still checked where the callee is known to give a
// result; a value nothing is known about is left to the running program.
func TestUntypedCodeIsCheckedAgainstAKnownResult(t *testing.T) {
	for name, src := range map[string]string{
		"function": wskParse + "effect fn g(s string) {\n  print(parse(s) + 1)\n}\n",
		"lambda":   wskParse + "f := fn(s) { parse(s) + 1 }\n",
		"top":      wskParse + "print(parse(\"a\") * 2)\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "parse may fail") {
			t.Errorf("%s: errors = %q", name, got)
		}
	}
	// Nothing is known about g's result, so it is not checked.
	src := "g := fn(s) { print(s + 1) }\neffect fn h(f fn(string) int | error) int | error {\n  return f(\"a\")? + 1\n}\n"
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

// A lambda that passes a failure on with ? may fail, and so does one whose body
// is a result.
func TestALambdaThatPassesAFailureOnGivesAResult(t *testing.T) {
	src := wskParse + "f := fn(s string) { return parse(s)? + 1 }\nprint(f(\"a\") + 1)\n"
	if got := wskErrs(t, src); !strings.Contains(got, "f may fail") {
		t.Errorf("errors = %q, want f's call to be a result", got)
	}
	src = wskParse + "f := fn(s string) { parse(s) }\nprint(f(\"a\") catch 0)\n"
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

// A pure function may be declared to fail: a failure is a value.
func TestAPureFunctionMayFail(t *testing.T) {
	got := wskErrs(t, "effect fn f(x int) int | error {\n  return x\n}\n")
	if got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
	got = wskErrs(t, wskParse+"effect fn g(x int) int {\n  return parse(\"a\")? + x\n}\n")
	if got == "" {
		t.Error("a pure function that cannot fail used ?")
	}
}

// A failure is returned, so the function that returns it declares it. The
// statement form of err fails nothing and is refused (#258).
func TestFailingAStatementStillNeedsAFunctionThatMayFail(t *testing.T) {
	got := wskErrs(t, "effect fn f(b int) int {\n  if b == 0 { err(\"zero\") }\n  return b\n}\n")
	if !strings.Contains(got, "as a statement fails nothing") || !strings.Contains(got, "return err(") {
		t.Errorf("errors = %q, want one that points at return err(...)", got)
	}
	got = wskErrs(t, "effect fn f(b int) int {\n  return err(\"zero\")\n}\n")
	if !strings.Contains(got, "Function f declares return type int but calls err") {
		t.Errorf("errors = %q", got)
	}
	got = wskErrs(t, "effect fn f(b int) int | error {\n  if b == 0 { return err(\"zero\") }\n  return b\n}\n")
	if got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}
