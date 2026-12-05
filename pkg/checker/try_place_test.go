package checker_test

import (
	"strings"
	"testing"
)

const tryPrelude = `meow f(n int) bool | furball {
  sniff (n < 0) { bring hiss("neg") }
  bring n > 5
}
`

// `?` hands a failure back at the point where it is written, so it can only be
// written where the program always gets to: not in a part that may be skipped,
// and not in a condition worked out again on every turn.
func TestATryIsRefusedWhereItMayNotRun(t *testing.T) {
	for name, body := range map[string]string{
		"the right of &&":        "meow g(n int) bool | furball {\n  bring n > 100 && f(n)?\n}\n",
		"the right of ||":        "meow g(n int) bool | furball {\n  bring n > 100 || f(n)?\n}\n",
		"the default of a catch": "meow g(n int) bool | furball {\n  bring f(n) ~> f(n)?\n}\n",
		"an arm of a match":      "meow g(n int) bool | furball {\n  bring peek(n) { 1 => f(n)?, _ => yarn }\n}\n",
		"a loop's condition":     "meow g(n int) bool | furball {\n  purr (f(n)?) {\n    bolt\n  }\n  bring yarn\n}\n",
		"nested in an or":        "meow g(n int) bool | furball {\n  bring n > 100 || (yarn && f(n)?)\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			got := checkErrors(t, tryPrelude+body)
			if !strings.Contains(got, "? cannot be used in a part that may not run") {
				t.Errorf("errors %q, want ? refused here", got)
			}
		})
	}
}

// Everywhere else it runs once, ahead of the rest, and is allowed.
func TestATryIsAllowedWhereItAlwaysRuns(t *testing.T) {
	for name, body := range map[string]string{
		"the left of &&":         "meow g(n int) bool | furball {\n  bring f(n)? && n > 1\n}\n",
		"a plain statement":      "meow g(n int) bool | furball {\n  nyan r = f(n)?\n  bring r\n}\n",
		"the subject of a match": "meow g(n int) bool | furball {\n  bring peek(f(n)?) { hairball => yarn, _ => hairball }\n}\n",
		"the test of an if":      "meow g(n int) bool | furball {\n  sniff (f(n)?) {\n    bring yarn\n  }\n  bring hairball\n}\n",
		"a lambda in a catch":    "meow g(n int) bool | furball {\n  bring f(n) ~> (paw() { bring f(1)? })()\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			if got := checkErrors(t, tryPrelude+body); got != "" {
				t.Errorf("errors %q, want none", got)
			}
		})
	}
}

// A contract clause states a fact and does not leave the function, so a `?` in
// it has nowhere to pass a failure to.
func TestATryIsRefusedInAContractClause(t *testing.T) {
	for name, clause := range map[string]string{
		"beg": "beg f(n)? == yarn",
		"vow": "vow f(n)? == yarn",
	} {
		t.Run(name, func(t *testing.T) {
			got := checkErrors(t, tryPrelude+"trill meow g(n int) bool | furball\n  "+clause+"\n{\n  bring f(n)?\n}\n")
			if !strings.Contains(got, "? cannot be used in a contract clause") {
				t.Errorf("errors %q, want ? refused in a contract clause", got)
			}
		})
	}
}

// A lambda inside a clause is a function of its own: a `?` in it returns from
// the lambda, so it is not the clause's `?`.
func TestATryInALambdaInAContractClauseIsAllowed(t *testing.T) {
	got := checkErrors(t, tryPrelude+"trill meow g(n int) bool | furball\n  beg (paw() { f(n)? })() ~> yarn\n{\n  bring yarn\n}\n")
	if strings.Contains(got, "contract clause") {
		t.Errorf("errors %q, want ? allowed in a lambda of a clause", got)
	}
}

// The same holds for a function the clause declares inside a lambda: its `?`
// returns from that function, not from the owner of the clause.
func TestATryInAFunctionDeclaredInAContractClauseIsAllowed(t *testing.T) {
	got := checkErrors(t, tryPrelude+"trill meow g(n int) bool | furball\n  beg (paw() {\n    meow inner() bool | furball { bring f(n)? }\n    inner() ~> yarn\n  })()\n{\n  bring yarn\n}\n")
	if strings.Contains(got, "contract clause") {
		t.Errorf("errors %q, want ? allowed in a function the clause declares", got)
	}
}

// A function with a contract of its own, declared inside a clause, must not
// end the restriction on the clause around it.
func TestATryAfterANestedContractIsStillRefused(t *testing.T) {
	got := checkErrors(t, tryPrelude+"trill meow g(n int) bool | furball\n  beg (paw() {\n    trill meow inner() bool\n      beg yarn\n    { bring yarn }\n    f(n) ~> yarn\n  })()?\n{\n  bring yarn\n}\n")
	if !strings.Contains(got, "? cannot be used in a contract clause") {
		t.Errorf("errors %q, want ? refused after a nested contract", got)
	}
}
