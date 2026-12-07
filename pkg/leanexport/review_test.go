package leanexport_test

import (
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

func TestAValuePatternIsAComparisonNotABinding(t *testing.T) {
	r := export(t, "meow f(n int, k int) int {\n  peek(n) {\n    k => 1,\n    _ => 0\n  }\n}\n", leanexport.Options{})
	if strings.Contains(r.Source, "| k =>") || !strings.Contains(r.Source, "== k") {
		t.Errorf("k is a parameter and must be compared:\n%s", r.Source)
	}
}

func TestHypothesesDoNotHideParameters(t *testing.T) {
	r := export(t, "meow f(h1 int) int\n  beg h1 > 0\n  vow prey == h1\n{\n  h1\n}\n", leanexport.Options{Theorems: true})
	if !strings.Contains(r.Source, "(h1 : Int64) (h1_ : h1 > 0) : f h1 == h1") {
		t.Errorf("the hypothesis needs its own name:\n%s", r.Source)
	}
}

func TestATheoremDoesNotTakeTheNameOfADefinition(t *testing.T) {
	r := export(t, `meow f(x int) int
  vow prey == x
{
  x
}
meow f_ensures_1(x int) int { x }
`, leanexport.Options{Theorems: true})
	if strings.Count(r.Source, "f_ensures_1 ") != 3 && !strings.Contains(r.Source, "theorem f_ensures_1_ ") {
		t.Errorf("the theorem should be f_ensures_1_:\n%s", r.Source)
	}
	if strings.Contains(r.Source, "theorem f_ensures_1 ") {
		t.Errorf("the theorem takes the definition's name:\n%s", r.Source)
	}
}

func TestALetTakesTheCheckersType(t *testing.T) {
	r := export(t, "meow f(x int) bool {\n  nyan y = 1 - 2\n  y == 0\n}\n", leanexport.Options{})
	if !strings.Contains(r.Source, "let y : Int64 := 1 - 2") {
		t.Errorf("a let without a type is a Nat in Lean:\n%s", r.Source)
	}
}

func TestANestedMatchIsParenthesised(t *testing.T) {
	r := export(t, "meow f(a int, b int) int {\n  peek(a) {\n    0 => peek(b) {\n      0 => 1,\n      _ => 2\n    },\n    _ => 3\n  }\n}\n", leanexport.Options{})
	if !strings.Contains(r.Source, "| 0 => (match b with") {
		t.Errorf("the inner match must be parenthesised:\n%s", r.Source)
	}
}

func TestTheMatchBinderDoesNotHideAFunction(t *testing.T) {
	r := export(t, "meow __s(x int) int { x }\nmeow f(n int) int {\n  peek(n) {\n    1..9 => __s(n),\n    _ => 0\n  }\n}\n", leanexport.Options{})
	if strings.Contains(r.Source, "let __s :=") {
		t.Errorf("the binder hides the function __s:\n%s", r.Source)
	}
}

func TestMutualRecursionGetsTheTerminationNote(t *testing.T) {
	r := export(t, "meow even(n int) bool {\n  sniff (n == 0) { yarn } scratch { odd(n - 1) }\n}\nmeow odd(n int) bool {\n  sniff (n == 0) { hairball } scratch { even(n - 1) }\n}\n", leanexport.Options{})
	if !strings.Contains(r.Source, "termination proof") {
		t.Errorf("no termination note:\n%s", r.Source)
	}
}

func TestADivisionOnlyInATheoremIsWarnedOf(t *testing.T) {
	r := export(t, "meow id(n int) int\n  vow prey / n >= 0\n{\n  n\n}\n", leanexport.Options{Theorems: true})
	head, _, _ := strings.Cut(r.Source, "namespace")
	if !strings.Contains(head, "divides by zero") {
		t.Errorf("the header should warn:\n%s", r.Source)
	}
}

func TestNestedNegationIsNotAComment(t *testing.T) {
	r := export(t, "meow f(x int) int { -(-x) }\n", leanexport.Options{})
	if strings.Contains(r.Source, "--") && !strings.Contains(r.Source, "-(-x)") {
		t.Errorf("two minus signs in a row are a comment to Lean:\n%s", r.Source)
	}
	if !strings.Contains(r.Source, ":= -(-x)") {
		t.Errorf("got:\n%s", r.Source)
	}
}

func TestStringsUseLeansEscapes(t *testing.T) {
	r := export(t, "meow f(x int) string { \"a\\tb\\\"c\\\\\" }\n", leanexport.Options{})
	if !strings.Contains(r.Source, `"a\tb\"c\\"`) {
		t.Errorf("got:\n%s", r.Source)
	}
}

func TestSorryIsQuoted(t *testing.T) {
	r := export(t, "meow sorry(x int) int { x }\n", leanexport.Options{})
	if !strings.Contains(r.Source, "def «sorry» ") {
		t.Errorf("got:\n%s", r.Source)
	}
}
