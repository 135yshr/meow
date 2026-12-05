package whisker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/whisker"
)

func tryOf(t *testing.T, src string) ast.Expr {
	t.Helper()
	prog, errs := whisker.Parse("v := "+src+"\n", "t.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	return prog.Stmts[0].(*ast.VarStmt).Value
}

// `f()?` is read where a call and a subscript are, in Whisker as in meow.
func TestPostfixQuestion(t *testing.T) {
	tr, ok := tryOf(t, "f(1)?").(*ast.TryExpr)
	if !ok {
		t.Fatal("f(1)? is not a TryExpr")
	}
	if _, isCall := tr.X.(*ast.CallExpr); !isCall {
		t.Errorf("? applies to %T, want the call", tr.X)
	}
	bin, ok := tryOf(t, "f(1)? + 2").(*ast.BinaryExpr)
	if !ok {
		t.Fatal("f(1)? + 2 is not a binary expression")
	}
	if _, ok := bin.Left.(*ast.TryExpr); !ok {
		t.Errorf("the left of + is %T, want the TryExpr", bin.Left)
	}
	if _, ok := tryOf(t, "xs[0]?").(*ast.TryExpr); !ok {
		t.Error("xs[0]? is not a TryExpr")
	}
	if _, ok := tryOf(t, "f()?.name").(*ast.MemberExpr); !ok {
		t.Error("f()?.name is not a member of the TryExpr")
	}
}

func TestPostfixQuestionAsAStatement(t *testing.T) {
	prog, errs := whisker.Parse("check(5)?\nn := f()? + 1\n", "t.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	es, ok := prog.Stmts[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("got %T", prog.Stmts[0])
	}
	if _, ok := es.Expr.(*ast.TryExpr); !ok {
		t.Errorf("the statement is %T, want a TryExpr", es.Expr)
	}
}
