package parser_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

func listPatternOf(t *testing.T, pattern string) *ast.ListPattern {
	t.Helper()
	prog := parse(t, "nyan r = peek(xs) { "+pattern+" => 1, _ => 2 }\n")
	m := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.MatchExpr)
	lp, ok := m.Arms[0].Pattern.(*ast.ListPattern)
	if !ok {
		t.Fatalf("%s parsed as %T, want a ListPattern", pattern, m.Arms[0].Pattern)
	}
	return lp
}

func TestListPatternShapes(t *testing.T) {
	for _, tc := range []struct {
		src   string
		elems int
		rest  string // "" none, "_" wildcard, else the bound name
	}{
		{"[]", 0, ""},
		{"[a]", 1, ""},
		{"[a, b]", 2, ""},
		{"[a, ..rest]", 1, "rest"},
		{"[a, b, ..rest]", 2, "rest"},
		{"[..all]", 0, "all"},
		{"[a, .._]", 1, "_"},
		{"[1, _, ..t]", 2, "t"},
		{"[\n  a,\n  ..t\n]", 1, "t"},
	} {
		lp := listPatternOf(t, tc.src)
		if len(lp.Elems) != tc.elems {
			t.Errorf("%q: %d elements, want %d", tc.src, len(lp.Elems), tc.elems)
		}
		switch r := lp.Rest.(type) {
		case nil:
			if tc.rest != "" {
				t.Errorf("%q: no rest, want %q", tc.src, tc.rest)
			}
		case *ast.WildcardPattern:
			if tc.rest != "_" {
				t.Errorf("%q: wildcard rest, want %q", tc.src, tc.rest)
			}
		case *ast.BindPattern:
			if r.Name != tc.rest {
				t.Errorf("%q: rest %q, want %q", tc.src, r.Name, tc.rest)
			}
		}
	}
}

func TestListPatternElementsAreAnyPattern(t *testing.T) {
	lp := listPatternOf(t, "[0, caught(x), 1..5, [y, ..z], n, _]")
	want := []string{"Literal", "Constructor", "Range", "List", "Bind", "Wildcard"}
	for i, e := range lp.Elems {
		var got string
		switch e.(type) {
		case *ast.LiteralPattern:
			got = "Literal"
		case *ast.ConstructorPattern:
			got = "Constructor"
		case *ast.RangePattern:
			got = "Range"
		case *ast.ListPattern:
			got = "List"
		case *ast.BindPattern:
			got = "Bind"
		case *ast.WildcardPattern:
			got = "Wildcard"
		}
		if got != want[i] {
			t.Errorf("element %d is %s, want %s", i, got, want[i])
		}
	}
}

func TestListPatternErrors(t *testing.T) {
	for src, want := range map[string]string{
		"[..r, x]":         "must come last",
		"[a, ..b, ..c]":    "only one rest",
		"[a, ..]":          "expected a name or _ after ..",
		"[a, ..Rest]":      "expected a name or _ after ..",
		"[a, ..b, c, ..d]": "must come last",
	} {
		l := lexer.New("nyan r = peek(xs) { "+src+" => 1, _ => 2 }\n", "test.nyan")
		_, errs := parser.New(l.Tokens()).Parse()
		found := false
		for _, e := range errs {
			if strings.Contains(e.Error(), want) && strings.Contains(e.Error(), "Hiss!") {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: want an error saying %q, got %v", src, want, errs)
		}
	}
}
