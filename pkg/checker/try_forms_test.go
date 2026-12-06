package checker_test

import (
	"strings"
	"testing"
)

// The forms of ? by what the function around it returns (pkg/desugar).
func TestTheFormsOfQuestionMark(t *testing.T) {
	pre := "kitty Oops { Bad(why: string), Gone }\n" +
		"meow half(n int) landing[int, string] { sniff (n % 2 == 0) { landed(n / 2) } scratch { tumbled(\"odd\") } }\n" +
		"meow maybe(n int) hunt[int] { sniff (n > 0) { caught(n) } scratch { missed } }\n"
	tests := []struct {
		name, src, want string // want is empty when the program is accepted
	}{
		{"result as it is", "meow f(n int) landing[int, string] { nyan h = half(n)?\n landed(h) }", ""},
		{"result mapped by a constructor", "meow f(n int) landing[int, Oops] { nyan h = half(n) ? Bad\n landed(h) }", ""},
		{"result mapped by a lambda", "meow f(n int) landing[int, Oops] { nyan h = half(n) ? paw(e) { Bad(e) }\n landed(h) }", ""},
		{"option into a result", "meow f(n int) landing[int, Oops] { nyan h = maybe(n) ? paw() { Gone }\n landed(h) }", ""},
		{"option into a result by a variant", "meow f(n int) landing[int, Oops] { nyan h = maybe(n) ? Gone\n landed(h) }", ""},
		{"option in an option", "meow f(n int) hunt[int] { nyan h = maybe(n)?\n caught(h) }", ""},
		{"option without a way to make an error", "meow f(n int) landing[int, Oops] { nyan h = maybe(n)?\n landed(h) }", "has no error to pass on: write maybe(n) ? f to give one"},
		{"option mapped in an option", "meow f(n int) hunt[int] { nyan h = maybe(n) ? paw() { 1 }\n caught(h) }", "write maybe(n)? to give back missed"},
		{"result in an option", "meow f(n int) hunt[int] { nyan h = half(n)?\n caught(h) }", "has no error to hold it"},
		{"error types that differ", "meow f(n int) landing[int, int] { nyan h = half(n)?\n landed(h) }", "has to be assignable to the error type"},
		{"a lambda that takes an argument for an option", "meow f(n int) landing[int, string] { nyan h = maybe(n) ? paw(a) { \"x\" }\n landed(h) }", "f takes no arguments"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := check(t, pre+tt.src)
			if tt.want == "" {
				if len(errs) > 0 {
					t.Fatalf("unexpected errors: %v", errs)
				}
				return
			}
			for _, e := range errs {
				if strings.Contains(strings.ToLower(e.Message), strings.ToLower(tt.want)) {
					return
				}
			}
			t.Fatalf("got %v, want a message with %q", errs, tt.want)
		})
	}
}

// A module's failure type is there once the module is imported, and a program
// may not declare a name that the module has taken.
func TestAModuleFailureTypeComesWithTheModule(t *testing.T) {
	src := "nab \"file\"\nmeow f(r landing[string, FileError]) string { peek(r) { landed(t) => t, tumbled(NotFound(p)) => p, tumbled(PermissionDenied(p)) => p, tumbled(Failed(p, m)) => m } }\nnya(f(file.snoop(\"x\")))\n"
	if _, errs := check(t, src); len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, errs := check(t, "nab \"file\"\nmeow f(r landing[string, FileError]) string { peek(r) { landed(t) => t, tumbled(NotFound(p)) => p } }\n"); len(errs) == 0 {
		t.Error("a peek that leaves out two variants of FileError was accepted")
	}
	if _, errs := check(t, "meow f(r FileError) int { 1 }\n"); len(errs) == 0 {
		t.Error("FileError was usable without importing the file module")
	}
	if _, errs := check(t, "nab \"file\"\nkitty E { NotFound }\n"); len(errs) == 0 {
		t.Error("a variant the file module declares was declared again")
	}
}
