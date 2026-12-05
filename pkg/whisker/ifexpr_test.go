package whisker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

func firstIf(prog *ast.Program) *ast.IfStmt {
	for n := range ast.Preorder(prog) {
		if ife, ok := n.(*ast.IfStmt); ok {
			return ife
		}
	}
	return nil
}

// if is an expression: where a value is wanted it is read as one, with each
// branch a block worth its last expression.
func TestIfIsAnExpressionWhereAValueIsWanted(t *testing.T) {
	for name, src := range map[string]string{
		"a binding":     "x := if true { 1 } else { 2 }\n",
		"an argument":   "print(if true { 1 } else { 2 })\n",
		"an operand":    "x := 1 + if true { 1 } else { 2 }\n",
		"a lambda body": "f := fn(c bool) { if c { 1 } else { 2 } }\n",
		"a match arm":   "x := match 1 { 1 => if true { 1 } else { 2 }, _ => 3 }\n",
	} {
		t.Run(name, func(t *testing.T) {
			ife := firstIf(parseWsk(t, src))
			if ife == nil {
				t.Fatal("no if in the tree")
			}
			if len(ife.Body) != 1 || len(ife.ElseBody) != 1 {
				t.Fatalf("branches have %d and %d statements, want 1 each", len(ife.Body), len(ife.ElseBody))
			}
			if _, ok := ife.Body[0].(*ast.ExprStmt); !ok {
				t.Errorf("the then branch is %T, want an expression statement", ife.Body[0])
			}
		})
	}
}

func TestAnElseIfChainIsOneValue(t *testing.T) {
	prog := parseWsk(t, "x := if true { 1 } else if false { 2 } else { 3 }\n")
	outer, ok := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.IfStmt)
	if !ok {
		t.Fatalf("value is %T, want an if", prog.Stmts[0].(*ast.VarStmt).Value)
	}
	es, ok := outer.ElseBody[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("the else branch is %T, want an expression statement holding the next if", outer.ElseBody[0])
	}
	if inner, ok := es.Expr.(*ast.IfStmt); !ok || len(inner.ElseBody) != 1 {
		t.Errorf("the chain's second link is %T, want an if with an else", es.Expr)
	}
}

func TestAnElseOnTheNextLineBelongsToTheIf(t *testing.T) {
	prog := parseWsk(t, "x := if true { 1 }\n  else { 2 }\n")
	if ife := firstIf(prog); ife == nil || len(ife.ElseBody) != 1 {
		t.Errorf("the else was not read: %+v", ife)
	}
}

func TestIfAtTheStartOfAStatementIsAStatement(t *testing.T) {
	prog := parseWsk(t, "if true { print(1) }\n")
	if _, ok := prog.Stmts[0].(*ast.IfStmt); !ok {
		t.Errorf("statement is %T, want an if", prog.Stmts[0])
	}
}

func TestTheLastExpressionOfAFunctionBodyIsItsResult(t *testing.T) {
	prog := parseWsk(t, "effect fn f(x int) int {\n  print(x)\n  x\n}\nfn g(c bool) int {\n  if c { 1 } else { 2 }\n}\n")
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

func TestReturnOfAnIfReturnsFromEachBranch(t *testing.T) {
	prog := parseWsk(t, "fn g(c bool) int {\n  return if c { 1 } else { 2 }\n}\n")
	g := prog.Stmts[0].(*ast.FuncStmt)
	ife, ok := g.Body[0].(*ast.IfStmt)
	if !ok {
		t.Fatalf("g's body is %T, want an if whose branches return", g.Body[0])
	}
	if _, ok := ife.Body[0].(*ast.ReturnStmt); !ok {
		t.Errorf("then branch is %T, want a return", ife.Body[0])
	}
}

func TestAFunctionWithNoResultTypeKeepsItsLastStatement(t *testing.T) {
	prog := parseWsk(t, "effect fn f(x int) {\n  print(x)\n  x\n}\n")
	f := prog.Stmts[0].(*ast.FuncStmt)
	if _, ok := f.Body[len(f.Body)-1].(*ast.ExprStmt); !ok {
		t.Errorf("f ends in %T, want the expression statement it was", f.Body[len(f.Body)-1])
	}
}
