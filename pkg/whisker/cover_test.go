package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
)

func TestBindingsAcrossLinesRun(t *testing.T) {
	src := "p (Int, Int) := (1, 2)\nprint(p)\n(a, b) := p\nprint(a + b)\nq (\n  Int,\n  Int\n) := (3, 4)\nprint(q)\n(\n  c,\n  d\n) := q\nprint(c + d)\n"
	got := interpret(t, dialect.Whisker, src)
	if want := "(1, 2)\n3\n(3, 4)\n7\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestADestructuringAcrossLinesIsADestructStmt(t *testing.T) {
	prog := parseOK(t, "q := (3, 4)\n(\n  c,\n  d\n) := q\n")
	d, ok := prog.Stmts[1].(*ast.DestructStmt)
	if !ok {
		t.Fatalf("stmt is %#v", prog.Stmts[1])
	}
	if len(d.Pattern.Elems) != 2 {
		t.Errorf("pattern is %#v", d.Pattern)
	}
}

func TestATupleTypedBindingAcrossLinesIsATypedVarStmt(t *testing.T) {
	prog := parseOK(t, "q (\n  Int,\n  Int\n) := (3, 4)\n")
	v, ok := prog.Stmts[0].(*ast.VarStmt)
	if !ok || v.Name != "q" {
		t.Fatalf("stmt is %#v", prog.Stmts[0])
	}
	if tt, ok := v.TypeAnn.(*ast.TupleTypeExpr); !ok || len(tt.Elems) != 2 {
		t.Errorf("type is %#v", v.TypeAnn)
	}
}

func TestNestedPatternsAndTupleTypes(t *testing.T) {
	prog := parseOK(t, "v := (1, (2, 3))\n(a, (b, _)) := v\nx (Int, (String, Bool)) := (1, (\"s\", true))\n")
	d := prog.Stmts[1].(*ast.DestructStmt)
	inner, ok := d.Pattern.Elems[1].(*ast.TuplePattern)
	if !ok || len(inner.Elems) != 2 {
		t.Fatalf("inner is %#v", d.Pattern.Elems[1])
	}
	if _, ok := inner.Elems[1].(*ast.WildcardPattern); !ok {
		t.Errorf("_ is %T", inner.Elems[1])
	}
	tt := prog.Stmts[2].(*ast.VarStmt).TypeAnn.(*ast.TupleTypeExpr)
	if _, ok := tt.Elems[1].(*ast.TupleTypeExpr); !ok {
		t.Errorf("inner type is %T", tt.Elems[1])
	}
}

func TestTupleTypesOfFunctionGoAndGenericTypes(t *testing.T) {
	prog := parseOK(t, "f (fn(Int) Int, Int) := v\nx (List[Int], Dict[String]) := v\nu (url.URL, Result[Int, String]) := v\nw (effect fn(Int), (Int, Int)) := v\n")
	tt := prog.Stmts[0].(*ast.VarStmt).TypeAnn.(*ast.TupleTypeExpr)
	ft, ok := tt.Elems[0].(*ast.FuncTypeExpr)
	if !ok || len(ft.Params) != 1 || ft.Return == nil || ft.Effect {
		t.Errorf("function type is %#v", tt.Elems[0])
	}
	tt = prog.Stmts[1].(*ast.VarStmt).TypeAnn.(*ast.TupleTypeExpr)
	if l, ok := tt.Elems[0].(*ast.BasicType); !ok || len(l.Args) != 1 {
		t.Errorf("List[Int] is %#v", tt.Elems[0])
	}
	if d, ok := tt.Elems[1].(*ast.BasicType); !ok || len(d.Args) != 1 {
		t.Errorf("Dict[String] is %#v", tt.Elems[1])
	}
	tt = prog.Stmts[2].(*ast.VarStmt).TypeAnn.(*ast.TupleTypeExpr)
	if g, ok := tt.Elems[0].(*ast.NamedType); !ok || g.Pkg != "url" || g.Name != "URL" {
		t.Errorf("url.URL is %#v", tt.Elems[0])
	}
	if r, ok := tt.Elems[1].(*ast.NamedType); !ok || len(r.Args) != 2 {
		t.Errorf("Result[Int, String] is %#v", tt.Elems[1])
	}
	tt = prog.Stmts[3].(*ast.VarStmt).TypeAnn.(*ast.TupleTypeExpr)
	if ft, ok := tt.Elems[0].(*ast.FuncTypeExpr); !ok || !ft.Effect {
		t.Errorf("effect fn type is %#v", tt.Elems[0])
	}
}

func TestWithoutDefineItIsAnExpressionOrACall(t *testing.T) {
	prog := parseOK(t, "fn f(a Int, b Int) {}\n(1, 2)\nf (1, 2)\n")
	if _, ok := prog.Stmts[1].(*ast.ExprStmt).Expr.(*ast.TupleLit); !ok {
		t.Errorf("(1, 2) is %#v", prog.Stmts[1])
	}
	if _, ok := prog.Stmts[2].(*ast.ExprStmt).Expr.(*ast.CallExpr); !ok {
		t.Errorf("f (1, 2) is %#v", prog.Stmts[2])
	}
}

func TestTheLeftOfAColonEqualsIsRefusedWhereItIsNotABinding(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"(1, b) := v\n", "t.wsk:1:1: Hiss! the left of := must be a name, _ or a tuple of them, nya~\n"},
		{"(f(x), b) := v\n", "t.wsk:1:1: Hiss! the left of := must be a name, _ or a tuple of them, nya~\n"},
		{"X (Int, Int) := v\n", "t.wsk:1:1: Hiss! a binding's name starts with a lowercase letter, but X is a type or a constructor's, nya~\n"},
		{"x (1, 2) := v\n", "t.wsk:1:4: Hiss! expected a type, nya~\nt.wsk:1:7: Hiss! expected a type, nya~\n"},
	} {
		if got := parseErrs(tc.src); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.src, got, tc.want)
		}
	}
}

func TestAFunctionTypeIsNotAValue(t *testing.T) {
	want := "a function type is not a value; a function is written fn(x T) U { ... }"
	for _, src := range []string{
		"f := fn(Int) Int\n",
		"g(fn(Int) Int)\n",
	} {
		if got := parseErrs(src); !strings.Contains(got, want) || strings.Count(got, "Hiss!") != 1 {
			t.Errorf("%q: got %q", src, got)
		}
	}
}

func TestLambdasAreStillLambdas(t *testing.T) {
	prog := parseOK(t, "a := fn(x) { x }\nb := fn(x, y Int) { x }\nc := fn() { 1 }\nd := fn(f fn(Int) Int, n Int)\n{ f(n) }\n")
	b := prog.Stmts[1].(*ast.VarStmt).Value.(*ast.LambdaExpr)
	if len(b.Params) != 2 || b.Params[0].TypeAnn == nil {
		t.Errorf("params are %#v", b.Params)
	}
	d := prog.Stmts[3].(*ast.VarStmt).Value.(*ast.LambdaExpr)
	if len(d.Params) != 2 {
		t.Errorf("params are %#v", d.Params)
	}
}
