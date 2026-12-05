package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/whisker"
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

// Naming a kitty or a collar is no more a way to take the rest of the errors
// than naming a variant is: a message-only error matches none of them, so the
// peek would answer nothing.
func TestAMatchOnAnErrorNamingOnlyAKittyOrACollarNeedsAnArmForTheRest(t *testing.T) {
	for name, src := range map[string]string{
		"kitty":  "kitty P { line: int\n col: int }\n" + `nya(hiss("words") ~> err { peek(err) { P(a, b) => "p" } })`,
		"collar": "collar Code = int\n" + `nya(hiss("words") ~> err { peek(err) { Code(n) => "c" } })`,
	} {
		t.Run(name, func(t *testing.T) {
			if got := checkErrors(t, src); !strings.Contains(got, "peek does not cover") || !strings.Contains(got, "_ arm") {
				t.Errorf("errors = %q, want one saying the peek does not cover everything", got)
			}
		})
	}
}

func TestAMatchOnAnErrorNamingOnlyAStructOrANewTypeSpeaksWhisker(t *testing.T) {
	for name, src := range map[string]string{
		"struct":   "type P struct {\n  line int\n  col int\n}\nfn boom() string | error {\n  return err(\"words\")\n  return \"x\"\n}\nprint(boom() catch err { match err { P(a, b) => \"p\" } })\n",
		"new type": "type Code int\nfn boom() string | error {\n  return err(\"words\")\n  return \"x\"\n}\nprint(boom() catch err { match err { Code(n) => \"c\" } })\n",
	} {
		t.Run(name, func(t *testing.T) {
			prog, perrs := whisker.Parse(src, "t.wsk")
			if len(perrs) > 0 {
				t.Fatal(perrs)
			}
			_, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
			var b strings.Builder
			for _, e := range errs {
				b.WriteString(e.Error() + "\n")
			}
			if got := b.String(); !strings.Contains(got, "match does not cover") || !strings.Contains(got, "_ arm") {
				t.Errorf("errors = %q, want one saying the match does not cover everything", got)
			}
		})
	}
}
