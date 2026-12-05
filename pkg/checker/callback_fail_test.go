package checker_test

import (
	"strings"
	"testing"
)

const nyanParse = "meow parse(s string) int | furball {\n  sniff (s == \"\") { bring hiss(\"empty\") }\n  bring len(s)\n}\n"

// A function type written with no result declares that the function cannot
// fail, so a function that may fail does not fit it (#239).
func TestAWrittenFunctionTypeWithNoResultCannotTakeAFunctionThatMayFail(t *testing.T) {
	bad := wskParse + "fn apply(f fn(string), s string) string {\n  f(s)\n  return \"x\"\n}\nprint(apply(parse, \"\"))\n"
	if got := wskErrs(t, bad); !strings.Contains(got, "may fail") {
		t.Errorf("errors = %q, want one saying the function may fail", got)
	}
	good := []string{
		wskParse + "fn apply(f fn(string) error, s string) string {\n  f(s) catch err { print(err) }\n  return \"x\"\n}\nprint(apply(fn(s string) { return err(\"x\") }, \"\"))\n",
		wskParse + "fn apply(f fn(string), s string) string {\n  f(s)\n  return \"x\"\n}\nprint(apply(fn(s) { print(s) }, \"\"))\n",
		"fn show(s string) { print(s) }\nfn apply(f fn(string), s string) string {\n  f(s)\n  return \"x\"\n}\nprint(apply(show, \"\"))\n",
	}
	for i, src := range good {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("good %d: unexpected errors:\n%s", i, got)
		}
	}
}

// A function that may fail, handed to a builtin, is a value there: it is the
// builtin that calls it, and what it gives is the builtin's to deal with, so
// handing it over is not a failing call written here.
func TestAFunctionThatMayFailGivenToABuiltinIsJustAValue(t *testing.T) {
	for name, src := range map[string]string{
		"function value": wskParse + "fn h() int {\n  xs := map([\"a\", \"\"], parse)\n  return len(xs)\n}\n",
		"lambda":         wskParse + "fn h() int {\n  xs := map([\"a\", \"\"], fn(s) { parse(s) })\n  return len(xs)\n}\n",
		"passed on":      wskParse + "fn h() int | error {\n  xs := map([\"a\", \"\"], fn(s) { parse(s)? })\n  return len(xs)\n}\n",
		"caught":         wskParse + "fn h() int {\n  xs := map([\"a\", \"\"], parse) catch []\n  return len(xs)\n}\n",
		"handled inside": wskParse + "fn h() int {\n  xs := map([\"a\", \"\"], fn(s) { parse(s) catch 0 })\n  return len(xs)\n}\n",
		"piped":          wskParse + "fn h() int {\n  xs := [\"a\"] |> map(parse)\n  return len(xs)\n}\n",
		"top level":      wskParse + "print(map([\"a\", \"\"], parse) catch [])\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
	// What the lambda does with a result is checked as anywhere.
	got := wskErrs(t, wskParse+"fn h() int {\n  xs := map([\"a\"], fn(s) { parse(s) + 1 })\n  return len(xs)\n}\n")
	if !strings.Contains(got, "parse may fail") {
		t.Errorf("errors = %q", got)
	}
	if got := checkErrors(t, nyanParse+"meow h() int {\n  nyan xs = lick([\"a\", \"\"], paw(s) { parse(s) })\n  bring len(xs)\n}\n"); got != "" {
		t.Errorf("meow: unexpected errors: %s", got)
	}
}

// A result with no value is a result like any other in a literal; it is a
// condition that has to be handled first.
func TestAResultThatReturnsNoValueAsAConditionIsRefused(t *testing.T) {
	for name, src := range map[string]string{
		"if":            wskValidate + "fn f(x int) int | error {\n  if validate(x) { print(1) }\n  return 1\n}\n",
		"while":         wskValidate + "fn f(x int) int | error {\n  for validate(x) { print(1) }\n  return 1\n}\n",
		"function type": "fn f(g fn(int) error) int | error {\n  if g(1) { print(1) }\n  return 1\n}\n",
	} {
		if got := wskErrs(t, src); !strings.Contains(got, "may fail") || !strings.Contains(got, "?") {
			t.Errorf("%s: errors = %q, want one that names ? and catch", name, got)
		}
	}
}
