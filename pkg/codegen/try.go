package codegen

import (
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/types"
)

// `x?` hands the failure of x to the caller: the function that holds it
// returns the failure at once, and nothing after it runs. Go has no way to
// return from the middle of an expression, so a statement that holds a `?` is
// written as the steps it is made of: every `?` in it is worked out first, in
// the order the program evaluates them, into a name of its own, with the
// return that follows it; the statement then reads those names.
//
//	nya(g(), f(x)? + 1)
//
// becomes
//
//	__spill1 := g()
//	__try2 := f(x)
//	if __f, __ok := meow.AsFurball(__try2); __ok { return __f }
//	nya(__spill1, meow.Add(__try2, meow.NewInt(1)))
//
// A sibling that is evaluated before a `?` and could do something (a call) is
// spilled the same way, so that it still runs first. What comes after the last
// `?` is left where it is.
//
// Only a place that always runs can hold a `?` this way, so the checker
// refuses one in an operand that may not run (the right of and/or, the default
// of a catch, an arm of a match).

// hoistTries writes the steps of the `?` in the expressions of one statement.
func (g *Generator) hoistTries(exprs ...ast.Expr) string {
	var b strings.Builder
	for _, e := range exprs {
		g.hoist(&b, e)
	}
	return b.String()
}

// hoisted is the name that holds an expression that was worked out ahead of
// its statement. The expression must have been.
func (g *Generator) hoisted(e ast.Expr) string {
	if name, ok := g.hoistedName(e); ok {
		return name
	}
	// A `?` that was not met ahead cannot return from here: say so in the Go
	// rather than carry on without checking it.
	return fmt.Sprintf("meow.Defect(%q)", "Hiss! internal error: a ? was not worked out before its statement, nya~")
}

func (g *Generator) hoistedName(e ast.Expr) (string, bool) {
	name, ok := g.temps[e]
	return name, ok
}

func (g *Generator) tempName(prefix string) string {
	g.tempCount++
	if g.temps == nil {
		g.temps = map[ast.Expr]string{}
	}
	return fmt.Sprintf("__%s%d", prefix, g.tempCount)
}

func (g *Generator) hoist(b *strings.Builder, e ast.Expr) {
	if e == nil || !hasTry(e) {
		return
	}
	if t, ok := e.(*ast.TryExpr); ok {
		g.hoist(b, t.X)
		name := g.tempName("try")
		fmt.Fprintf(b, "%s := %s\n", name, g.genExpr(t.X))
		fmt.Fprintf(b, "if __f, __ok := meow.AsFurball(%s); __ok {\n\treturn __f\n}\n", name)
		g.temps[e] = name
		return
	}
	g.hoistSeq(b, subExprs(e)...)
}

// hoistSeq works the children of one expression, which the program evaluates
// in this order.
func (g *Generator) hoistSeq(b *strings.Builder, children ...ast.Expr) {
	last := -1
	for i, c := range children {
		if hasTry(c) {
			last = i
		}
	}
	for i, c := range children {
		if i > last {
			return
		}
		g.hoist(b, c)
		if i < last && !stable(c) {
			name := g.tempName("spill")
			fmt.Fprintf(b, "%s := %s\n", name, g.genExpr(c))
			g.temps[c] = name
		}
	}
}

// stable reports whether evaluating e later gives what evaluating it now
// would: a name or a literal does nothing, and a function value is not run.
func stable(e ast.Expr) bool {
	switch e.(type) {
	case *ast.Ident, *ast.IntLit, *ast.FloatLit, *ast.StringLit, *ast.BoolLit, *ast.UnitLit, *ast.LambdaExpr, *ast.SelfExpr:
		return true
	}
	if _, ok := e.(*ast.TryExpr); ok {
		return true
	}
	return false
}

// hasTry reports whether e holds a `?` of its own: one in a lambda belongs to
// the lambda.
func hasTry(e ast.Expr) bool {
	if e == nil {
		return false
	}
	if _, ok := e.(*ast.TryExpr); ok {
		return true
	}
	for _, c := range subExprs(e) {
		if hasTry(c) {
			return true
		}
	}
	return false
}

// subExprs are the parts of e that run when e does, in the order they run.
// The parts that may not run — the default of a catch, the arms of a match —
// are left out, and so is a lambda's body, which runs when it is called.
func subExprs(e ast.Expr) []ast.Expr {
	switch n := e.(type) {
	case *ast.TryExpr:
		return []ast.Expr{n.X}
	case *ast.UnaryExpr:
		return []ast.Expr{n.Right}
	case *ast.BinaryExpr:
		return []ast.Expr{n.Left, n.Right}
	case *ast.CallExpr:
		// A method call runs its receiver, then its arguments; the method is
		// not an expression of its own.
		if m, ok := n.Fn.(*ast.MemberExpr); ok {
			return append([]ast.Expr{m.Object}, n.Args...)
		}
		return append([]ast.Expr{n.Fn}, n.Args...)
	case *ast.ListLit:
		return n.Items
	case *ast.IndexExpr:
		return []ast.Expr{n.Left, n.Index}
	case *ast.PipeExpr:
		return []ast.Expr{n.Left, n.Right}
	case *ast.CatchExpr:
		return []ast.Expr{n.Left}
	case *ast.MatchExpr:
		return []ast.Expr{n.Subject}
	case *ast.IfStmt:
		// Only the condition always runs; a branch may be skipped.
		return []ast.Expr{n.Condition}
	case *ast.MemberExpr:
		return []ast.Expr{n.Object}
	case *ast.UpdateExpr:
		out := []ast.Expr{n.Base}
		for _, f := range n.Fields {
			out = append(out, f.Value)
		}
		return out
	case *ast.MapLit:
		var out []ast.Expr
		for i := range n.Keys {
			out = append(out, n.Keys[i], n.Vals[i])
		}
		return out
	}
	return nil
}

func unboxIfNative(name string, t types.Type) string {
	if t != nil && !types.IsAny(t) && isNativeType(t) {
		return unboxToNative(name, t)
	}
	return name
}

// headerExprs are the expressions a statement works out before anything in its
// body runs: the ones a `?` there can be hoisted ahead of.
func headerExprs(stmt ast.Stmt) []ast.Expr {
	switch s := stmt.(type) {
	case *ast.VarStmt:
		return []ast.Expr{s.Value}
	case *ast.ReturnStmt:
		return []ast.Expr{s.Value}
	case *ast.ExprStmt:
		return []ast.Expr{s.Expr}
	case *ast.IfStmt:
		return []ast.Expr{s.Condition}
	}
	return nil
}
