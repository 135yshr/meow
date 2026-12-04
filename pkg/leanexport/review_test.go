package leanexport_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/leanexport"
)

func skipped(r *leanexport.Result) map[string]string {
	m := map[string]string{}
	for _, s := range r.Skipped {
		m[s.Func] = s.Reason
	}
	return m
}

// What follows an `if` is read in the scope the `if` is in.
func TestWhatFollowsAnIfIsOutsideTheBranchLocals(t *testing.T) {
	r := export(t, `pure fn f(b bool, x int) int {
  if b {
    let x = x + 1
    if x > 100 { return 0 }
  }
  return x
}
`, leanexport.Options{})
	if !strings.Contains(r.Source, "fun _ =>\n    x\n") || strings.Count(r.Source, "__k1 ()") != 2 {
		t.Errorf("the rest should be one function, called from both branches:\n%s", r.Source)
	}
	golden(t, "join", r.Source)
}

func TestARunOfIfsIsWrittenOnce(t *testing.T) {
	var b strings.Builder
	b.WriteString("pure fn f(x int) int {\n")
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&b, "  if x == %d {\n    let y = x\n    if y > 5 { return y }\n  }\n", i)
	}
	b.WriteString("  return x\n}\n")
	r := export(t, b.String(), leanexport.Options{})
	if len(r.Exported) != 1 || len(r.Source) > 100000 {
		t.Errorf("exported %v, %d bytes", r.Exported, len(r.Source))
	}
}

func TestAValuePatternIsAComparisonNotABinding(t *testing.T) {
	r := export(t, "pure fn f(n int, k int) int {\n  return match n {\n    k => 1,\n    _ => 0\n  }\n}\n", leanexport.Options{})
	if strings.Contains(r.Source, "| k =>") || !strings.Contains(r.Source, "== k") {
		t.Errorf("k is a parameter and must be compared:\n%s", r.Source)
	}
}

func TestHypothesesDoNotHideParameters(t *testing.T) {
	r := export(t, "pure fn f(h1 int) int\n  requires h1 > 0\n  ensures result == h1\n{\n  h1\n}\n", leanexport.Options{Theorems: true})
	if !strings.Contains(r.Source, "(h1 : Int64) (h1_ : h1 > 0) : f h1 == h1") {
		t.Errorf("the hypothesis needs its own name:\n%s", r.Source)
	}
}

func TestATheoremDoesNotTakeTheNameOfADefinition(t *testing.T) {
	r := export(t, `pure fn f(x int) int
  ensures result == x
{
  x
}
pure fn f_ensures_1(x int) int { x }
`, leanexport.Options{Theorems: true})
	if strings.Count(r.Source, "f_ensures_1 ") != 3 && !strings.Contains(r.Source, "theorem f_ensures_1_ ") {
		t.Errorf("the theorem should be f_ensures_1_:\n%s", r.Source)
	}
	if strings.Contains(r.Source, "theorem f_ensures_1 ") {
		t.Errorf("the theorem takes the definition's name:\n%s", r.Source)
	}
}

func TestALetTakesTheCheckersType(t *testing.T) {
	r := export(t, "pure fn f(x int) bool {\n  let y = 1 - 2\n  return y == 0\n}\n", leanexport.Options{})
	if !strings.Contains(r.Source, "let y : Int64 := 1 - 2") {
		t.Errorf("a let without a type is a Nat in Lean:\n%s", r.Source)
	}
}

func TestNotOfAnIntIsRefused(t *testing.T) {
	r := export(t, "pure fn f(x int) bool { !x }\n", leanexport.Options{})
	if !strings.Contains(skipped(r)["f"], "not a bool") {
		t.Errorf("skipped: %v\n%s", r.Skipped, r.Source)
	}
}

func TestANestedMatchIsParenthesised(t *testing.T) {
	r := export(t, "pure fn f(a int, b int) int {\n  return match a {\n    0 => match b {\n      0 => 1,\n      _ => 2\n    },\n    _ => 3\n  }\n}\n", leanexport.Options{})
	if !strings.Contains(r.Source, "| 0 => (match b with") {
		t.Errorf("the inner match must be parenthesised:\n%s", r.Source)
	}
}

func TestTheMatchBinderDoesNotHideAFunction(t *testing.T) {
	r := export(t, "pure fn __s(x int) int { x }\npure fn f(n int) int {\n  return match n {\n    1..9 => __s(n),\n    _ => 0\n  }\n}\n", leanexport.Options{})
	if strings.Contains(r.Source, "let __s :=") {
		t.Errorf("the binder hides the function __s:\n%s", r.Source)
	}
}

func TestMutualRecursionGetsTheTerminationNote(t *testing.T) {
	r := export(t, "pure fn even(n int) bool {\n  if n == 0 { return true }\n  return odd(n - 1)\n}\npure fn odd(n int) bool {\n  if n == 0 { return false }\n  return even(n - 1)\n}\n", leanexport.Options{})
	if !strings.Contains(r.Source, "termination proof") {
		t.Errorf("no termination note:\n%s", r.Source)
	}
}

func TestADivisionOnlyInATheoremIsWarnedOf(t *testing.T) {
	r := export(t, "pure fn id(n int) int\n  ensures result / n >= 0\n{\n  n\n}\n", leanexport.Options{Theorems: true})
	head, _, _ := strings.Cut(r.Source, "namespace")
	if !strings.Contains(head, "divides by zero") {
		t.Errorf("the header should warn:\n%s", r.Source)
	}
}

func TestNestedNegationIsNotAComment(t *testing.T) {
	r := export(t, "pure fn f(x int) int { -(-x) }\n", leanexport.Options{})
	if strings.Contains(r.Source, "--") && !strings.Contains(r.Source, "-(-x)") {
		t.Errorf("two minus signs in a row are a comment to Lean:\n%s", r.Source)
	}
	if !strings.Contains(r.Source, ":= -(-x)") {
		t.Errorf("got:\n%s", r.Source)
	}
}

func TestStringsUseLeansEscapes(t *testing.T) {
	r := export(t, "pure fn f(x int) string { \"a\\tb\\\"c\\\\\" }\n", leanexport.Options{})
	if !strings.Contains(r.Source, `"a\tb\"c\\"`) {
		t.Errorf("got:\n%s", r.Source)
	}
}

func TestARangeBoundThatDoesNotFitIsRefused(t *testing.T) {
	r := export(t, "pure fn f(n uint8) int {\n  return match n {\n    0..256 => 1,\n    _ => 0\n  }\n}\n", leanexport.Options{})
	if !strings.Contains(skipped(r)["f"], "does not fit") {
		t.Errorf("skipped: %v\n%s", r.Skipped, r.Source)
	}
}

func TestSorryIsQuoted(t *testing.T) {
	r := export(t, "pure fn sorry(x int) int { x }\n", leanexport.Options{})
	if !strings.Contains(r.Source, "def «sorry» ") {
		t.Errorf("got:\n%s", r.Source)
	}
}
