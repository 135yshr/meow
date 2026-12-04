package linter

import (
	"strings"
	"testing"
)

// A function after ~> used to be called with the error; now it is the value
// the expression yields. The program still compiles, so the linter says so
// (#238).
func TestAFunctionAfterTheTailIsReported(t *testing.T) {
	for name, src := range map[string]string{
		"a function": `meow divide(a int, b int) int { bring a / b }
meow handler(e furball) int { bring 0 }
nya(divide(1, 0) ~> handler)`,
		"a bound paw": `meow divide(a int, b int) int { bring a / b }
nyan handler = paw(e furball) { 0 }
nya(divide(1, 0) ~> handler)`,
		"a typed binding": `meow divide(a int, b int) int { bring a / b }
meow run(handler paw(furball) int) int { bring divide(1, 0) ~> handler }
nya(run(paw(e furball) { 0 }))`,
	} {
		t.Run(name, func(t *testing.T) {
			diags := only(lint(t, src), "catch-function")
			if len(diags) != 1 {
				t.Fatalf("expected one diagnostic, got %d: %v", len(diags), diags)
			}
			for _, want := range []string{"handler", "~> err { handler(err) }"} {
				if !strings.Contains(diags[0].Message, want) {
					t.Errorf("says %q, want it to contain %q", diags[0].Message, want)
				}
			}
			if diags[0].Severity != Warning {
				t.Errorf("severity is %v, want a warning", diags[0].Severity)
			}
		})
	}
}

func TestADefaultValueAfterTheTailIsNotReported(t *testing.T) {
	for name, src := range map[string]string{
		"a number":      "nya(1 ~> 0)",
		"a variable":    "nyan fallback = 3\nnya(1 ~> fallback)",
		"a handler":     "nya(1 ~> err { 0 })",
		"a call result": "meow f() int { bring 1 }\nnya(1 ~> f())",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := only(lint(t, src), "catch-function"); len(diags) != 0 {
				t.Errorf("reported %v", diags)
			}
		})
	}
}

func TestAFunctionAfterCatchIsReportedInWhisker(t *testing.T) {
	diags := only(lintWhisker(t, `fn divide(a int, b int) int { return a / b }
fn handler(e error) int { return 0 }
print(divide(1, 0) catch handler)
`), "catch-function")
	if len(diags) != 1 {
		t.Fatalf("expected one diagnostic, got %d: %v", len(diags), diags)
	}
	if !strings.Contains(diags[0].Message, "catch err { handler(err) }") {
		t.Errorf("says %q, want the handler written with catch", diags[0].Message)
	}
}
