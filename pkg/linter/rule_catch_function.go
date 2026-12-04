package linter

import (
	"fmt"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
)

// CatchFunctionRule reports `x ~> handler` (Whisker: `x catch handler`) where
// handler is a name that holds a function.
//
// A function after `~>` used to be called with the error. It is a value like
// any other now, so such a line no longer calls it: it yields the function
// itself. The program still compiles and means something else, and nothing
// but this rule can say so. The handler is written `x ~> err { handler(err) }`.
//
// The linter has no types, so a name counts as a function when the program
// declares it as one: a `meow` function, a binding of a `paw`, or a binding or
// parameter written with a function type.
type CatchFunctionRule struct {
	// Dialect decides how the operator is spelled; nil is meow.
	Dialect *dialect.Dialect
}

func (r *CatchFunctionRule) Name() string { return "catch-function" }

func (r *CatchFunctionRule) Check(prog *ast.Program, report func(Diagnostic)) {
	functions := map[string]bool{}
	paramTypes := func(params []ast.Param) {
		for _, p := range params {
			if _, ok := p.TypeAnn.(*ast.FuncTypeExpr); ok {
				functions[p.Name] = true
			}
		}
	}
	for node := range ast.Preorder(prog) {
		switch n := node.(type) {
		case *ast.FuncStmt:
			functions[n.Name] = true
			paramTypes(n.Params)
		case *ast.LambdaExpr:
			paramTypes(n.Params)
		case *ast.VarStmt:
			if _, ok := n.Value.(*ast.LambdaExpr); ok {
				functions[n.Name] = true
			}
			if _, ok := n.TypeAnn.(*ast.FuncTypeExpr); ok {
				functions[n.Name] = true
			}
		}
	}
	op, handler := "~>", "~> err { %s(err) }"
	if r.Dialect != nil && r.Dialect.Catch != "" {
		op, handler = r.Dialect.Catch, r.Dialect.Catch+" err { %s(err) }"
	}
	for node := range ast.Preorder(prog) {
		ce, ok := node.(*ast.CatchExpr)
		if !ok || ce.Recover {
			continue
		}
		name, ok := ce.Right.(*ast.Ident)
		if !ok || !functions[name.Name] {
			continue
		}
		report(Diagnostic{
			Pos:      ce.Token.Pos,
			Severity: Warning,
			Rule:     r.Name(),
			Message: fmt.Sprintf("%s was called with the error here before, and is now returned as it is; a function after %s is a value. Write the handler as %s",
				name.Name, op, fmt.Sprintf(handler, name.Name)),
		})
	}
}
