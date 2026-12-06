package parser_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

// (a, b) is a tuple, () is unit, and (a) is only grouping.
func TestTupleLiterals(t *testing.T) {
	prog := parse(t, "nyan a = (1, \"x\")\nnyan b = (1, 2, 3)\nnyan c = (1)\nnyan d = ()\nnyan e = ((1, 2), 3)\n")
	tup := func(i int) *ast.TupleLit {
		l, _ := prog.Stmts[i].(*ast.VarStmt).Value.(*ast.TupleLit)
		return l
	}
	if l := tup(0); l == nil || len(l.Elems) != 2 {
		t.Errorf("(1, \"x\") is %#v, want a pair", prog.Stmts[0].(*ast.VarStmt).Value)
	}
	if l := tup(1); l == nil || len(l.Elems) != 3 {
		t.Errorf("(1, 2, 3) is %#v, want a triple", prog.Stmts[1].(*ast.VarStmt).Value)
	}
	if _, ok := prog.Stmts[2].(*ast.VarStmt).Value.(*ast.IntLit); !ok {
		t.Errorf("(1) is %#v, want just 1: there is no 1-tuple", prog.Stmts[2].(*ast.VarStmt).Value)
	}
	if _, ok := prog.Stmts[3].(*ast.VarStmt).Value.(*ast.UnitLit); !ok {
		t.Errorf("() is %#v, want unit", prog.Stmts[3].(*ast.VarStmt).Value)
	}
	if l := tup(4); l == nil || len(l.Elems) != 2 {
		t.Fatalf("((1, 2), 3) is %#v", prog.Stmts[4].(*ast.VarStmt).Value)
	} else if _, ok := l.Elems[0].(*ast.TupleLit); !ok {
		t.Errorf("first element is %T, want a nested tuple", l.Elems[0])
	}
}

func TestTupleTypes(t *testing.T) {
	prog := parse(t, "meow f(p (int, string), q litter[(int, int)]) (string, int) {\n  bring (\"a\", 1)\n}\nnyan x (int, bool) = (1, yarn)\nkitty P { at: (int, int) }\n")
	fn := prog.Stmts[0].(*ast.FuncStmt)
	if tt, ok := fn.Params[0].TypeAnn.(*ast.TupleTypeExpr); !ok || len(tt.Elems) != 2 {
		t.Errorf("param type is %#v, want a pair type", fn.Params[0].TypeAnn)
	}
	lt, ok := fn.Params[1].TypeAnn.(*ast.BasicType)
	if !ok || len(lt.Args) != 1 {
		t.Fatalf("litter type is %#v", fn.Params[1].TypeAnn)
	}
	if _, ok := lt.Args[0].(*ast.TupleTypeExpr); !ok {
		t.Errorf("litter element is %T, want a tuple type", lt.Args[0])
	}
	if _, ok := fn.ReturnType.(*ast.TupleTypeExpr); !ok {
		t.Errorf("result type is %#v, want a tuple type", fn.ReturnType)
	}
	if _, ok := prog.Stmts[1].(*ast.VarStmt).TypeAnn.(*ast.TupleTypeExpr); !ok {
		t.Errorf("binding type is %#v", prog.Stmts[1].(*ast.VarStmt).TypeAnn)
	}
	if k := prog.Stmts[2].(*ast.KittyStmt); len(k.Fields) != 1 {
		t.Errorf("kitty fields: %#v", k.Fields)
	} else if _, ok := k.Fields[0].TypeAnn.(*ast.TupleTypeExpr); !ok {
		t.Errorf("field type is %#v", k.Fields[0].TypeAnn)
	}
}

func tuplePatternOf(t *testing.T, pattern string) *ast.TuplePattern {
	t.Helper()
	prog := parse(t, "nyan r = peek(p) { "+pattern+" => 1, _ => 2 }\n")
	m := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.MatchExpr)
	tp, ok := m.Arms[0].Pattern.(*ast.TuplePattern)
	if !ok {
		t.Fatalf("%s parsed as %T, want a TuplePattern", pattern, m.Arms[0].Pattern)
	}
	return tp
}

func TestTuplePatterns(t *testing.T) {
	if tp := tuplePatternOf(t, "(a, b)"); len(tp.Elems) != 2 {
		t.Errorf("(a, b): %d elements", len(tp.Elems))
	} else if _, ok := tp.Elems[0].(*ast.BindPattern); !ok {
		t.Errorf("a is %T, want a binding", tp.Elems[0])
	}
	tp := tuplePatternOf(t, "(landed(n), _, 0, (x, y), [h, ..t])")
	if len(tp.Elems) != 5 {
		t.Fatalf("got %d elements, want 5", len(tp.Elems))
	}
	if _, ok := tp.Elems[0].(*ast.ConstructorPattern); !ok {
		t.Errorf("element 0 is %T", tp.Elems[0])
	}
	if _, ok := tp.Elems[1].(*ast.WildcardPattern); !ok {
		t.Errorf("element 1 is %T", tp.Elems[1])
	}
	if _, ok := tp.Elems[2].(*ast.LiteralPattern); !ok {
		t.Errorf("element 2 is %T", tp.Elems[2])
	}
	if _, ok := tp.Elems[3].(*ast.TuplePattern); !ok {
		t.Errorf("element 3 is %T", tp.Elems[3])
	}
	if _, ok := tp.Elems[4].(*ast.ListPattern); !ok {
		t.Errorf("element 4 is %T", tp.Elems[4])
	}
	if len(ast.PatternBindings(tp)) != 5 {
		t.Errorf("bindings: %d, want n, x, y, h and t", len(ast.PatternBindings(tp)))
	}
}

func TestTupleBinding(t *testing.T) {
	prog := parse(t, "nyan (oks, errs) = sift(xs)\nnyan ((a, b), _) = v\n")
	d, ok := prog.Stmts[0].(*ast.DestructStmt)
	if !ok || len(d.Pattern.Elems) != 2 {
		t.Fatalf("got %#v, want a binding of a pair", prog.Stmts[0])
	}
	if _, ok := d.Value.(*ast.CallExpr); !ok {
		t.Errorf("value is %T", d.Value)
	}
	d2 := prog.Stmts[1].(*ast.DestructStmt)
	if _, ok := d2.Pattern.Elems[0].(*ast.TuplePattern); !ok {
		t.Errorf("first element is %T, want a nested tuple", d2.Pattern.Elems[0])
	}
}

func TestBindingPatternMustBeIrrefutable(t *testing.T) {
	for _, src := range []string{
		"nyan (1, b) = p\n",
		"nyan (landed(x), b) = p\n",
		"nyan ([a, ..r], b) = p\n",
		"nyan (a, \"x\") = p\n",
	} {
		got := parseErrorText(src)
		if !strings.Contains(got, "a binding takes only names, _ and tuples of them") || !strings.Contains(got, "use peek") {
			t.Errorf("%q: got %q", src, got)
		}
	}
}

func TestTuplesHaveTwoOrMore(t *testing.T) {
	for _, src := range []string{
		"nyan (a) = p\n",
		"nyan r = peek(p) { (a) => 1, _ => 2 }\n",
		"nyan x (int) = 1\n",
	} {
		if got := parseErrorText(src); !strings.Contains(got, "two or more") {
			t.Errorf("%q: got %q, want an error saying a tuple has two or more", src, got)
		}
	}
}
