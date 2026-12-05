package checker_test

import (
	"strings"
	"testing"
)

// Programs for the results that reach a slot nothing declared a type for:
// they have to be handled before they are used, wherever they are.
const rvPre = "effect fn f() int | error { return 1 }\n" +
	"effect fn bad() int | error {\n  return err(\"boom\")\n}\n" +
	"effect fn sb() string | error { return err(\"x\") }\n" +
	"effect fn takes(x int) int { return x }\n"

func wantErr(t *testing.T, name, src string, wants ...string) {
	t.Helper()
	got := wskErrs(t, src)
	if got == "" {
		t.Errorf("%s: no error, want one containing %q\n%s", name, wants, src)
		return
	}
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("%s: errors = %q, want %q in it", name, got, w)
		}
	}
}

func wantClean(t *testing.T, name, src string) {
	t.Helper()
	if got := wskErrs(t, src); got != "" {
		t.Errorf("%s: unexpected errors:\n%s", name, got)
	}
}

// A fallback or a handler that is itself a result makes the whole catch that
// result: it has to be handled again.
func TestACatchWhoseFallbackMayFailIsAResult(t *testing.T) {
	for name, src := range map[string]string{
		"fallback": rvPre + "effect fn k() int { return bad() catch bad() }\n",
		"handler":  rvPre + "effect fn k() int { return bad() catch e { bad() } }\n",
	} {
		wantErr(t, name, src, "may fail", "fallback")
	}
	for name, src := range map[string]string{
		"handled again":   rvPre + "effect fn k() int { return (bad() catch bad()) catch 0 }\n",
		"passed on":       rvPre + "effect fn k() int | error { return bad() catch bad() }\n",
		"question":        rvPre + "effect fn k() int | error { return (bad() catch e { bad() })? }\n",
		"plain fallback":  rvPre + "effect fn k() int { return bad() catch 0 }\n",
		"plain handler":   rvPre + "effect fn k() int { return bad() catch e { 1 } }\n",
		"both succeed":    rvPre + "effect fn k() int { return f() catch 0 }\n",
		"handler handled": rvPre + "effect fn k() int { return bad() catch e { bad() catch 0 } }\n",
	} {
		wantClean(t, name, src)
	}
}

// A builtin takes a value, not a result, except where it exists to look at
// whatever it is given.
func TestABuiltinIsNotGivenAResult(t *testing.T) {
	for name, src := range map[string]string{
		"len":         rvPre + "effect fn k() int { return len(sb()) }\n",
		"upper":       rvPre + "effect fn k() string { return upper(sb()) }\n",
		"string":      rvPre + "effect fn k() string { return string(f()) }\n",
		"piped":       rvPre + "effect fn k() string { return sb() |> upper }\n",
		"piped call":  rvPre + "effect fn k() string { return sb() |> upper() }\n",
		"nested call": rvPre + "effect fn k() int { return len(trim(sb())) }\n",
	} {
		wantErr(t, name, src, "may fail", "?", "catch")
	}
	for name, src := range map[string]string{
		"print":      rvPre + "print(sb())\n",
		"handled":    rvPre + "effect fn k() int { return len(sb() catch \"\") }\n",
		"passed on":  rvPre + "effect fn k() int | error { return len(sb()?) }\n",
		"assert_eq":  rvPre + "effect fn test_k() {\n  assert_eq(f(), 1)\n}\n",
		"a function": rvPre + "effect fn k() int { return len(\"a\") }\nprint(map([\"a\"], upper))\n",
	} {
		wantClean(t, name, src)
	}
}

// map given a function that may fail gives a list of results; the other
// builtins that call a function refuse one that may fail.
func TestACallbackThatMayFail(t *testing.T) {
	for name, src := range map[string]string{
		"filter":          rvPre + "effect fn k() int {\n  xs := filter([1, 2], fn(x int) { bad() })\n  return 1\n}\n",
		"filter by name":  rvPre + "effect fn p(x int) bool | error { return err(\"x\") }\neffect fn k() int {\n  xs := filter([1, 2], p)\n  return 1\n}\n",
		"fold":            rvPre + "effect fn add(a int, b int) int | error { return a + b }\neffect fn k() int {\n  return fold([1, 2], 0, add) catch 0\n}\n",
		"filter lambda ?": rvPre + "effect fn k() int {\n  xs := filter([1, 2], fn(x int) { bad()? })\n  return 1\n}\n",
	} {
		wantErr(t, name, src, "may fail", "inside the function")
	}
	// map yields results, which have to be handled.
	for name, src := range map[string]string{
		"lambda":  rvPre + "effect fn k() int {\n  xs := map([1, 2], fn(x int) { bad() })\n  return xs[0] + 1\n}\n",
		"by name": rvPre + "effect fn two(x int) int | error { return err(\"x\") }\neffect fn k() int {\n  xs := map([1, 2], two)\n  return xs[0] + 1\n}\n",
	} {
		wantErr(t, name, src, "may fail", "?")
	}
	for name, src := range map[string]string{
		"map, handled":   rvPre + "effect fn k() int {\n  xs := map([1, 2], fn(x int) { bad() })\n  return xs[0] catch 0\n}\n",
		"map, passed":    rvPre + "effect fn k() int | error {\n  xs := map([1, 2], fn(x int) { bad() })\n  return xs[0]?\n}\n",
		"handled inside": rvPre + "effect fn k() int {\n  xs := filter([1, 2], fn(x int) { (bad() catch 0) > 0 })\n  return len(xs)\n}\n",
	} {
		wantClean(t, name, src)
	}
}

// A bare name on the right of a pipe is checked against the function it names,
// as the call form is.
func TestABareNameAfterAPipeTakesTheLeftAsItsFirstArgument(t *testing.T) {
	wantErr(t, "result", rvPre+"effect fn k() int { return bad() |> takes }\n", "may fail", "?")
	wantErr(t, "wrong type", rvPre+"effect fn k() int { return \"a\" |> takes }\n", "expected int")
	wantClean(t, "fits", rvPre+"effect fn k() int { return 5 |> takes }\n")
	wantClean(t, "handled", rvPre+"effect fn k() int { return (bad() catch 0) |> takes }\n")
	wantClean(t, "passed on", rvPre+"effect fn k() int | error { return bad()? |> takes }\n")
}

// A list that mixes results and values is a list of results; one that mixes
// results with something that cannot be one is refused; a basket holds values.
func TestAListOfResultsIsAListOfResults(t *testing.T) {
	wantErr(t, "list", rvPre+"effect fn k() int {\n  xs := [bad(), 2]\n  return xs[0] + 1\n}\n", "may fail")
	wantClean(t, "list handled", rvPre+"effect fn k() int {\n  xs := [bad(), 2]\n  return xs[0] catch 0\n}\n")
	wantClean(t, "all results", rvPre+"effect fn k() int {\n  xs := [bad(), f()]\n  return xs[1] catch 0\n}\n")
	wantErr(t, "unfit", rvPre+"xs := [bad(), \"a\"]\n", "list", "result")
	wantErr(t, "basket", rvPre+"d := {\"a\": bad()}\n", "bad may fail", "?")
	wantClean(t, "basket handled", rvPre+"d := {\"a\": bad() catch 0}\n")
}

// ? needs something that can fail.
func TestQuestionOnAValueThatCannotFail(t *testing.T) {
	for name, src := range map[string]string{
		"literal":  rvPre + "effect fn k() int | error { return 5? }\n",
		"param":    rvPre + "effect fn k(q int) int | error { return q? }\n",
		"twice":    rvPre + "effect fn k() int | error { return f()?? }\n",
		"function": rvPre + "effect fn k() int | error { return takes(1)? }\n",
	} {
		wantErr(t, name, src, "cannot fail, so there is nothing to pass on")
	}
	wantClean(t, "unknown", rvPre+"g := fn(x) { x? }\nprint(g(1) catch 0)\n")
	wantClean(t, "result", rvPre+"effect fn k() int | error { return f()? }\n")
}

func TestTheOtherMessagesNameTheFix(t *testing.T) {
	wantErr(t, "match", rvPre+"effect fn k() int | error {\n  return match 1 { 1 => f(), _ => 2 }\n}\n", "inconsistent", "?")
}

// What an untyped function may do is decided from what its names resolve to:
// a name a program binds is not the builtin or the function of the same name.
func TestInferredFailureFollowsWhatNamesResolveTo(t *testing.T) {
	for name, src := range map[string]string{
		"param err":       "effect fn g(err fn(string) string) { print(err(\"a\")) }\ng(fn(s string) { s })\n",
		"local err":       "effect fn g() {\n  err := fn(s string) { s }\n  print(err(\"a\"))\n}\ng()\n",
		"declared err":    "effect fn err(x string) string { return x + \"!\" }\neffect fn g() { print(err(\"a\")) }\ng()\n",
		"param fail":      "effect fn g(fail fn(string) string) { print(fail(\"a\")) }\ng(fn(s string) { s })\n",
		"local bad":       rvPre + "effect fn g() {\n  bad := fn() { 1 }\n  bad()\n}\ng()\n",
		"param bad":       rvPre + "effect fn g(bad fn() int) { bad() }\ng(fn() { 1 })\n",
		"a lambda's ?":    rvPre + "effect fn g() { print(map([1], fn(x int) { bad()? })) }\ng()\n",
		"nested function": rvPre + "effect fn g() {\n  effect fn inner() { bad()? }\n  print(1)\n}\ng()\n",
	} {
		wantClean(t, name, src)
	}
	// The builtin and the function are still what they are where nothing took them.
	wantErr(t, "builtin", rvPre+"effect fn g() { err(\"x\") }\ng()\n", "g may fail")
	wantErr(t, "function", rvPre+"effect fn g() { bad()? }\ng()\n", "g may fail")
}

// A trailing call is a statement: a result it gives is thrown away, and that is
// the one mistake, reported once and not again in whatever calls the function.
func TestATrailingCallIsNotAReturnAndOneMistakeIsReportedOnce(t *testing.T) {
	got := wskErrs(t, rvPre+"effect fn g() {\n  print(\"x\")\n  bad()\n}\neffect fn k() int {\n  g()\n  return 1\n}\n")
	if strings.Count(got, "\n") != 1 || !strings.Contains(got, "bad may fail, and its result is thrown away") {
		t.Errorf("errors = %q, want only the discarded bad()", got)
	}
	got = wskErrs(t, rvPre+"effect fn g() error {\n  bad()?\n}\neffect fn k() {\n  g()\n}\neffect fn m() int {\n  k()\n  return 1\n}\n")
	if strings.Count(got, "\n") != 1 || !strings.Contains(got, "g may fail, and its result is thrown away") {
		t.Errorf("errors = %q, want only the discarded g() in k", got)
	}
	got = wskErrs(t, "effect fn g() { 5? }\neffect fn k() int {\n  g()\n  return 1\n}\n")
	if strings.Count(got, "\n") != 1 || !strings.Contains(got, "cannot fail") {
		t.Errorf("errors = %q, want only the ? that cannot fail", got)
	}
}

// A function of `error` alone returns nothing: reaching its end succeeds, and
// its last expression is not a value to return.
func TestTheLastExpressionOfANoValueFunctionIsNotReturned(t *testing.T) {
	wantClean(t, "question", rvPre+"effect fn g() error {\n  bad()?\n}\n")
	wantClean(t, "two statements", rvPre+"effect fn g() error {\n  print(1)\n  bad()?\n}\n")
	wantClean(t, "handled", rvPre+"effect fn g() error {\n  bad() catch e { print(e) }\n}\n")
	wantErr(t, "discarded", rvPre+"effect fn g() error {\n  bad()\n}\n", "bad may fail, and its result is thrown away")
}

// A message is said once: not by the note on the argument and again by a hint.
func TestAnArgumentErrorHintsOnce(t *testing.T) {
	for name, src := range map[string]string{
		"call": rvPre + "effect fn k() int { return takes(f()) }\n",
		"pipe": rvPre + "effect fn k() int { return f() |> takes }\n",
	} {
		got := wskErrs(t, src)
		if strings.Count(got, "add ?") != 1 {
			t.Errorf("%s: errors = %q, want the hint once", name, got)
		}
	}
	got := wskErrs(t, rvPre+"effect fn k() int {\n  n := int(sb()) catch 0\n  return n\n}\n")
	if strings.Count(got, "\n") != 1 {
		t.Errorf("errors = %q, want one error for the one mistake", got)
	}
}

func TestTheSameInMeow(t *testing.T) {
	pre := "pounce meow bad() int | furball {\n  bring hiss(\"boom\")\n}\npounce meow takes(x int) int {\n  bring x\n}\n"
	for name, src := range map[string]string{
		"catch fallback": pre + "pounce meow k() int {\n  bring bad() ~> bad()\n}\n",
		"builtin":        pre + "pounce meow k() int {\n  bring len(bad())\n}\n",
		"lick":           pre + "pounce meow k() int {\n  nyan xs = lick([1], paw(x int) { bad() })\n  bring xs[0] + 1\n}\n",
		"picky":          pre + "pounce meow k() int {\n  nyan xs = picky([1], paw(x int) { bad() })\n  bring 1\n}\n",
		"pipe":           pre + "pounce meow k() int {\n  bring bad() |=| takes\n}\n",
		"list":           pre + "pounce meow k() int {\n  nyan xs = [bad(), 2]\n  bring xs[0] + 1\n}\n",
		"basket":         pre + "nyan d = {\"a\": bad()}\n",
		"question":       pre + "pounce meow k() int | furball {\n  bring 5?\n}\n",
		"untyped":        pre + "pounce meow g() {\n  bad()?\n}\npounce meow k() int {\n  g()\n  bring 1\n}\n",
	} {
		if got := checkErrors(t, src); got == "" {
			t.Errorf("%s: no error\n%s", name, src)
		}
	}
	for name, src := range map[string]string{
		"lick handled": pre + "pounce meow k() int {\n  nyan xs = lick([1], paw(x int) { bad() })\n  bring xs[0] ~> 0\n}\n",
		"pipe passed":  pre + "pounce meow k() int | furball {\n  bring bad()? |=| takes\n}\n",
		"stage ?":      pre + "pounce meow safe(x int) int | furball {\n  bring x\n}\npounce meow k() int | furball {\n  bring 5 |=| safe?\n}\n",
	} {
		if got := checkErrors(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

// A function with no declared type that passes a failure on, makes one or
// returns one may fail, and so are its calls results.
func TestAFunctionWithNoTypeThatMayFailGivesResults(t *testing.T) {
	for name, src := range map[string]string{
		"question": rvPre + "effect fn g() { bad()? }\neffect fn k() int {\n  g()\n  return 1\n}\n",
		"err":      rvPre + "effect fn g() { err(\"x\") }\neffect fn k() int {\n  g()\n  return 1\n}\n",
		"result":   rvPre + "effect fn g() { bad() }\neffect fn k() int {\n  g()\n  return 1\n}\n",
		"chain":    rvPre + "effect fn g() { bad()? }\neffect fn h() { g() }\neffect fn k() int {\n  h()\n  return 1\n}\n",
		"used":     rvPre + "effect fn g() { bad()? }\neffect fn k() int { return g() + 1 }\n",
	} {
		wantErr(t, name, src, "may fail")
	}
	wantClean(t, "handled", rvPre+"effect fn g() { bad()? }\neffect fn k() int {\n  g() catch 0\n  return 1\n}\n")
	wantClean(t, "passed on", rvPre+"effect fn g() { bad()? }\neffect fn k() int | error {\n  g()?\n  return 1\n}\n")
	wantClean(t, "plain", rvPre+"effect fn g() { print(1) }\neffect fn k() int {\n  g()\n  return 1\n}\n")
	wantClean(t, "lambda inside", rvPre+"effect fn g() { print(map([1], fn(x int) { bad()? })) }\neffect fn k() int {\n  g()\n  return 1\n}\n")
}

// A lambda that returns a failure may fail, so the builtins that refuse a
// callback that may fail refuse it (#260 review).
func TestALambdaThatReturnsAFailureMayFail(t *testing.T) {
	wantErr(t, "return err", "xs := filter([1, 2], fn(x int) { return err(\"x\") })\nprint(xs)\n", "may fail")
	wantClean(t, "handled inside", "xs := filter([1, 2], fn(x int) { return x > 1 })\nprint(xs)\n")
}
