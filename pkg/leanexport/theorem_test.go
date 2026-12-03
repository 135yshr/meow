package leanexport_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/leanexport"
)

var withTheorems = leanexport.Options{Theorems: true}

func TestContractBecomesATheorem(t *testing.T) {
	r := export(t, `pure fn f(x int) int
  requires x > 0
  ensures result >= x
{
  x + 1
}
`, withTheorems)
	want := "theorem f_ensures_1 (x : Int64) (h1 : x > 0) : f x >= x := by sorry\n"
	if !strings.Contains(r.Source, want) {
		t.Errorf("want %q in:\n%s", want, r.Source)
	}
	golden(t, "theorem", r.Source)
}

func TestOneTheoremPerEnsuresAndOneHypothesisPerRequires(t *testing.T) {
	r := export(t, `pure fn g(a int, b int) int
  requires a > 0
  requires b > 0
  ensures result > a
  ensures result > b
{
  a + b
}
`, withTheorems)
	for _, want := range []string{
		"theorem g_ensures_1 (a : Int64) (b : Int64) (h1 : a > 0) (h2 : b > 0) : g a b > a := by sorry",
		"theorem g_ensures_2 (a : Int64) (b : Int64) (h1 : a > 0) (h2 : b > 0) : g a b > b := by sorry",
	} {
		if !strings.Contains(r.Source, want) {
			t.Errorf("missing %q in:\n%s", want, r.Source)
		}
	}
}

func TestACalleeOfAContractIsDefinedBeforeTheTheorem(t *testing.T) {
	r := export(t, `pure fn f(x int) int
  ensures positive(result)
{
  x
}
pure fn positive(n int) bool { n > 0 }
`, withTheorems)
	def, thm := strings.Index(r.Source, "def positive"), strings.Index(r.Source, "theorem f_ensures_1")
	if def < 0 || thm < 0 || def > thm {
		t.Errorf("positive must be defined before the theorem that uses it:\n%s", r.Source)
	}
}

func TestNoEnsuresNoTheorem(t *testing.T) {
	r := export(t, "pure fn f(x int) int\n  requires x > 0\n{\n  x\n}\n", withTheorems)
	if strings.Contains(r.Source, "theorem") {
		t.Errorf("only requires, so no theorem:\n%s", r.Source)
	}
}

func TestAFunctionThatWasSkippedHasNoTheorem(t *testing.T) {
	r := export(t, `pure fn f(n int) int
  ensures result >= 0
{
  for i in 0..n { let t = i }
  return n
}
`, withTheorems)
	if strings.Contains(r.Source, "theorem") || len(r.Exported) != 0 {
		t.Errorf("a loop cannot be exported, so neither can its contract:\n%s", r.Source)
	}
}

func TestTheoremsAreOffUnlessAsked(t *testing.T) {
	r := export(t, "pure fn f(x int) int\n  ensures result >= x\n{\n  x\n}\n", leanexport.Options{})
	if strings.Contains(r.Source, "theorem") {
		t.Errorf("no theorems without the option:\n%s", r.Source)
	}
}

func TestMeowAndWhiskerGiveTheSameLean(t *testing.T) {
	m := export(t, "trill meow f(x int) int\n  beg x > 0\n  vow prey >= x\n{\n  bring x + 1\n}\n", withTheorems)
	w := export(t, "pure fn f(x int) int\n  requires x > 0\n  ensures result >= x\n{\n  return x + 1\n}\n", withTheorems)
	if m.Source != w.Source {
		t.Errorf("meow:\n%s\nwhisker:\n%s", m.Source, w.Source)
	}
}
