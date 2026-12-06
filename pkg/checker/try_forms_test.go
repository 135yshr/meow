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

// The f of an exit-form ? (at the top level) is checked as it is inside a
// function: a Result hands it its error, an Option hands it nothing.
func TestTheMapperOfAnExitTryIsChecked(t *testing.T) {
	meowPre := "meow half(n int) landing[int, string] { sniff (n % 2 == 0) { landed(n / 2) } scratch { tumbled(\"odd\") } }\n" +
		"meow maybe(n int) hunt[int] { sniff (n > 0) { caught(n) } scratch { missed } }\n" +
		"meow two(a string, b string) string { a + b }\nmeow num(n int) int { n }\nmeow one(e string) string { e }\nmeow none() string { \"x\" }\n"
	wskPre := "fn half(n Int) Result[Int, String] { if n % 2 == 0 { Ok(n / 2) } else { Err(\"odd\") } }\n" +
		"fn maybe(n Int) Option[Int] { if n > 0 { Some(n) } else { None } }\n" +
		"fn two(a String, b String) String { a + b }\nfn num(n Int) Int { n }\nfn one(e String) String { e }\nfn none() String { \"x\" }\n"
	tests := []struct{ name, pre, src, want string }{
		{"meow valid", meowPre, "nyan x = half(3) ? one\n", ""},
		{"meow valid option", meowPre, "nyan x = maybe(3) ? none\n", ""},
		{"meow wrong arity", meowPre, "nyan x = half(3) ? two\n", "takes more arguments"},
		{"meow wrong type", meowPre, "nyan x = half(3) ? num\n", "int"},
		{"meow option mapper with an argument", meowPre, "nyan x = maybe(3) ? one\n", "takes more arguments"},
		{"whisker valid", wskPre, "x := half(3) ? one\n", ""},
		{"whisker valid option", wskPre, "x := maybe(3) ? none\n", ""},
		{"whisker wrong arity", wskPre, "x := half(3) ? two\n", "takes more arguments"},
		{"whisker wrong type", wskPre, "x := half(3) ? num\n", "Int"},
		{"whisker option mapper with an argument", wskPre, "x := maybe(3) ? one\n", "takes more arguments"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			if strings.HasPrefix(tt.name, "whisker") {
				got = wskErrs(t, tt.pre+tt.src)
			} else {
				_, errs := check(t, tt.pre+tt.src)
				for _, e := range errs {
					got += e.Message + "\n"
				}
			}
			if tt.want == "" {
				if got != "" {
					t.Fatalf("unexpected errors: %s", got)
				}
				return
			}
			if !strings.Contains(got, tt.want) {
				t.Fatalf("got %q, want a message with %q", got, tt.want)
			}
		})
	}
}
