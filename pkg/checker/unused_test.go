package checker_test

import (
	"strings"
	"testing"
)

// An expression statement that is not the last of its block has to be unit; so
// does every one at the top level of a program and in a function that gives
// nothing. `_` discards a value on purpose.
func TestAnUnusedValueIsAnError(t *testing.T) {
	const nyanPre = "meow inc(x int) int { x + 1 }\n" +
		"meow parse(s string) landing[int, string] { landed(1) }\n"
	tests := []struct {
		name string
		nyan string // meow source after nyanPre
		want string // the type named; empty when the program is accepted
	}{
		{"an int", "meow f() int { inc(1)\n inc(2) }\n", "int"},
		{"a result", "meow f() int { parse(\"1\")\n 2 }\n", "landing[int, string]"},
		{"a string literal", "meow f() int { \"x\"\n 2 }\n", "string"},
		{"a list", "meow f() int { [1, 2]\n 2 }\n", "list[int]"},
		{"a tuple", "meow f() int { (1, 2)\n 2 }\n", "(int, int)"},
		{"an if used for its branches", "meow f() int { sniff (yarn) { inc(1) } scratch { inc(2) }\n 2 }\n", "int"},
		{"a match", "meow f() int { peek(1) { 1 => inc(1), _ => 2 }\n 2 }\n", "int"},
		{"in a lambda, before its last expression", "nyan g = paw(x int) { inc(x)\n x }\n", "int"},
		{"in a branch of an if statement", "meow f() { sniff (yarn) { inc(1) } }\n", "int"},
		{"at the top level", "inc(1)\nnya(2)\n", "int"},
		{"the last expression of a program", "nya(1)\ninc(1)\n", "int"},
		{"the last expression of a function that gives nothing", "meow f() { inc(1) }\n", "int"},
		{"the last expression of a function declared to give unit", "meow f() unit { inc(1) }\n", "int"},
		{"the last expression of an effect function", "pounce meow f() { inc(1) }\n", "int"},
		{"a ? is judged by what it unwraps", "meow f() landing[int, string] { parse(\"1\")?\n landed(1) }\n", "int"},

		{"discarded", "meow f() int { nyan _ = inc(1)\n nyan _ = inc(2)\n inc(3) }\n", ""},
		{"a result discarded", "meow f() { nyan _ = parse(\"1\") }\n", ""},
		{"a ? bound", "meow f() landing[int, string] { nyan _ = parse(\"1\")?\n landed(1) }\n", ""},
		{"the last expression of a lambda", "nyan g = paw(x int) { x }\n", ""},
		{"the last expression of an if used as a value", "meow f() int { sniff (yarn) { inc(1) } scratch { inc(2) } }\n", ""},
		{"a unit call", "pounce meow f() int { nya(1)\n 2 }\n", ""},
		{"a value of unknown type", "nyan g = paw(x) { x }\nmeow f() { g(1)\n }\n", ""},
		{"an assertion", "meow test_a() { expect(1, 1)\n judge(yarn) }\n", ""},
		{"each", "pounce meow f() { prowl([1], paw(x) { nya(x) }) }\n", ""},
		{"discard as often as wanted at the top level", "nyan _ = inc(1)\nnyan _ = inc(2)\nnya(3)\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check1(t, "meow", checkErrors(t, nyanPre+tt.nyan), tt.want, "nyan _ = …")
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
	if got := checkErrors(t, "nyan _ = 1\nnyan _ = 2\nnya(_)\n"); !strings.Contains(got, "_ marks a Go out-parameter") {
		t.Errorf("meow: errors %q, want _ refused", got)
	}
	if got := checkErrors(t, "nyan _ = 1\nnyan _ = \"x\"\n"); got != "" {
		t.Errorf("meow: errors %q, want none", got)
	}
}
