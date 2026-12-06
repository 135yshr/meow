package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/whisker"
)

func listPatternOf(t *testing.T, pattern string) *ast.ListPattern {
	t.Helper()
	prog, errs := whisker.Parse("r := match xs { "+pattern+" => 1, _ => 2 }\n", "t.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	m := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.MatchExpr)
	lp, ok := m.Arms[0].Pattern.(*ast.ListPattern)
	if !ok {
		t.Fatalf("%s parsed as %T, want a ListPattern", pattern, m.Arms[0].Pattern)
	}
	return lp
}

func TestListPatternShapes(t *testing.T) {
	if lp := listPatternOf(t, "[]"); len(lp.Elems) != 0 || lp.Rest != nil {
		t.Errorf("[] parsed as %+v", lp)
	}
	if lp := listPatternOf(t, "[a, b]"); len(lp.Elems) != 2 || lp.Rest != nil {
		t.Errorf("[a, b] parsed as %+v", lp)
	}
	lp := listPatternOf(t, "[a, Some(b), ..rest]")
	if len(lp.Elems) != 2 {
		t.Fatalf("got %d elements", len(lp.Elems))
	}
	if _, ok := lp.Elems[1].(*ast.ConstructorPattern); !ok {
		t.Errorf("second element is %T", lp.Elems[1])
	}
	if r, ok := lp.Rest.(*ast.BindPattern); !ok || r.Name != "rest" {
		t.Errorf("rest is %#v", lp.Rest)
	}
	if lp := listPatternOf(t, "[a, .._]"); func() bool { _, ok := lp.Rest.(*ast.WildcardPattern); return !ok }() {
		t.Errorf("rest of [a, .._] is %T", lp.Rest)
	}
}

func TestListPatternErrors(t *testing.T) {
	for src, want := range map[string]string{
		"[..r, x]":      "must come last",
		"[a, ..b, ..c]": "only one rest",
		"[a, ..]":       "expected a name or _ after ..",
	} {
		_, errs := whisker.Parse("r := match xs { "+src+" => 1, _ => 2 }\n", "t.wsk")
		found := false
		for _, e := range errs {
			if strings.Contains(e.Error(), want) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: want an error saying %q, got %v", src, want, errs)
		}
	}
}
