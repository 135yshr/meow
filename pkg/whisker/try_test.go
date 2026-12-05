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

// A ? after a pipe stage is for the whole pipe so far: `x |> f?` is `(x |> f)?`.
func TestQuestionAfterAPipeStageIsForThePipe(t *testing.T) {
	for _, src := range []string{"x |> f?", "x |> f()?"} {
		tr, ok := tryOf(t, src).(*ast.TryExpr)
		if !ok {
			t.Errorf("%q is not a TryExpr", src)
			continue
		}
		pipe, ok := tr.X.(*ast.PipeExpr)
		if !ok {
			t.Errorf("%q: ? applies to %T, want the pipe", src, tr.X)
			continue
		}
		if _, isTry := pipe.Right.(*ast.TryExpr); isTry {
			t.Errorf("%q: the stage kept its ?", src)
		}
	}
	tr, ok := tryOf(t, "x |> f??").(*ast.TryExpr)
	if !ok {
		t.Fatal("x |> f?? is not a TryExpr")
	}
	if inner, ok := tr.X.(*ast.TryExpr); !ok {
		t.Error("x |> f?? lost one of its ?")
	} else if _, ok := inner.X.(*ast.PipeExpr); !ok {
		t.Errorf("the inner ? applies to %T, want the pipe", inner.X)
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
