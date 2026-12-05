package parser_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

// () is the unit value, and a call with no arguments is still a call.
func TestUnitLiteral(t *testing.T) {
	prog := parse(t, "nyan u = ()\nnyan f = paw() { 1 }\nnya(f())\nmeow g() {\n  bring ()\n}\n")
	if _, ok := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.UnitLit); !ok {
		t.Errorf("() is %#v, want a unit literal", prog.Stmts[0].(*ast.VarStmt).Value)
	}
	lam, ok := prog.Stmts[1].(*ast.VarStmt).Value.(*ast.LambdaExpr)
	if !ok || len(lam.Params) != 0 {
		t.Errorf("paw() is %#v, want a lambda with no parameters", prog.Stmts[1].(*ast.VarStmt).Value)
	}
	call := prog.Stmts[2].(*ast.ExprStmt).Expr.(*ast.CallExpr).Args[0]
	if c, ok := call.(*ast.CallExpr); !ok || len(c.Args) != 0 {
		t.Errorf("f() is %#v, want a call with no arguments", call)
	}
}

// catnap is reserved so that writing it is told what replaced it.
func TestCatnapIsRetired(t *testing.T) {
	for _, src := range []string{"nyan x = catnap\n", "catnap\n", "nya(catnap)\n", "meow f() furball {\n  bring catnap\n}\n"} {
		got := parseErrorText(src)
		if !strings.Contains(got, "catnap is gone: use None (an Option) for a missing value, or () for unit") {
			t.Errorf("%q: got %q", src, got)
		}
	}
}
