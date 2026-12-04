package interpreter

import (
	"strings"
	"testing"
)

// hiss(V) with one value of a type the program defined is an error that
// carries V, and peek takes it apart in a handler (#237).
func TestAStructuredErrorIsTakenApartByConstructorPatterns(t *testing.T) {
	prelude := `kitty ParseError {
  Empty
  BadDigit(ch: string)
}
kitty ParseFailed {
  line: int
  col: int
}
collar Code = int
`
	for body, want := range map[string]string{
		`nya(hiss(BadDigit("x")) ~> err { peek(err) { BadDigit(c) => c, _ => "" } })`:                                                 "x",
		`nya(hiss(Empty) ~> err { peek(err) { BadDigit(c) => c, _ => "fell" } })`:                                                     "fell",
		`nya(hiss(Empty) ~> err { peek(err) { Empty => "empty", _ => "fell" } })`:                                                     "empty",
		`nya(hiss(ParseFailed(3, 7)) ~> err { peek(err) { ParseFailed(l, c) => l, _ => 0 } })`:                                        "3",
		`nya(hiss(Code(404)) ~> err { peek(err) { Code(n) => n, _ => 0 } })`:                                                          "404",
		`nya(hiss("words") ~> err { peek(err) { Empty => "e", _ => "message" } })`:                                                    "message",
		`nya(hiss("a", "b") ~> err { to_string(err) })`:                                                                               "Hiss! a b",
		`nya(to_string(1 / 0) ~> err { peek(err) { Empty => "e", _ => "runtime" } })`:                                                 "runtime",
		`nya(hiss(BadDigit("x")) ~> err { to_string(err) })`:                                                                          `Hiss! BadDigit("x")`,
		`nya(is_furball(gag(paw() { hiss(BadDigit("x")) })))`:                                                                         "true",
		`nya(peek(gag(paw() { hiss(BadDigit("x")) })) { BadDigit(c) => c, _ => "no" })`:                                               "x",
		`nya(hiss(BadDigit("x")) ~> err { hiss(err) } ~> err { peek(err) { BadDigit(c) => c, _ => "no" } })`:                          "x",
		"meow f() int | furball {\n  hiss(BadDigit(\"t\"))\n  bring 1\n}\nnya(f() ~> err { peek(err) { BadDigit(c) => 9, _ => 0 } })": "9",
	} {
		if got := strings.TrimSpace(runMeow(t, prelude+body)); got != want {
			t.Errorf("%q printed %q, want %q", body, got, want)
		}
	}
}
