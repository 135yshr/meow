package checker_test

import (
	"strings"
	"testing"
)

// The forms #253 retired are compile errors that name what replaces them, in
// the words of the dialect being written (#258).

const rmWskParse = "effect fn parse(s string) int | error {\n  if s == \"\" { return err(\"empty\") }\n  return 1\n}\n"
const rmNyanParse = "pounce meow parse(s string) int | furball {\n  sniff (s == \"\") { bring hiss(\"empty\") }\n  bring 1\n}\n"

func TestWhiskerFailIsGoneAndPointsAtReturnErr(t *testing.T) {
	for name, src := range map[string]string{
		"a statement": "effect fn f(x int) int | error {\n  if x < 0 { fail(\"negative\") }\n  return x\n}\n",
		"a return":    "effect fn f(x int) int | error {\n  return fail(\"negative\")\n}\n",
		"top level":   "fail(\"negative\")\n",
		"a binding":   "e := fail(\"negative\")\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "fail is gone") || !strings.Contains(got, "return err(") {
			t.Errorf("%s: errors = %q, want fail refused with return err(...)", name, got)
		}
		if strings.Contains(got, "bring") || strings.Contains(got, "hiss") {
			t.Errorf("%s: errors = %q, want it in Whisker's words", name, got)
		}
	}
}

func TestAProgramMayDefineItsOwnFail(t *testing.T) {
	src := "effect fn fail(msg string) string {\n  return \"failed: \" + msg\n}\nprint(fail(\"x\"))\n"
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
	// And in meow, where fail, try and is_error never meant anything.
	for _, name := range []string{"fail", "try", "is_error"} {
		src := "meow " + name + "(msg string) string {\n  bring msg\n}\nnya(" + name + "(\"x\"))\n"
		if got := checkErrors(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
	// A binding named fail is also its own.
	if got := wskErrs(t, "fail := 3\nprint(fail + 1)\n"); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

func TestTryAndIsErrorAreGoneInWhisker(t *testing.T) {
	for name, src := range map[string]string{
		"try":      rmWskParse + "r := try(fn() { parse(\"\") })\n",
		"try name": rmWskParse + "r := try(parse)\n",
		"is_error": rmWskParse + "r := parse(\"\")\nprint(is_error(r))\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, name[:3]) || !strings.Contains(got, "is gone") || !strings.Contains(got, "catch") {
			t.Errorf("%s: errors = %q, want it gone and pointing at catch", name, got)
		}
		if strings.Contains(got, "~>") {
			t.Errorf("%s: errors = %q, want Whisker's words", name, got)
		}
	}
}

func TestGagAndIsFurballAreGoneInMeow(t *testing.T) {
	for name, src := range map[string]string{
		"gag":        rmNyanParse + "nyan r = gag(paw() { parse(\"\")? })\n",
		"gag name":   rmNyanParse + "nyan r = gag(parse)\n",
		"is_furball": rmNyanParse + "nyan r = parse(\"\")\nnya(is_furball(r))\n",
	} {
		got := checkErrors(t, src)
		if !strings.Contains(got, name[:3]) || !strings.Contains(got, "is gone") || !strings.Contains(got, "~>") {
			t.Errorf("%s: errors = %q, want it gone and pointing at ~>", name, got)
		}
	}
}

func TestGagAndIsFurballAreOrdinaryNamesInWhisker(t *testing.T) {
	src := "effect fn gag(x int) int { return x }\neffect fn is_furball(x int) bool { return true }\nprint(gag(1))\nprint(is_furball(1))\n"
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

func TestTheFailureBuiltinAsAStatementPointsAtReturn(t *testing.T) {
	for name, src := range map[string]string{
		"in a function": "effect fn f(x int) int | error {\n  err(\"bad\")\n  return x\n}\n",
		"in an if":      "effect fn f(x int) int | error {\n  if x < 0 {\n    err(\"negative \" + string(x))\n  }\n  return x\n}\n",
		"untyped":       "effect fn f(x int) {\n  print(x)\n  err(\"bad\")\n}\n",
		"piped":         "effect fn f(x int) int | error {\n  \"bad\" |> err()\n  return x\n}\n",
	} {
		got := wskErrs(t, src)
		if !strings.Contains(got, "return err(") {
			t.Errorf("%s: errors = %q, want it to say write return err(...)", name, got)
		}
		if strings.Contains(got, "bring") || strings.Contains(got, "hiss") {
			t.Errorf("%s: errors = %q, want Whisker's words", name, got)
		}
	}
	got := wskErrs(t, "effect fn f(x int) int | error {\n  err(\"bad\")\n  return x\n}\n")
	if !strings.Contains(got, `return err("bad")`) {
		t.Errorf("errors = %q, want the argument carried into the advice", got)
	}

	for name, src := range map[string]string{
		"in a function": "pounce meow f(x int) int | furball {\n  hiss(\"bad\")\n  bring x\n}\n",
		"in an if":      "pounce meow f(x int) int | furball {\n  sniff (x < 0) {\n    hiss(\"negative\")\n  }\n  bring x\n}\n",
	} {
		got := checkErrors(t, src)
		if !strings.Contains(got, `bring hiss(`) {
			t.Errorf("%s: errors = %q, want it to say write bring hiss(...)", name, got)
		}
	}
	if got := checkErrors(t, "pounce meow f(x int) int | furball {\n  hiss(\"bad\")\n  bring x\n}\n"); !strings.Contains(got, `bring hiss("bad")`) {
		t.Errorf("errors = %q, want the argument carried into the advice", got)
	}
}

// The failure builtin stays as a value.
func TestTheFailureBuiltinAsAValueIsStillAllowed(t *testing.T) {
	for name, src := range map[string]string{
		"returned":     "effect fn f(x int) int | error {\n  if x < 0 { return err(\"negative\") }\n  return x\n}\n",
		"bound":        "e := err(\"x\")\nprint(e)\n",
		"in a list":    "xs := [err(\"a\"), err(\"b\")]\nprint(len(xs))\n",
		"an argument":  "effect fn show(e error) string { return \"x\" }\nprint(show(err(\"a\")))\n",
		"a handler":    rmWskParse + "effect fn g(s string) int | error {\n  return parse(s) catch e { err(\"again\") }\n}\n",
		"a lambda":     "f := fn() { err(\"later\") }\nprint(len([f]))\n",
		"a handler if": rmWskParse + "effect fn g(s string) int | error {\n  return parse(s) catch e {\n    print(e)\n    err(\"again\")\n  }\n}\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
	for name, src := range map[string]string{
		"returned":  "pounce meow f(x int) int | furball {\n  sniff (x < 0) { bring hiss(\"negative\") }\n  bring x\n}\n",
		"bound":     "nyan e = hiss(\"x\")\nnya(e)\n",
		"a handler": rmNyanParse + "pounce meow g(s string) int | furball {\n  bring parse(s) ~> e { hiss(\"again\") }\n}\n",
	} {
		if got := checkErrors(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

// A statement in a function inside a handler is the function's own.
func TestAStatementFailureInsideAHandlerBlockIsRefused(t *testing.T) {
	src := rmWskParse + "effect fn g(s string) int | error {\n  return parse(s) catch e {\n    err(\"first\")\n    0\n  }\n}\n"
	got := wskErrs(t, src)
	if !strings.Contains(got, "return err(") {
		t.Errorf("errors = %q, want the statement refused", got)
	}
}

// At the top of the program there is no function to return from, so the advice
// is not to write return or bring there.
func TestTheFailureBuiltinAtTheTopSaysWhatToDoThere(t *testing.T) {
	got := wskErrs(t, "err(\"bad\")\n")
	if !strings.Contains(got, "fails nothing") || strings.Contains(got, "write `return") || !strings.Contains(got, "catch") {
		t.Errorf("whisker: errors = %q", got)
	}
	got = checkErrors(t, "hiss(\"bad\")\n")
	if !strings.Contains(got, "fails nothing") || strings.Contains(got, "write `bring") || !strings.Contains(got, "~>") {
		t.Errorf("meow: errors = %q", got)
	}
}
