package checker_test

import (
	"strings"
	"testing"
)

const nyanParse = "meow parse(s string) int | furball {\n  sniff (s == \"\") { hiss(\"empty\") }\n  bring len(s)\n}\n"

// A function type written with no result declares that the function cannot
// fail, so a function that may fail does not fit it (#239).
func TestAWrittenFunctionTypeWithNoResultCannotTakeAFunctionThatMayFail(t *testing.T) {
	bad := wskParse + "fn apply(f fn(string), s string) string {\n  f(s)\n  return \"x\"\n}\nprint(apply(parse, \"\"))\n"
	if got := wskErrs(t, bad); !strings.Contains(got, "may fail") {
		t.Errorf("errors = %q, want one saying the function may fail", got)
	}
	good := []string{
		wskParse + "fn apply(f fn(string) error, s string) string {\n  f(s) catch err { print(err) }\n  return \"x\"\n}\nprint(apply(parse, \"\"))\n",
		wskParse + "fn apply(f fn(string), s string) string {\n  f(s)\n  return \"x\"\n}\nprint(apply(fn(s) { print(s) }, \"\"))\n",
		"fn show(s string) { print(s) }\nfn apply(f fn(string), s string) string {\n  f(s)\n  return \"x\"\n}\nprint(apply(show, \"\"))\n",
	}
	for i, src := range good {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("good %d: unexpected errors:\n%s", i, got)
		}
	}
}

// A function that may fail, handed to a builtin, is called there, so the
// failure escapes the typed function that handed it over (#239).
func TestACallbackThatMayFailGivenToABuiltinIsAFailingCall(t *testing.T) {
	rejected := map[string]string{
		"function value": wskParse + "fn h() int {\n  xs := map([\"a\", \"\"], parse)\n  return len(xs)\n}\n",
		"lambda":         wskParse + "fn h() int {\n  xs := map([\"a\", \"\"], fn(s) { parse(s) })\n  return len(xs)\n}\n",
		"lambda fail":    "fn h() int {\n  xs := map([\"a\"], fn(s) { fail(\"no\") })\n  return len(xs)\n}\n",
		"piped":          wskParse + "fn h() int {\n  xs := [\"a\"] |> map(parse)\n  return len(xs)\n}\n",
	}
	for name, src := range rejected {
		if got := wskErrs(t, src); !strings.Contains(got, "may fail") {
			t.Errorf("%s: errors = %q, want one saying the failure is not declared", name, got)
		}
	}
	accepted := map[string]string{
		"declared":         wskParse + "fn h() int | error {\n  xs := map([\"a\", \"\"], parse)\n  return len(xs)\n}\n",
		"declared fn":      wskParse + "fn h() int | error {\n  xs := map([\"a\", \"\"], fn(s) { parse(s) })\n  return len(xs)\n}\n",
		"caught":           wskParse + "fn h() int {\n  xs := map([\"a\", \"\"], parse) catch []\n  return len(xs)\n}\n",
		"caught lambda":    wskParse + "fn h() int {\n  xs := map([\"a\", \"\"], fn(s) { parse(s) }) catch []\n  return len(xs)\n}\n",
		"handled inside":   wskParse + "fn h() int {\n  xs := map([\"a\", \"\"], fn(s) { parse(s) catch 0 })\n  return len(xs)\n}\n",
		"no result":        wskParse + "fn h() {\n  xs := map([\"a\", \"\"], parse)\n  print(xs)\n}\n",
		"top level":        wskParse + "print(map([\"a\", \"\"], parse) catch [])\n",
		"lambda elsewhere": wskParse + "fn h() int {\n  f := fn(s) { parse(s) }\n  return 1\n}\n",
	}
	for name, src := range accepted {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

func TestAMeowCallbackThatMayFailGivenToABuiltinIsAFailingCall(t *testing.T) {
	for name, src := range map[string]string{
		"function value": nyanParse + "meow h() int {\n  nyan xs = lick([\"a\", \"\"], parse)\n  bring len(xs)\n}\n",
		"lambda":         nyanParse + "meow h() int {\n  nyan xs = lick([\"a\", \"\"], paw(s) { parse(s) })\n  bring len(xs)\n}\n",
	} {
		if got := checkErrors(t, src); !strings.Contains(got, "may fail") {
			t.Errorf("%s: errors = %q", name, got)
		}
	}
	ok := nyanParse + "meow h() int | furball {\n  nyan xs = lick([\"a\", \"\"], paw(s) { parse(s) })\n  bring len(xs)\n}\n"
	if got := checkErrors(t, ok); got != "" {
		t.Errorf("unexpected errors: %s", got)
	}
}

// A call of a function that returns no value is no value in a list or basket
// literal, or as a condition (#239).
func TestACallThatReturnsNoValueIsNotAValueInALiteralOrACondition(t *testing.T) {
	for name, src := range map[string]string{
		"list":          wskValidate + "fn f(x int) int | error {\n  xs := [validate(x)]\n  return 1\n}\n",
		"dict":          wskValidate + "fn f(x int) int | error {\n  d := {\"a\": validate(x)}\n  return 1\n}\n",
		"if":            wskValidate + "fn f(x int) int | error {\n  if validate(x) { print(1) }\n  return 1\n}\n",
		"while":         wskValidate + "fn f(x int) int | error {\n  for validate(x) { print(1) }\n  return 1\n}\n",
		"list top":      wskValidate + "xs := [validate(1)]\n",
		"function type": "fn f(g fn(int) error) int | error {\n  if g(1) { print(1) }\n  return 1\n}\n",
	} {
		if got := wskErrs(t, src); !strings.Contains(got, "returns no value") {
			t.Errorf("%s: errors = %q, want one saying the function returns no value", name, got)
		}
	}
}
