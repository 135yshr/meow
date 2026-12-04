package linter

import (
	"strings"
	"testing"
)

// A broken contract is a defect that `~>`, `gag`, `catch` and `try` do not
// catch, so a call of a function with a contract inside one of them is flagged
// (#240).
func TestACatchAroundAContractedCallIsReportedInMeow(t *testing.T) {
	const clamp = `meow clamp(x int, lo int, hi int) int
  beg lo <= hi
{
  bring x
}
`
	for name, src := range map[string]string{
		"a default":      clamp + "nya(clamp(1, 5, 2) ~> 0)\n",
		"a handler":      clamp + "nya(clamp(1, 5, 2) ~> err { 0 })\n",
		"gag":            clamp + "nya(gag(paw() { clamp(1, 5, 2) }))\n",
		"deep inside":    clamp + "nya(1 + clamp(1, 5, 2) * 2 ~> 0)\n",
		"through a pipe": clamp + "nya(1 |=| clamp(5, 2) ~> 0)\n",
	} {
		t.Run(name, func(t *testing.T) {
			diags := only(lint(t, src), "catch-contract")
			if len(diags) != 1 {
				t.Fatalf("expected one diagnostic, got %d: %v", len(diags), diags)
			}
			for _, want := range []string{"clamp has a contract (beg / vow)", "defect, not an error", "status 3", "with hiss"} {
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

func TestACatchAroundAContractedCallIsReportedInWhisker(t *testing.T) {
	const clamp = "fn clamp(x int, lo int, hi int) int\n  requires lo <= hi\n{\n  return x\n}\n"
	for name, tt := range map[string]struct{ src, around string }{
		"catch a default": {clamp + "print(clamp(1, 5, 2) catch 0)\n", "catch does not catch it"},
		"catch a handler": {clamp + "print(clamp(1, 5, 2) catch err { 0 })\n", "catch does not catch it"},
		"try":             {clamp + "print(try(fn() { clamp(1, 5, 2) }))\n", "try does not catch it"},
	} {
		t.Run(name, func(t *testing.T) {
			diags := only(lintWhisker(t, tt.src), "catch-contract")
			if len(diags) != 1 {
				t.Fatalf("expected one diagnostic, got %d: %v", len(diags), diags)
			}
			for _, want := range []string{"clamp has a contract (requires / ensures)", tt.around, "with fail"} {
				if !strings.Contains(diags[0].Message, want) {
					t.Errorf("says %q, want it to contain %q", diags[0].Message, want)
				}
			}
		})
	}
}

func TestAMethodWithAContractIsReported(t *testing.T) {
	diags := only(lint(t, `kitty Counter { n: int }
groom Counter {
  meow take(k int) int
    beg k <= self.n
  {
    bring self.n - k
  }
}
nyan c = Counter(3)
nya(c.take(5) ~> 0)
`), "catch-contract")
	if len(diags) != 1 {
		t.Fatalf("expected one diagnostic, got %d: %v", len(diags), diags)
	}
}

// What is not a call of a function with a contract is left alone: a catch around
// an ordinary error is what catch is for.
func TestACatchAroundAnythingElseIsNotReported(t *testing.T) {
	for name, src := range map[string]string{
		"no contract at all":        "meow f(x int) int { bring x }\nnya(f(1) ~> 0)\n",
		"a division":                "meow clamp(x int) int\n  beg x > 0\n{\n  bring x\n}\nnya(1 / 0 ~> 0)\n",
		"the call is outside":       "meow clamp(x int) int\n  beg x > 0\n{\n  bring x\n}\nnyan v = clamp(1)\nnya(v ~> 0)\n",
		"gag of a function without": "meow f(x int) int { bring x }\nnya(gag(paw() { f(1) }))\n",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := only(lint(t, src), "catch-contract"); len(diags) != 0 {
				t.Errorf("reported %v", diags)
			}
		})
	}
}
