package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/whisker"
)

func parseOK(t *testing.T, src string) *ast.Program {
	t.Helper()
	prog, errs := whisker.Parse(src, "t.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	return prog
}

func parseErrs(src string) string {
	_, errs := whisker.Parse(src, "t.wsk")
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error() + "\n")
	}
	return b.String()
}

func TestTupleLiterals(t *testing.T) {
	prog := parseOK(t, "a := (1, \"x\")\nb := (1, 2, 3)\nc := (1)\nd := ()\n")
	if l, ok := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.TupleLit); !ok || len(l.Elems) != 2 {
		t.Errorf("(1, \"x\") is %#v", prog.Stmts[0].(*ast.VarStmt).Value)
	}
	if l, ok := prog.Stmts[1].(*ast.VarStmt).Value.(*ast.TupleLit); !ok || len(l.Elems) != 3 {
		t.Errorf("(1, 2, 3) is %#v", prog.Stmts[1].(*ast.VarStmt).Value)
	}
	if _, ok := prog.Stmts[2].(*ast.VarStmt).Value.(*ast.IntLit); !ok {
		t.Errorf("(1) is %#v, want just 1", prog.Stmts[2].(*ast.VarStmt).Value)
	}
	if _, ok := prog.Stmts[3].(*ast.VarStmt).Value.(*ast.UnitLit); !ok {
		t.Errorf("() is %#v, want Unit", prog.Stmts[3].(*ast.VarStmt).Value)
	}
}

func TestTupleTypes(t *testing.T) {
	prog := parseOK(t, "fn f(p (Int, String), q List[(Int, Int)]) (String, Int) {\n  (\"a\", 1)\n}\nx (Int, Bool) := (1, true)\ntype P struct { at (Int, Int), tag String }\n")
	fn := prog.Stmts[0].(*ast.FuncStmt)
	if tt, ok := fn.Params[0].TypeAnn.(*ast.TupleTypeExpr); !ok || len(tt.Elems) != 2 {
		t.Errorf("param type is %#v", fn.Params[0].TypeAnn)
	}
	if lt, ok := fn.Params[1].TypeAnn.(*ast.BasicType); !ok || len(lt.Args) != 1 {
		t.Errorf("list type is %#v", fn.Params[1].TypeAnn)
	} else if _, ok := lt.Args[0].(*ast.TupleTypeExpr); !ok {
		t.Errorf("list element is %T", lt.Args[0])
	}
	if _, ok := fn.ReturnType.(*ast.TupleTypeExpr); !ok {
		t.Errorf("result type is %#v", fn.ReturnType)
	}
	if _, ok := prog.Stmts[1].(*ast.VarStmt).TypeAnn.(*ast.TupleTypeExpr); !ok {
		t.Errorf("binding type is %#v", prog.Stmts[1])
	}
	k, ok := prog.Stmts[2].(*ast.KittyStmt)
	if !ok || len(k.Fields) != 2 {
		t.Fatalf("struct is %#v", prog.Stmts[2])
	}
	if _, ok := k.Fields[0].TypeAnn.(*ast.TupleTypeExpr); !ok {
		t.Errorf("field type is %#v", k.Fields[0].TypeAnn)
	}
}

func TestTuplePatterns(t *testing.T) {
	prog := parseOK(t, "r := match p { (Ok(n), [h, .._], 0, (x, _)) => 1, _ => 2 }\n")
	m := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.MatchExpr)
	tp, ok := m.Arms[0].Pattern.(*ast.TuplePattern)
	if !ok || len(tp.Elems) != 4 {
		t.Fatalf("pattern is %#v", m.Arms[0].Pattern)
	}
	if _, ok := tp.Elems[3].(*ast.TuplePattern); !ok {
		t.Errorf("last element is %T", tp.Elems[3])
	}
}

func TestTupleBinding(t *testing.T) {
	prog := parseOK(t, "(oks, errs) := partition(xs)\n((a, b), _) := v\n")
	d, ok := prog.Stmts[0].(*ast.DestructStmt)
	if !ok || len(d.Pattern.Elems) != 2 {
		t.Fatalf("got %#v", prog.Stmts[0])
	}
	d2 := prog.Stmts[1].(*ast.DestructStmt)
	if _, ok := d2.Pattern.Elems[0].(*ast.TuplePattern); !ok {
		t.Errorf("first element is %T", d2.Pattern.Elems[0])
	}
	// A call that happens to start a statement is still a call.
	prog = parseOK(t, "fn f(a Int, b Int) {}\nf(1, 2)\n")
	if _, ok := prog.Stmts[1].(*ast.ExprStmt); !ok {
		t.Errorf("f(1, 2) is %T", prog.Stmts[1])
	}
}

func TestBindingPatternMustBeIrrefutable(t *testing.T) {
	for _, src := range []string{
		"(1, b) := p\n",
		"(Ok(x), b) := p\n",
	} {
		got := parseErrs(src)
		if want := "t.wsk:1:1: Hiss! the left of := must be a name, _ or a tuple of them, nya~\n"; got != want {
			t.Errorf("%q: got %q, want %q", src, got, want)
		}
	}
	// A list pattern is not an expression at all, so it is refused as one.
	if got := parseErrs("([a, ..r], b) := p\n"); got == "" {
		t.Error("a list pattern in a binding was accepted")
	}
}

func TestTuplesHaveTwoOrMore(t *testing.T) {
	for _, src := range []string{
		"(a) := p\n",
		"r := match p { (a) => 1, _ => 2 }\n",
		"fn f(x (Int)) {}\n",
	} {
		if got := parseErrs(src); !strings.Contains(got, "two or more") {
			t.Errorf("%q: got %q", src, got)
		}
	}
}
