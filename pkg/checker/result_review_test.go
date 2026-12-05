package checker_test

import (
	"strings"
	"testing"
)

// Programs for the results that reach a slot nothing declared a type for:
// they have to be handled before they are used, wherever they are.
const rvPre = "fn f() int | error { return 1 }\n" +
	"fn bad() int | error {\n  return err(\"boom\")\n}\n" +
	"fn sb() string | error { return err(\"x\") }\n" +
	"fn takes(x int) int { return x }\n"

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
		"fallback": rvPre + "fn k() int { return bad() catch bad() }\n",
		"handler":  rvPre + "fn k() int { return bad() catch e { bad() } }\n",
	} {
		wantErr(t, name, src, "may fail", "fallback")
	}
	for name, src := range map[string]string{
		"handled again":   rvPre + "fn k() int { return (bad() catch bad()) catch 0 }\n",
		"passed on":       rvPre + "fn k() int | error { return bad() catch bad() }\n",
		"question":        rvPre + "fn k() int | error { return (bad() catch e { bad() })? }\n",
		"plain fallback":  rvPre + "fn k() int { return bad() catch 0 }\n",
		"plain handler":   rvPre + "fn k() int { return bad() catch e { 1 } }\n",
		"both succeed":    rvPre + "fn k() int { return f() catch 0 }\n",
		"handler handled": rvPre + "fn k() int { return bad() catch e { bad() catch 0 } }\n",
	} {
		wantClean(t, name, src)
	}
}

// A builtin takes a value, not a result, except where it exists to look at
// whatever it is given.
func TestABuiltinIsNotGivenAResult(t *testing.T) {
	for name, src := range map[string]string{
		"len":         rvPre + "fn k() int { return len(sb()) }\n",
		"upper":       rvPre + "fn k() string { return upper(sb()) }\n",
		"string":      rvPre + "fn k() string { return string(f()) }\n",
		"piped":       rvPre + "fn k() string { return sb() |> upper }\n",
		"piped call":  rvPre + "fn k() string { return sb() |> upper() }\n",
		"nested call": rvPre + "fn k() int { return len(trim(sb())) }\n",
	} {
		wantErr(t, name, src, "may fail", "?", "catch")
	}
	for name, src := range map[string]string{
		"print":      rvPre + "print(sb())\n",
		"handled":    rvPre + "fn k() int { return len(sb() catch \"\") }\n",
		"passed on":  rvPre + "fn k() int | error { return len(sb()?) }\n",
		"assert_eq":  rvPre + "fn test_k() {\n  assert_eq(f(), 1)\n}\n",
		"a function": rvPre + "fn k() int { return len(\"a\") }\nprint(map([\"a\"], upper))\n",
	} {
		wantClean(t, name, src)
	}
}

// map given a function that may fail gives a list of results; the other
// builtins that call a function refuse one that may fail.
func TestACallbackThatMayFail(t *testing.T) {
	for name, src := range map[string]string{
		"filter":          rvPre + "fn k() int {\n  xs := filter([1, 2], fn(x int) { bad() })\n  return 1\n}\n",
		"filter by name":  rvPre + "fn p(x int) bool | error { return err(\"x\") }\nfn k() int {\n  xs := filter([1, 2], p)\n  return 1\n}\n",
		"reduce":          rvPre + "fn add(a int, b int) int | error { return a + b }\nfn k() int {\n  return reduce([1, 2], 0, add) catch 0\n}\n",
		"filter lambda ?": rvPre + "fn k() int {\n  xs := filter([1, 2], fn(x int) { bad()? })\n  return 1\n}\n",
	} {
		wantErr(t, name, src, "may fail", "inside the function")
	}
	// map yields results, which have to be handled.
	for name, src := range map[string]string{
		"lambda":  rvPre + "fn k() int {\n  xs := map([1, 2], fn(x int) { bad() })\n  return xs[0] + 1\n}\n",
		"by name": rvPre + "fn two(x int) int | error { return err(\"x\") }\nfn k() int {\n  xs := map([1, 2], two)\n  return xs[0] + 1\n}\n",
	} {
		wantErr(t, name, src, "may fail", "?")
	}
	for name, src := range map[string]string{
		"map, handled":   rvPre + "fn k() int {\n  xs := map([1, 2], fn(x int) { bad() })\n  return xs[0] catch 0\n}\n",
		"map, passed":    rvPre + "fn k() int | error {\n  xs := map([1, 2], fn(x int) { bad() })\n  return xs[0]?\n}\n",
		"handled inside": rvPre + "fn k() int {\n  xs := filter([1, 2], fn(x int) { (bad() catch 0) > 0 })\n  return len(xs)\n}\n",
	} {
		wantClean(t, name, src)
	}
}

// A bare name on the right of a pipe is checked against the function it names,
// as the call form is.
func TestABareNameAfterAPipeTakesTheLeftAsItsFirstArgument(t *testing.T) {
	wantErr(t, "result", rvPre+"fn k() int { return bad() |> takes }\n", "may fail", "?")
	wantErr(t, "wrong type", rvPre+"fn k() int { return \"a\" |> takes }\n", "expected int")
	wantClean(t, "fits", rvPre+"fn k() int { return 5 |> takes }\n")
	wantClean(t, "handled", rvPre+"fn k() int { return (bad() catch 0) |> takes }\n")
	wantClean(t, "passed on", rvPre+"fn k() int | error { return bad()? |> takes }\n")
}

// A list that mixes results and values is a list of results; one that mixes
// results with something that cannot be one is refused; a basket holds values.
func TestAListOfResultsIsAListOfResults(t *testing.T) {
	wantErr(t, "list", rvPre+"fn k() int {\n  xs := [bad(), 2]\n  return xs[0] + 1\n}\n", "may fail")
	wantClean(t, "list handled", rvPre+"fn k() int {\n  xs := [bad(), 2]\n  return xs[0] catch 0\n}\n")
	wantClean(t, "all results", rvPre+"fn k() int {\n  xs := [bad(), f()]\n  return xs[1] catch 0\n}\n")
	wantErr(t, "unfit", rvPre+"xs := [bad(), \"a\"]\n", "list", "result")
	wantErr(t, "basket", rvPre+"d := {\"a\": bad()}\n", "bad may fail", "?")
	wantClean(t, "basket handled", rvPre+"d := {\"a\": bad() catch 0}\n")
}

// ? needs something that can fail.
func TestQuestionOnAValueThatCannotFail(t *testing.T) {
	for name, src := range map[string]string{
		"literal":  rvPre + "fn k() int | error { return 5? }\n",
		"param":    rvPre + "fn k(q int) int | error { return q? }\n",
		"twice":    rvPre + "fn k() int | error { return f()?? }\n",
		"function": rvPre + "fn k() int | error { return takes(1)? }\n",
	} {
		wantErr(t, name, src, "cannot fail, so there is nothing to pass on")
	}
	wantClean(t, "unknown", rvPre+"g := fn(x) { x? }\nprint(g(1) catch 0)\n")
	wantClean(t, "result", rvPre+"fn k() int | error { return f()? }\n")
}

func TestTheOtherMessagesNameTheFix(t *testing.T) {
	wantErr(t, "match", rvPre+"fn k() int | error {\n  return match 1 { 1 => f(), _ => 2 }\n}\n", "inconsistent", "?")
}

// What an untyped function may do is decided from what its names resolve to:
// a name a program binds is not the builtin or the function of the same name.
func TestInferredFailureFollowsWhatNamesResolveTo(t *testing.T) {
	for name, src := range map[string]string{
		"param err":       "fn g(err fn(string) string) { print(err(\"a\")) }\ng(fn(s string) { s })\n",
		"local err":       "fn g() {\n  err := fn(s string) { s }\n  print(err(\"a\"))\n}\ng()\n",
		"declared err":    "fn err(x string) string { return x + \"!\" }\nfn g() { print(err(\"a\")) }\ng()\n",
		"param fail":      "fn g(fail fn(string) string) { print(fail(\"a\")) }\ng(fn(s string) { s })\n",
		"local bad":       rvPre + "fn g() {\n  bad := fn() { 1 }\n  bad()\n}\ng()\n",
		"param bad":       rvPre + "fn g(bad fn() int) { bad() }\ng(fn() { 1 })\n",
		"a lambda's ?":    rvPre + "fn g() { print(map([1], fn(x int) { bad()? })) }\ng()\n",
		"nested function": rvPre + "fn g() {\n  fn inner() { bad()? }\n  print(1)\n}\ng()\n",
	} {
		wantClean(t, name, src)
	}
	// The builtin and the function are still what they are where nothing took them.
	wantErr(t, "builtin", rvPre+"fn g() { err(\"x\") }\ng()\n", "g may fail")
	wantErr(t, "function", rvPre+"fn g() { bad()? }\ng()\n", "g may fail")
}

// A trailing call is a statement: a result it gives is thrown away, and that is
// the one mistake, reported once and not again in whatever calls the function.
func TestATrailingCallIsNotAReturnAndOneMistakeIsReportedOnce(t *testing.T) {
	got := wskErrs(t, rvPre+"fn g() {\n  print(\"x\")\n  bad()\n}\nfn k() int {\n  g()\n  return 1\n}\n")
	if strings.Count(got, "\n") != 1 || !strings.Contains(got, "bad may fail, and its result is thrown away") {
		t.Errorf("errors = %q, want only the discarded bad()", got)
	}
	got = wskErrs(t, rvPre+"fn g() error {\n  bad()?\n}\nfn k() {\n  g()\n}\nfn m() int {\n  k()\n  return 1\n}\n")
	if strings.Count(got, "\n") != 1 || !strings.Contains(got, "g may fail, and its result is thrown away") {
		t.Errorf("errors = %q, want only the discarded g() in k", got)
	}
	got = wskErrs(t, "fn g() { 5? }\nfn k() int {\n  g()\n  return 1\n}\n")
	if strings.Count(got, "\n") != 1 || !strings.Contains(got, "cannot fail") {
		t.Errorf("errors = %q, want only the ? that cannot fail", got)
	}
}

// A function of `error` alone returns nothing: reaching its end succeeds, and
// its last expression is not a value to return.
func TestTheLastExpressionOfANoValueFunctionIsNotReturned(t *testing.T) {
	wantClean(t, "question", rvPre+"fn g() error {\n  bad()?\n}\n")
	wantClean(t, "two statements", rvPre+"fn g() error {\n  print(1)\n  bad()?\n}\n")
	wantClean(t, "handled", rvPre+"fn g() error {\n  bad() catch e { print(e) }\n}\n")
	wantErr(t, "discarded", rvPre+"fn g() error {\n  bad()\n}\n", "bad may fail, and its result is thrown away")
}

// A message is said once: not by the note on the argument and again by a hint.
func TestAnArgumentErrorHintsOnce(t *testing.T) {
	for name, src := range map[string]string{
		"call": rvPre + "fn k() int { return takes(f()) }\n",
		"pipe": rvPre + "fn k() int { return f() |> takes }\n",
	} {
		got := wskErrs(t, src)
		if strings.Count(got, "add ?") != 1 {
			t.Errorf("%s: errors = %q, want the hint once", name, got)
		}
	}
	got := wskErrs(t, rvPre+"fn k() int {\n  n := int(sb()) catch 0\n  return n\n}\n")
	if strings.Count(got, "\n") != 1 {
		t.Errorf("errors = %q, want one error for the one mistake", got)
	}
}

func TestTheSameInMeow(t *testing.T) {
	pre := "meow bad() int | furball {\n  bring hiss(\"boom\")\n}\nmeow takes(x int) int {\n  bring x\n}\n"
	for name, src := range map[string]string{
		"catch fallback": pre + "meow k() int {\n  bring bad() ~> bad()\n}\n",
		"builtin":        pre + "meow k() int {\n  bring len(bad())\n}\n",
		"lick":           pre + "meow k() int {\n  nyan xs = lick([1], paw(x int) { bad() })\n  bring xs[0] + 1\n}\n",
		"picky":          pre + "meow k() int {\n  nyan xs = picky([1], paw(x int) { bad() })\n  bring 1\n}\n",
		"pipe":           pre + "meow k() int {\n  bring bad() |=| takes\n}\n",
		"list":           pre + "meow k() int {\n  nyan xs = [bad(), 2]\n  bring xs[0] + 1\n}\n",
		"basket":         pre + "nyan d = {\"a\": bad()}\n",
		"question":       pre + "meow k() int | furball {\n  bring 5?\n}\n",
		"untyped":        pre + "meow g() {\n  bad()?\n}\nmeow k() int {\n  g()\n  bring 1\n}\n",
	} {
		if got := checkErrors(t, src); got == "" {
			t.Errorf("%s: no error\n%s", name, src)
		}
	}
	for name, src := range map[string]string{
		"lick handled": pre + "meow k() int {\n  nyan xs = lick([1], paw(x int) { bad() })\n  bring xs[0] ~> 0\n}\n",
		"pipe passed":  pre + "meow k() int | furball {\n  bring bad()? |=| takes\n}\n",
		"stage ?":      pre + "meow safe(x int) int | furball {\n  bring x\n}\nmeow k() int | furball {\n  bring 5 |=| safe?\n}\n",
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
		"question": rvPre + "fn g() { bad()? }\nfn k() int {\n  g()\n  return 1\n}\n",
		"err":      rvPre + "fn g() { err(\"x\") }\nfn k() int {\n  g()\n  return 1\n}\n",
		"result":   rvPre + "fn g() { bad() }\nfn k() int {\n  g()\n  return 1\n}\n",
		"chain":    rvPre + "fn g() { bad()? }\nfn h() { g() }\nfn k() int {\n  h()\n  return 1\n}\n",
		"used":     rvPre + "fn g() { bad()? }\nfn k() int { return g() + 1 }\n",
	} {
		wantErr(t, name, src, "may fail")
	}
	wantClean(t, "handled", rvPre+"fn g() { bad()? }\nfn k() int {\n  g() catch 0\n  return 1\n}\n")
	wantClean(t, "passed on", rvPre+"fn g() { bad()? }\nfn k() int | error {\n  g()?\n  return 1\n}\n")
	wantClean(t, "plain", rvPre+"fn g() { print(1) }\nfn k() int {\n  g()\n  return 1\n}\n")
	wantClean(t, "lambda inside", rvPre+"fn g() { print(map([1], fn(x int) { bad()? })) }\nfn k() int {\n  g()\n  return 1\n}\n")
}

// A lambda that returns a failure may fail, so the builtins that refuse a
// callback that may fail refuse it (#260 review).
func TestALambdaThatReturnsAFailureMayFail(t *testing.T) {
	wantErr(t, "return err", "xs := filter([1, 2], fn(x int) { return err(\"x\") })\nprint(xs)\n", "may fail")
	wantClean(t, "handled inside", "xs := filter([1, 2], fn(x int) { return x > 1 })\nprint(xs)\n")
}
