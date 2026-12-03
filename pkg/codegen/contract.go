package codegen

import (
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/types"
)

// A function with contract clauses checks them every time it runs, in run,
// build and test alike: its preconditions on the way in, its postconditions on
// the value it is about to return, whichever return that is.
//
// The checks are written around the body rather than into it. The body keeps
// every `return` it has, and the value it returns is caught on the way out and
// held against the postconditions, so a function with several early returns is
// checked at each of them without touching any of them. A violation is a
// Furball, so `~>` catches it; in a function with native Go types, which cannot
// return one, it is a panic that carries the same message, the way `hiss` is
// there, and `gag` turns it back at the boundary.

// hasContract reports whether fn has any contract clause.
func hasContract(fn *ast.FuncStmt) bool {
	return len(fn.Requires) > 0 || len(fn.Ensures) > 0
}

// genContractedFunc emits a top-level function that has a contract: the
// function under its own name, which checks, and the ordinary function under
// another, which does the work. A call from inside the body reaches the
// checking one, so a recursive call is checked too.
func (g *Generator) genContractedFunc(fn *ast.FuncStmt) string {
	name := goIdent(fn.Name)
	bodyName := "__meow_body_" + name
	impl := g.genPlainFuncDecl(fn)
	impl = strings.Replace(impl, "func "+name+"(", "func "+bodyName+"(", 1)

	params := make([]string, len(fn.Params))
	args := make([]string, len(fn.Params))
	for i, p := range fn.Params {
		args[i] = goIdent(p.Name)
		params[i] = args[i] + " meow.Value"
	}

	var b strings.Builder
	if g.isFullyTypedFunc(fn) {
		ft := g.typeInfo.FuncTypes[fn.Name]
		defer g.enterNativeScope()()
		for i, p := range fn.Params {
			params[i] = args[i] + " " + goTypeString(ft.Params[i])
			g.bindNativeVar(p.Name, ft.Params[i])
		}
		g.bindNativeVar("result", ft.Return)
		fmt.Fprintf(&b, "func %s(%s) %s {\n", name, strings.Join(params, ", "), goTypeString(ft.Return))
		for _, e := range fn.Requires {
			fmt.Fprintf(&b, "\tif !(%s) {\n\t\tpanic(meow.RequiresViolated(%q, %q).String())\n\t}\n",
				g.typedCondition(e), fn.Name, ast.ExprString(e))
		}
		fmt.Fprintf(&b, "\tresult := %s(%s)\n\t_ = result\n", bodyName, strings.Join(args, ", "))
		for _, e := range fn.Ensures {
			fmt.Fprintf(&b, "\tif !(%s) {\n\t\tpanic(meow.EnsuresViolated(%q, %q, %s).String())\n\t}\n",
				g.typedCondition(e), fn.Name, ast.ExprString(e), g.boxNative("result", ft.Return))
		}
		b.WriteString("\treturn result\n}")
		return b.String() + "\n\n" + impl
	}

	names := make([]string, 0, len(fn.Params)+1)
	for _, p := range fn.Params {
		names = append(names, p.Name)
	}
	names = append(names, "result")
	defer g.enterBoxedScope(names...)()
	fmt.Fprintf(&b, "func %s(%s) meow.Value {\n", name, strings.Join(params, ", "))
	b.WriteString(g.boxedRequires(fn))
	fmt.Fprintf(&b, "\tresult := %s(%s)\n", bodyName, strings.Join(args, ", "))
	b.WriteString(g.boxedEnsures(fn))
	b.WriteString("\treturn result\n}")
	return b.String() + "\n\n" + impl
}

// typedCondition writes a contract clause for a function of native types: a Go
// bool when the clause is one, else the boxed value read for its truth.
func (g *Generator) typedCondition(e ast.Expr) string {
	if t := g.getExprType(e); t != nil && !types.IsAny(t) {
		return g.genTypedExpr(e)
	}
	return fmt.Sprintf("meow.Propagate(%s).IsTruthy()", g.genExpr(e))
}

// boxedRequires writes the precondition checks of a function whose values are
// boxed. A clause that is itself a Furball — one it called failed — is the
// result, as it would be anywhere else.
func (g *Generator) boxedRequires(fn *ast.FuncStmt) string {
	var b strings.Builder
	for _, e := range fn.Requires {
		fmt.Fprintf(&b, "\t{\n\t\t__c := %s\n", g.genExpr(e))
		b.WriteString("\t\tif __f, __ok := meow.AsFurball(__c); __ok {\n\t\t\treturn __f\n\t\t}\n")
		fmt.Fprintf(&b, "\t\tif !__c.IsTruthy() {\n\t\t\treturn meow.RequiresViolated(%q, %q)\n\t\t}\n\t}\n", fn.Name, ast.ExprString(e))
	}
	return b.String()
}

// boxedEnsures writes the postcondition checks, to run once `result` holds
// what the body returned. A Furball the body returned is passed on as it is.
func (g *Generator) boxedEnsures(fn *ast.FuncStmt) string {
	var b strings.Builder
	b.WriteString("\t_ = result\n")
	if len(fn.Ensures) == 0 {
		return b.String()
	}
	b.WriteString("\tif __f, __ok := meow.AsFurball(result); __ok {\n\t\treturn __f\n\t}\n")
	for _, e := range fn.Ensures {
		fmt.Fprintf(&b, "\t{\n\t\t__c := %s\n", g.genExpr(e))
		b.WriteString("\t\tif __f, __ok := meow.AsFurball(__c); __ok {\n\t\t\treturn __f\n\t\t}\n")
		fmt.Fprintf(&b, "\t\tif !__c.IsTruthy() {\n\t\t\treturn meow.EnsuresViolated(%q, %q, result)\n\t\t}\n\t}\n", fn.Name, ast.ExprString(e))
	}
	return b.String()
}

// wrapBoxedBody puts the checks around a boxed body that is written inline, as
// a nested function's and a method's are: the body runs inside a closure of its
// own, so that its returns leave the closure and not the checks.
func (g *Generator) wrapBoxedBody(fn *ast.FuncStmt, body string) string {
	if !hasContract(fn) {
		return body
	}
	g.bindNativeVar("result", nil)
	var b strings.Builder
	b.WriteString(g.boxedRequires(fn))
	b.WriteString("\tresult := func() meow.Value {\n")
	b.WriteString(body)
	b.WriteString("\t}()\n")
	b.WriteString(g.boxedEnsures(fn))
	b.WriteString("\treturn result\n")
	return b.String()
}
