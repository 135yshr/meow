package desugar_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/desugar"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/prelude"
)

// rewritten parses meow source and runs the pass over it.
func rewritten(t *testing.T, src string) *ast.Program {
	t.Helper()
	prog, errs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
	if len(errs) > 0 {
		t.Fatalf("parse: %v\n%s", errs, src)
	}
	desugar.Program(prog, nil)
	return prog
}

// fn finds the function called name.
func fn(t *testing.T, prog *ast.Program, name string) *ast.FuncStmt {
	t.Helper()
	for _, s := range prog.Stmts {
		if f, ok := s.(*ast.FuncStmt); ok && f.Name == name {
			return f
		}
	}
	t.Fatalf("no function %s", name)
	return nil
}

// tries are the `?` that are still to be rewritten under node.
func tries(node ast.Node) []*ast.TryExpr {
	var out []*ast.TryExpr
	for n := range ast.Preorder(node) {
		if t, ok := n.(*ast.TryExpr); ok {
			out = append(out, t)
		}
	}
	return out
}

// matches are the matches made from a `?` under node.
func matches(node ast.Node) []*ast.MatchExpr {
	var out []*ast.MatchExpr
	for n := range ast.Preorder(node) {
		if m, ok := n.(*ast.MatchExpr); ok && m.Try != nil {
			out = append(out, m)
		}
	}
	return out
}

// wrapped answers x when e is Ok(x).
func wrapped(e ast.Expr) (ast.Expr, bool) {
	c, ok := e.(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return nil, false
	}
	id, ok := c.Fn.(*ast.Ident)
	if !ok || id.Name != prelude.Ok {
		return nil, false
	}
	return c.Args[0], true
}

// lastExpr is the expression a branch ends in.
func lastExpr(t *testing.T, stmts []ast.Stmt) ast.Expr {
	t.Helper()
	if len(stmts) == 0 {
		t.Fatal("empty branch")
	}
	es, ok := stmts[len(stmts)-1].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("a branch ends in %T, want an expression", stmts[len(stmts)-1])
	}
	return es.Expr
}

const issue = `meow half(n int) landing[int, string] {
  sniff (n % 2 == 0) { landed(n / 2) } scratch { tumbled("odd") }
}
meow f(n int) landing[int, string] {
  nyan k = sniff (n > 0) { half(n)? } scratch { 0 }
  landed(k + 1)
}
`

// The example of the issue: the if is made a value that is a Result, and the
// outer `?` binds it over the rest of the function.
func TestAnIfWithATryInABranchBecomesAResultThatIsBound(t *testing.T) {
	f := fn(t, rewritten(t, issue), "f")
	if left := tries(f); len(left) != 0 {
		t.Fatalf("%d ? left", len(left))
	}
	if len(f.Body) != 1 {
		t.Fatalf("body has %d statements, want the one match", len(f.Body))
	}
	ret, ok := f.Body[0].(*ast.ReturnStmt)
	if !ok {
		t.Fatalf("body is %T, want a return", f.Body[0])
	}
	outer, ok := ret.Value.(*ast.MatchExpr)
	if !ok || !outer.Tail || outer.Try == nil || outer.Try.Exit || outer.Try.Branch {
		t.Fatalf("outer is %#v, want a tail match of a ? that ends the function", ret.Value)
	}
	ife, ok := outer.Subject.(*ast.IfStmt)
	if !ok {
		t.Fatalf("the outer ? binds %T, want the if", outer.Subject)
	}
	inner, ok := lastExpr(t, ife.Body).(*ast.MatchExpr)
	if !ok || inner.Try == nil || !inner.Try.Branch {
		t.Fatalf("then branch ends in %#v, want a match that ends a branch", lastExpr(t, ife.Body))
	}
	if v, ok := wrapped(lastExpr(t, ife.ElseBody)); !ok {
		t.Errorf("else branch ends in %#v, want Ok(0)", lastExpr(t, ife.ElseBody))
	} else if lit, ok := v.(*ast.IntLit); !ok || lit.Value != 0 {
		t.Errorf("else branch wraps %#v, want 0", v)
	}
}
