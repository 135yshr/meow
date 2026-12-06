package interpreter

import (
	"strings"
	"testing"
)

func TestTupleValuesPrintAndCompare(t *testing.T) {
	got := runMeow(t, `nyan p = (1, "a")
nya(p)
nya(p == (1, "a"))
nya(p == (2, "a"))
nya((1, (2, 3)))
nya(((1, 2), [3]) == ((1, 2), [3]))
nya(())
`)
	want := "(1, a)\ntrue\nfalse\n(1, (2, 3))\ntrue\n()\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTupleBindingTakesApart(t *testing.T) {
	got := runMeow(t, `nyan (a, b) = (1, "x")
nyan ((c, d), _) = ((2, 3), 4)
nya(a, b, c + d)
pounce meow f() {
  nyan (p, q) = (10, 20)
  nya(p + q)
}
f()
nyan (b2, a2) = (b, a)
nya(b2, a2)
`)
	if want := "1 x 5\n30\nx 1\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTuplePatternsMatchByPosition(t *testing.T) {
	prelude := `meow classify(p (int, int)) string {
  bring peek(p) {
    (0, 0) => "origin",
    (0, _) => "y axis",
    (_, 0) => "x axis",
    (a, b) sniff (a == b) => "diagonal",
    (_, _) => "elsewhere"
  }
}
`
	for body, want := range map[string]string{
		`nya(classify((0, 0)))`: "origin",
		`nya(classify((0, 4)))`: "y axis",
		`nya(classify((4, 0)))`: "x axis",
		`nya(classify((3, 3)))`: "diagonal",
		`nya(classify((3, 4)))`: "elsewhere",
	} {
		if got := strings.TrimSpace(runMeow(t, prelude+body)); got != want {
			t.Errorf("%q printed %q, want %q", body, got, want)
		}
	}
}

func TestTuplePatternWithResultsIsExhaustive(t *testing.T) {
	src := `meow both(a landing[int, string], b landing[int, string]) string {
  bring peek((a, b)) {
    (landed(x), landed(y)) => "ok " + voice(x + y),
    (tumbled(e), landed(_)) => "first: " + e,
    (landed(_), tumbled(e)) => "second: " + e,
    (tumbled(e1), tumbled(e2)) => "both: " + e1 + e2
  }
}
nya(both(landed(1), landed(2)))
nya(both(tumbled("a"), landed(2)))
nya(both(landed(1), tumbled("b")))
nya(both(tumbled("a"), tumbled("b")))
`
	want := "ok 3\nfirst: a\nsecond: b\nboth: ab\n"
	if got := runMeow(t, src); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSelfTailCallInATupleArm(t *testing.T) {
	got := runMeow(t, `meow count(p (int, int)) int {
  bring peek(p) {
    (0, acc) => acc,
    (n, acc) => count((n - 1, acc + 1))
  }
}
nya(count((100000, 0)))
`)
	if strings.TrimSpace(got) != "100000" {
		t.Errorf("got %q", got)
	}
}

func TestSiftSplitsInOrder(t *testing.T) {
	got := runMeow(t, `nyan (oks, errs) = sift([landed(1), tumbled("a"), landed(2), tumbled("b")])
nya(oks)
nya(errs)
nyan (a, b) = sift([])
nya(a, b)
nyan (all_ok, none) = sift([landed(1), landed(2)])
nya(all_ok, none)
`)
	if want := "[1, 2]\n[a, b]\n[] []\n[1, 2] []\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSiftOfSomethingElseIsADefect(t *testing.T) {
	_, err := runMeowErr(t, "nya(sift([1, 2]))\n")
	if err == nil || !strings.Contains(err.Error(), "sift") {
		t.Errorf("got %v", err)
	}
}
