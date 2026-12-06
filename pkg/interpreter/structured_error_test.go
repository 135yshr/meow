package interpreter

import (
	"strings"
	"testing"
)

// An error of a type the program defined is a plain value in Err, and peek
// takes it apart by its constructor.
func TestAStructuredErrorIsTakenApartByConstructorPatterns(t *testing.T) {
	prelude := `kitty ParseError {
  Empty
  BadDigit(ch: string)
}
meow bad(e ParseError) landing[int, ParseError] { bring tumbled(e) }
meow why(e ParseError) string {
  bring peek(e) { BadDigit(c) => c, Empty => "empty" }
}
meow show(r landing[int, ParseError]) string {
  bring peek(r) { landed(n) => voice(n), tumbled(e) => why(e) }
}
`
	for body, want := range map[string]string{
		`nya(show(bad(BadDigit("x"))))`: "x",
		`nya(show(bad(Empty)))`:         "empty",
		`nya(show(landed(3)))`:          "3",
	} {
		if got := strings.TrimSpace(runMeow(t, prelude+body)); got != want {
			t.Errorf("%q printed %q, want %q", body, got, want)
		}
	}
}
