package parser_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

func catchOf(t *testing.T, src string) *ast.CatchExpr {
	t.Helper()
	prog := parse(t, src)
	stmt, ok := prog.Stmts[len(prog.Stmts)-1].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("%q: got %T", src, prog.Stmts[len(prog.Stmts)-1])
	}
	ce, ok := stmt.Expr.(*ast.CatchExpr)
	if !ok {
		t.Fatalf("%q: got %T, want a catch expression", src, stmt.Expr)
	}
	return ce
}

// `x ~> value` and `x ~> err { ... }` are the two forms of one expression
// (#238).
func TestTailHasADefaultValueAndAHandler(t *testing.T) {
	dflt := catchOf(t, "f() ~> 0")
	if dflt.Right == nil || dflt.Handler != nil {
		t.Errorf("a default value read as %+v", dflt)
	}
	handler := catchOf(t, "f() ~> err { g(err) }")
	if handler.Right != nil || handler.Handler == nil {
		t.Fatalf("a handler read as %+v", handler)
	}
	if got := handler.Handler.Params; len(got) != 1 || got[0].Name != "err" {
		t.Errorf("the handler's parameter is %+v, want err", got)
	}
	if handler.Handler.Body == nil {
		t.Error("a handler of one expression should keep it as its body")
	}
	multi := catchOf(t, "f() ~> err {\n  nya(err)\n  0\n}")
	if multi.Handler == nil || len(multi.Handler.Block) != 2 {
		t.Errorf("a handler of two statements read as %+v", multi.Handler)
	}
	empty := catchOf(t, "f() ~> err {}")
	if empty.Handler == nil || empty.Handler.Block == nil {
		t.Errorf("an empty handler read as %+v", empty.Handler)
	}
}

// The old form, a function written after the operator, is still read, so the
// checker can refuse it by name.
func TestTailStillReadsALambdaAsAValue(t *testing.T) {
	ce := catchOf(t, "f() ~> paw(err) { 0 }")
	if _, ok := ce.Right.(*ast.LambdaExpr); !ok || ce.Handler != nil {
		t.Errorf("read as %+v", ce)
	}
}

// Meow writes every header's subject in parentheses, so a handler inside one
// is always the handler form.
func TestTailHandlerInsideAHeaderIsAHandler(t *testing.T) {
	prog := parse(t, "sniff (f() ~> err { yarn }) {\n  nya(1)\n}")
	ifs, ok := prog.Stmts[0].(*ast.IfStmt)
	if !ok {
		t.Fatalf("got %T", prog.Stmts[0])
	}
	ce, ok := ifs.Condition.(*ast.CatchExpr)
	if !ok || ce.Handler == nil {
		t.Errorf("the condition read as %+v", ifs.Condition)
	}
	prog = parse(t, "nyan x = peek (f() ~> err { 1 }) {\n  1 => 2,\n  _ => 3\n}")
	if _, ok := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.MatchExpr).Subject.(*ast.CatchExpr); !ok {
		t.Error("the peek subject should be a catch expression")
	}
}

// ~> is still the lowest precedence.
func TestTailTakesAWholePipe(t *testing.T) {
	ce := catchOf(t, "a() |=| b() ~> 0")
	if _, ok := ce.Left.(*ast.PipeExpr); !ok {
		t.Errorf("caught for a %T, want the whole pipe", ce.Left)
	}
}
