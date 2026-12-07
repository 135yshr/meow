package checker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// call builds `name(args...)` as a statement, the way the parser
// would hand it to the checker.
func call(name string, args ...ast.Expr) (*ast.Ident, ast.Stmt) {
	fn := &ast.Ident{Token: token.Token{Type: token.IDENT, Literal: name, Pos: token.Position{Line: 1, Column: 1}}, Name: name}
	expr := &ast.CallExpr{Fn: fn, Args: args}
	return fn, &ast.ExprStmt{Expr: expr}
}

func intLit(v int64) ast.Expr { return &ast.IntLit{Value: v} }

func TestMeowNamesAreLeftAsTheyAre(t *testing.T) {
	fn, stmt := call("nya", intLit(1))
	if _, errs := checker.NewWithDialect(dialect.Meow).Check(&ast.Program{Stmts: []ast.Stmt{stmt}}); len(errs) > 0 {
		t.Fatalf("errors: %v", errs)
	}
	if fn.Name != "nya" {
		t.Errorf("nya became %q", fn.Name)
	}
}
