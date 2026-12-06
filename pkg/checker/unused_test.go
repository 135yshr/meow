package checker_test

import (
	"strings"
	"testing"
)

// An expression statement that is not the last of its block has to be unit; so
// does every one at the top level of a program and in a function that gives
// nothing. `_` discards a value on purpose.
func TestAnUnusedValueIsAnError(t *testing.T) {
	const wskPre = "fn inc(x Int) Int { x + 1 }\n" +
		"fn parse(s String) Result[Int, String] { Ok(1) }\n"
	const nyanPre = "meow inc(x int) int { x + 1 }\n" +
		"meow parse(s string) landing[int, string] { landed(1) }\n"
	tests := []struct {
		name string
		wsk  string // Whisker source after wskPre
		nyan string // meow source after nyanPre
		want string // the type named; empty when the program is accepted
	}{
		{"an int", "fn f() Int { inc(1)\n inc(2) }\n", "meow f() int { inc(1)\n inc(2) }\n", "Int|int"},
		{"a result", "fn f() Int { parse(\"1\")\n 2 }\n", "meow f() int { parse(\"1\")\n 2 }\n", "Result[Int, String]|landing[int, string]"},
		{"a string literal", "fn f() Int { \"x\"\n 2 }\n", "meow f() int { \"x\"\n 2 }\n", "String|string"},
		{"a list", "fn f() Int { [1, 2]\n 2 }\n", "meow f() int { [1, 2]\n 2 }\n", "List[Int]|list[int]"},
		{"a tuple", "fn f() Int { (1, 2)\n 2 }\n", "meow f() int { (1, 2)\n 2 }\n", "(Int, Int)|(int, int)"},
		{"a function value", "fn f() Int { inc\n 2 }\n", "meow f() int { inc\n 2 }\n", "fn(Int) Int|"},
		{"an if used for its branches", "fn f() Int { if true { inc(1) } else { inc(2) }\n 2 }\n", "meow f() int { sniff (yarn) { inc(1) } scratch { inc(2) }\n 2 }\n", "Int|int"},
		{"a match", "fn f() Int { match 1 { 1 => inc(1), _ => 2 }\n 2 }\n", "meow f() int { peek(1) { 1 => inc(1), _ => 2 }\n 2 }\n", "Int|int"},
		{"in a lambda, before its last expression", "g := fn(x Int) { inc(x)\n x }\n", "nyan g = paw(x int) { inc(x)\n x }\n", "Int|int"},
		{"in a branch of an if statement", "fn f() { if true { inc(1) } }\n", "meow f() { sniff (yarn) { inc(1) } }\n", "Int|int"},
		{"at the top level", "inc(1)\nprint(2)\n", "inc(1)\nnya(2)\n", "Int|int"},
		{"the last expression of a program", "print(1)\ninc(1)\n", "nya(1)\ninc(1)\n", "Int|int"},
		{"the last expression of a function that gives nothing", "fn f() { inc(1) }\n", "meow f() { inc(1) }\n", "Int|int"},
		{"the last expression of a function declared to give unit", "fn f() Unit { inc(1) }\n", "meow f() unit { inc(1) }\n", "Int|int"},
		{"the last expression of an effect function", "effect fn f() { inc(1) }\n", "pounce meow f() { inc(1) }\n", "Int|int"},
		{"a ? is judged by what it unwraps", "fn f() Result[Int, String] { parse(\"1\")?\n Ok(1) }\n", "meow f() landing[int, string] { parse(\"1\")?\n landed(1) }\n", "Int|int"},

		{"the last expression is the block's value", "fn f() Int { inc(1)\n }\n", "", ""},
		{"discarded", "fn f() Int { _ := inc(1)\n _ := inc(2)\n inc(3) }\n", "meow f() int { nyan _ = inc(1)\n nyan _ = inc(2)\n inc(3) }\n", ""},
		{"a result discarded", "fn f() { _ := parse(\"1\") }\n", "meow f() { nyan _ = parse(\"1\") }\n", ""},
		{"a ? bound", "fn f() Result[Int, String] { _ := parse(\"1\")?\n Ok(1) }\n", "meow f() landing[int, string] { nyan _ = parse(\"1\")?\n landed(1) }\n", ""},
		{"the last expression of a lambda", "g := fn(x Int) { x }\n", "nyan g = paw(x int) { x }\n", ""},
		{"the last expression of an if used as a value", "fn f() Int { if true { inc(1) } else { inc(2) } }\n", "meow f() int { sniff (yarn) { inc(1) } scratch { inc(2) } }\n", ""},
		{"a unit call", "effect fn f() Int { print(1)\n 2 }\n", "pounce meow f() int { nya(1)\n 2 }\n", ""},
		{"a value of unknown type", "g := fn(x) { x }\nfn f() { g(1)\n }\n", "nyan g = paw(x) { x }\nmeow f() { g(1)\n }\n", ""},
		{"an assertion", "fn testA() { assertEq(1, 1)\n assert(true) }\n", "meow test_a() { expect(1, 1)\n judge(yarn) }\n", ""},
		{"each", "effect fn f() { each([1], fn(x) { print(x) }) }\n", "pounce meow f() { prowl([1], paw(x) { nya(x) }) }\n", ""},
		{"discard as often as wanted at the top level", "_ := inc(1)\n_ := inc(2)\nprint(3)\n", "nyan _ = inc(1)\nnyan _ = inc(2)\nnya(3)\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wsk != "" {
				check1(t, "whisker", wskErrs(t, wskPre+tt.wsk), strings.Split(tt.want, "|")[0], "_ := …")
			}
			if tt.nyan != "" {
				want := tt.want
				if i := strings.Index(want, "|"); i >= 0 {
					want = want[i+1:]
				}
				if want == "" && tt.want != "" {
					return
				}
				check1(t, "meow", checkErrors(t, nyanPre+tt.nyan), want, "nyan _ = …")
			}
		})
	}
}

// check1 holds the errors of a program to the one message about an unused
// value, naming the type and the fix.
func check1(t *testing.T, who, got, typ, discard string) {
	t.Helper()
	if typ == "" {
		if got != "" {
			t.Errorf("%s: errors %q, want none", who, got)
		}
		return
	}
	want := "this " + typ + " is never used: use it, or write " + discard + " to discard it"
	if !strings.Contains(got, want) {
		t.Errorf("%s: errors %q, want %q", who, got, want)
	}
}

// `_` binds nothing: it cannot be read (a _ is a Go out-parameter, or nothing), and it is not a redeclaration.
func TestUnderscoreBindsNothing(t *testing.T) {
	if got := wskErrs(t, "_ := 1\n_ := 2\nprint(_)\n"); !strings.Contains(got, "_ marks a Go out-parameter") {
		t.Errorf("whisker: errors %q, want _ refused", got)
	}
	if got := checkErrors(t, "nyan _ = 1\nnyan _ = 2\nnya(_)\n"); !strings.Contains(got, "_ marks a Go out-parameter") {
		t.Errorf("meow: errors %q, want _ refused", got)
	}
	if got := checkErrors(t, "nyan _ = 1\nnyan _ = \"x\"\n"); got != "" {
		t.Errorf("meow: errors %q, want none", got)
	}
}
