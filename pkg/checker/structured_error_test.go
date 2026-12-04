package checker_test

import (
	"strings"
	"testing"
)

const errorKinds = `kitty ParseError {
  Empty
  BadDigit(ch: string)
}
kitty ParseFailed {
  line: int
  col: int
}
`

// The error a handler is given may carry any user-defined value, so its arms
// may name variants and kitties of different types (#237).
func TestAHandlerMayMatchTheErrorByAnyOfTheProgramsTypes(t *testing.T) {
	src := errorKinds + `nya(hiss(Empty) ~> err {
  peek(err) {
    BadDigit(c) => c,
    ParseFailed(l, c) => "at",
    Empty => "empty",
    _ => "other"
  }
})`
	if got := checkErrors(t, src); got != "" {
		t.Errorf("unexpected errors: %s", got)
	}
}

// A message-only error is possible whatever the arms name, so a match on an
// error needs an arm that takes the rest.
func TestAMatchOnAnErrorNeedsAnArmForTheRest(t *testing.T) {
	src := errorKinds + `nya(hiss(Empty) ~> err {
  peek(err) {
    BadDigit(c) => c,
    Empty => "empty"
  }
})`
	if got := checkErrors(t, src); !strings.Contains(got, "does not cover") {
		t.Errorf("errors = %q, want one saying the peek does not cover everything", got)
	}
}

// A function that takes an error by its type matches it the same way.
func TestAnErrorParameterMayBeMatchedByConstructors(t *testing.T) {
	src := errorKinds + `meow name(e furball) string {
  bring peek(e) { Empty => "empty", BadDigit(c) => c, _ => "other" }
}`
	if got := checkErrors(t, src); got != "" {
		t.Errorf("unexpected errors: %s", got)
	}
}
