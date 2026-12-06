package parser_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

// sniff is an expression: where a value is wanted it is read as one, with each
// branch a block worth its last expression.
func TestIfIsAnExpressionWhereAValueIsWanted(t *testing.T) {
	for name, src := range map[string]string{
		"a binding":     "nyan x = sniff (yarn) { 1 } scratch { 2 }",
		"an argument":   "nya(sniff (yarn) { 1 } scratch { 2 })",
		"an operand":    "nyan x = 1 + sniff (yarn) { 1 } scratch { 2 }",
		"a lambda body": "nyan f = paw(c) { sniff (c) { 1 } scratch { 2 } }",
	} {
		t.Run(name, func(t *testing.T) {
			prog := parse(t, src)
			var found *ast.IfStmt
			for n := range ast.Preorder(prog) {
				if ife, ok := n.(*ast.IfStmt); ok && found == nil {
					found = ife
				}
			}
			if found == nil {
				t.Fatal("no if in the tree")
			}
			if len(found.Body) != 1 || len(found.ElseBody) != 1 {
				t.Errorf("branches have %d and %d statements, want 1 each", len(found.Body), len(found.ElseBody))
			}
			if _, ok := found.Body[0].(*ast.ExprStmt); !ok {
				t.Errorf("the then branch is %T, want an expression statement", found.Body[0])
			}
		})
	}
}

func TestAnElseIfChainIsOneValue(t *testing.T) {
	prog := parse(t, "nyan x = sniff (yarn) { 1 } scratch sniff (hairball) { 2 } scratch { 3 }")
	v := prog.Stmts[0].(*ast.VarStmt)
	outer, ok := v.Value.(*ast.IfStmt)
	if !ok {
		t.Fatalf("value is %T, want an if", v.Value)
	}
	es, ok := outer.ElseBody[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("the else branch is %T, want an expression statement holding the next if", outer.ElseBody[0])
	}
	inner, ok := es.Expr.(*ast.IfStmt)
	if !ok || len(inner.ElseBody) != 1 {
		t.Errorf("the chain's second link is %T, want an if with an else", es.Expr)
	}
}

// A sniff that starts a statement stays a statement, and one that ends a body
// with a declared result becomes the returns of its branches.
func TestIfAtTheStartOfAStatementIsAStatement(t *testing.T) {
	prog := parse(t, "sniff (yarn) { nya(1) }")
	if _, ok := prog.Stmts[0].(*ast.IfStmt); !ok {
		t.Errorf("statement is %T, want an if", prog.Stmts[0])
	}
}

func TestTheLastExpressionOfAFunctionBodyIsItsResult(t *testing.T) {
	prog := parse(t, "meow f(x int) int {\n  nya(x)\n  x\n}\nmeow g(c bool) int {\n  sniff (c) { 1 } scratch { 2 }\n}\n")
	f := prog.Stmts[0].(*ast.FuncStmt)
	if _, ok := f.Body[len(f.Body)-1].(*ast.ReturnStmt); !ok {
		t.Errorf("f ends in %T, want a return of its last expression", f.Body[len(f.Body)-1])
	}
	g := prog.Stmts[1].(*ast.FuncStmt)
	ife, ok := g.Body[0].(*ast.IfStmt)
	if !ok {
		t.Fatalf("g's body is %T", g.Body[0])
	}
	for i, branch := range [][]ast.Stmt{ife.Body, ife.ElseBody} {
		if _, ok := branch[len(branch)-1].(*ast.ReturnStmt); !ok {
			t.Errorf("branch %d ends in %T, want a return", i, branch[len(branch)-1])
		}
	}
}

func TestAFunctionWithNoResultTypeKeepsItsLastStatement(t *testing.T) {
	prog := parse(t, "meow f(x int) {\n  nya(x)\n  x\n}\n")
	f := prog.Stmts[0].(*ast.FuncStmt)
	if _, ok := f.Body[len(f.Body)-1].(*ast.ExprStmt); !ok {
		t.Errorf("f ends in %T, want the expression statement it was", f.Body[len(f.Body)-1])
	}
}
