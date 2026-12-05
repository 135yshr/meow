package linter

import "testing"

func TestNoReturnWarnsOnEveryBring(t *testing.T) {
	src := "meow f(n int) int {\n  sniff (n > 0) {\n    bring 1\n  }\n  bring 2\n}\nnya(f(1))\n"
	got := findByRule(lint(t, src), "no-return")
	if len(got) != 2 || got[0].Pos.Line != 3 || got[1].Pos.Line != 5 {
		t.Fatalf("got %v, want lines 3 and 5", got)
	}
	for _, d := range got {
		if d.Severity != Warning {
			t.Errorf("%v is not a warning", d)
		}
	}
}

func TestNoReturnIgnoresAnImplicitReturn(t *testing.T) {
	src := "meow f(n int) int {\n  n + 1\n}\nnya(f(1))\n"
	if got := findByRule(lint(t, src), "no-return"); len(got) != 0 {
		t.Fatalf("got %v, want none", got)
	}
}

func TestNoReturnInWhiskerAndLambda(t *testing.T) {
	src := "fn f(n Int) Int {\n  g := fn(x) { return x }\n  return g(n)\n}\nprint(f(1))\n"
	got := findByRule(lintWhisker(t, src), "no-return")
	if len(got) != 2 {
		t.Fatalf("got %v, want 2", got)
	}
}
