package codegen

import (
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/types"
)

// An if written where a value is wanted is the value of the branch it takes.
// Go has no conditional expression, so it is a function literal called where it
// stands: each branch is the statements before its last expression and then a
// return of that expression. A branch that ends in another if is that if, written
// out in the same literal rather than as a literal of its own, so an else-if
// chain is one function.
//
// A `?` in a branch is refused by the checker (the branch may not run), and a
// bring is refused too, since it would leave the literal and not the function.

// genIfValue is the value of an if as a meow.Value.
func (g *Generator) genIfValue(e *ast.IfStmt) string {
	var b strings.Builder
	b.WriteString("func() meow.Value {\n")
	g.writeIfValue(&b, e, false)
	if len(e.ElseBody) == 0 {
		b.WriteString("\treturn meow.NewNil()\n")
	}
	b.WriteString("}()")
	return b.String()
}

// writeIfValue writes an if as a statement whose branches return their values.
// typed says the values are written natively, as the enclosing literal's type.
func (g *Generator) writeIfValue(b *strings.Builder, e *ast.IfStmt, typed bool) {
	if typed && g.condTyped(e) {
		fmt.Fprintf(b, "if %s {\n", g.genTypedExpr(e.Condition))
	} else {
		fmt.Fprintf(b, "if (%s).IsTruthy() {\n", g.genExpr(e.Condition))
	}
	b.WriteString(g.genValueBlock(e.Body, typed))
	if len(e.ElseBody) > 0 {
		b.WriteString("} else {\n")
		b.WriteString(g.genValueBlock(e.ElseBody, typed))
	}
	b.WriteString("}\n")
}

func (g *Generator) condTyped(e *ast.IfStmt) bool {
	t := g.getExprType(e.Condition)
	return t != nil && isNativeType(t)
}

// genValueBlock writes the statements of a branch, the last of them returning
// the branch's value.
func (g *Generator) genValueBlock(stmts []ast.Stmt, typed bool) string {
	defer g.enterNestedScope()()
	defer g.enterNativeScope()()
	var b strings.Builder
	b.WriteString(g.hoistNestedFuncs(stmts))
	for i, stmt := range stmts {
		if es, ok := stmt.(*ast.ExprStmt); ok && i == len(stmts)-1 {
			if inner, ok := es.Expr.(*ast.IfStmt); ok && len(inner.ElseBody) > 0 {
				b.WriteString("\t")
				var nested strings.Builder
				g.writeIfValue(&nested, inner, typed)
				b.WriteString(nested.String())
				return b.String()
			}
			pre := g.hoistTries(es.Expr)
			value := g.genExpr(es.Expr)
			if typed {
				value = g.typedValue(es.Expr)
			}
			fmt.Fprintf(&b, "\t%s\n", g.located(es, pre+"return "+value))
			return b.String()
		}
		b.WriteString("\t")
		if typed {
			b.WriteString(g.genTypedStmt(stmt))
		} else {
			b.WriteString(g.genStmt(stmt))
		}
		b.WriteString("\n")
	}
	if !typed {
		b.WriteString("\treturn meow.NewNil()\n")
	}
	return b.String()
}

// genTypedIfValue is the value of an if whose type is the native Go type t,
// written as a function literal of that type, so nothing is boxed on the way.
func (g *Generator) genTypedIfValue(e *ast.IfStmt) string {
	var b strings.Builder
	fmt.Fprintf(&b, "func() %s {\n", goTypeString(g.getExprType(e)))
	g.writeIfValue(&b, e, true)
	b.WriteString("}()")
	return b.String()
}

// typedValue is a branch's value as the native type the literal returns.
func (g *Generator) typedValue(e ast.Expr) string {
	return g.genTypedExpr(e)
}

// branchesNative reports whether every branch of the if ends in a value the
// checker typed as t, so that it can be written without boxing. A branch of
// another type (an unknown one, a result) is left to the boxed form, which
// unboxes the whole.
func (g *Generator) branchesNative(e *ast.IfStmt, t types.Type) bool {
	for _, branch := range [][]ast.Stmt{e.Body, e.ElseBody} {
		if len(branch) == 0 {
			return false
		}
		es, ok := branch[len(branch)-1].(*ast.ExprStmt)
		if !ok {
			return false
		}
		if inner, ok := es.Expr.(*ast.IfStmt); ok && len(inner.ElseBody) > 0 {
			if !g.branchesNative(inner, t) {
				return false
			}
			continue
		}
		bt := g.getExprType(es.Expr)
		if bt == nil || types.IsAny(bt) || !isNativeType(bt) || !bt.Equals(t) {
			return false
		}
		if g.isResultTyped(es.Expr) {
			return false
		}
	}
	return true
}
