package codegen

import (
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/types"
)

// A function with contract clauses checks them every time it runs, in run,
// build and test alike: its preconditions on the way in, its postconditions on
// the value it is about to return, whichever return that is.
//
// The checks are written around the body rather than into it. The body keeps
// every `return` it has, and the value it returns is caught on the way out and
// held against the postconditions, so a function with several early returns is
// checked at each of them without touching any of them.
//
// A violation is a defect, not an error, so it is never a Furball: it is a
// panic that carries a *meow.Violation, boxed and native alike, and nothing but
// the program's end, the test runner and the playground stops it (see
// runtime/meowrt/contract.go). A beg reports the call that broke it, which the
// caller notes with meow.Site just before the call and the function reads first
// of all; a vow reports the function.

// resultVar is the Go variable that holds the value a function is about to
// return while its postconditions are checked. It is not a name a program can
// write, so nothing the program binds can be mistaken for it, or hide it.
const resultVar = "__result"

// resultRef is how a postcondition refers to that value: boxed, whether the
// variable holds a native Go value or a meow.Value.
func (g *Generator) resultRef() string {
	if t, ok := g.nativeVars[resultVar]; ok {
		return g.boxNative(resultVar, t)
	}
	return resultVar
}

// collectContracted records the top-level functions that have a contract, so
// that a call of one can say where it is made from (see noteSite).
func (g *Generator) collectContracted(prog *ast.Program) {
	g.contracted = make(map[string]bool)
	for _, stmt := range prog.Stmts {
		if fn, ok := stmt.(*ast.FuncStmt); ok && len(fn.Requires) > 0 {
			g.contracted[fn.Name] = true
		}
	}
}

// siteCall writes the call of a top-level function with the arguments given.
// When the function has a precondition, the program notes where the call is
// (meow.Site) once every argument is worked out and just before the function is
// entered: the last argument is wrapped, or, a call with no arguments having
// none to wrap, the call itself (meow.CallAt). goType is the Go type of the last
// argument.
//
// The position is that of the name the call is written with, in a pipe too. A
// call that does not go through here is reported at the statement it is in: one
// by value, a method, and a partial application, which is completed by a call
// by value.
func (g *Generator) siteCall(ident *ast.Ident, args []string, goType string) string {
	name := goIdent(ident.Name)
	if g.contracted[ident.Name] {
		pos := ident.Pos().String()
		if len(args) == 0 {
			return fmt.Sprintf("meow.CallAt(%q, %s)", pos, name)
		}
		last := len(args) - 1
		args = append(args[:last:last], fmt.Sprintf("meow.Site[%s](%q, %s)", goType, pos, args[last]))
	}
	return fmt.Sprintf("%s(%s)", name, strings.Join(args, ", "))
}

// takeSite is the first thing a function with a precondition does: read where
// it was called from, before anything it runs can move the program's position.
const takeSite = "\t__site := meow.TakeSite()\n\t_ = __site\n"

// resultWord is how the generator's dialect writes the returned value in a
// clause: `prey` in meow, `result` in Whisker.
func (g *Generator) resultWord() string {
	if g.dialect == nil {
		return dialect.Meow.Term("prey")
	}
	return g.dialect.Term("prey")
}

// violated writes the statement that reports a clause that did not hold.
//
// The clause is quoted in the program's own words, and the values reported are
// those of the names it mentions that the function has a value for: its
// parameters, and for a postcondition the returned value too. Each is boxed
// where it is read, which is only when the clause has already failed.
func (g *Generator) violated(fn *ast.FuncStmt, e ast.Expr, ensures bool) string {
	kind, pos := "meow.KindBeg", "__site"
	if ensures {
		kind, pos = "meow.KindVow", fmt.Sprintf("%q", fn.Pos().String())
	}
	params := make(map[string]bool, len(fn.Params))
	for _, p := range fn.Params {
		params[p.Name] = true
	}
	var kv strings.Builder
	for _, name := range ast.ClauseNames(e) {
		switch {
		case name == "result" && ensures:
			fmt.Fprintf(&kv, ", %q, %s", g.resultWord(), g.resultRef())
		case name == "self":
			fmt.Fprintf(&kv, ", %q, self", name)
		case params[name]:
			fmt.Fprintf(&kv, ", %q, %s", name, g.genIdent(&ast.Ident{Name: name}))
		}
	}
	return fmt.Sprintf("meow.Violated(%s, %q, %q, %s%s)", kind, fn.Name, ast.ExprStringIn(e, g.resultWord()), pos, kv.String())
}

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
		fmt.Fprintf(&b, "func %s(%s) %s {\n", name, strings.Join(params, ", "), goTypeString(ft.Return))
		if len(fn.Requires) > 0 {
			b.WriteString(takeSite)
		}
		for _, e := range fn.Requires {
			fmt.Fprintf(&b, "\tif !(%s) {\n\t\t%s\n\t}\n", g.typedCondition(e), g.violated(fn, e, false))
		}
		// The returned value is held under a name no program can write, so that
		// a parameter or a binding the program calls result is left alone, and
		// it is known only once the preconditions have been written.
		g.bindNativeVar(resultVar, ft.Return)
		fmt.Fprintf(&b, "\t%s := %s(%s)\n\t_ = %s\n", resultVar, bodyName, strings.Join(args, ", "), resultVar)
		for _, e := range fn.Ensures {
			fmt.Fprintf(&b, "\tif !(%s) {\n\t\t%s\n\t}\n", g.typedCondition(e), g.violated(fn, e, true))
		}
		fmt.Fprintf(&b, "\treturn %s\n}", resultVar)
		return b.String() + "\n\n" + impl
	}

	names := make([]string, 0, len(fn.Params)+1)
	for _, p := range fn.Params {
		names = append(names, p.Name)
	}
	defer g.enterBoxedScope(names...)()
	fmt.Fprintf(&b, "func %s(%s) meow.Value {\n", name, strings.Join(params, ", "))
	b.WriteString(g.boxedRequires(fn))
	g.bindNativeVar(resultVar, nil)
	fmt.Fprintf(&b, "\t%s := %s(%s)\n", resultVar, bodyName, strings.Join(args, ", "))
	b.WriteString(g.boxedEnsures(fn))
	fmt.Fprintf(&b, "\treturn %s\n}", resultVar)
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
	if len(fn.Requires) > 0 {
		b.WriteString(takeSite)
	}
	for _, e := range fn.Requires {
		fmt.Fprintf(&b, "\t{\n\t\t__c := %s\n", g.genExpr(e))
		b.WriteString("\t\tif __f, __ok := meow.AsFurball(__c); __ok {\n\t\t\treturn __f\n\t\t}\n")
		fmt.Fprintf(&b, "\t\tif !__c.IsTruthy() {\n\t\t\t%s\n\t\t}\n\t}\n", g.violated(fn, e, false))
	}
	return b.String()
}

// boxedEnsures writes the postcondition checks, to run once `result` holds
// what the body returned. A Furball the body returned is passed on as it is.
func (g *Generator) boxedEnsures(fn *ast.FuncStmt) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\t_ = %s\n", resultVar)
	if len(fn.Ensures) == 0 {
		return b.String()
	}
	fmt.Fprintf(&b, "\tif __f, __ok := meow.AsFurball(%s); __ok {\n\t\treturn __f\n\t}\n", resultVar)
	for _, e := range fn.Ensures {
		fmt.Fprintf(&b, "\t{\n\t\t__c := %s\n", g.genExpr(e))
		b.WriteString("\t\tif __f, __ok := meow.AsFurball(__c); __ok {\n\t\t\treturn __f\n\t\t}\n")
		fmt.Fprintf(&b, "\t\tif !__c.IsTruthy() {\n\t\t\t%s\n\t\t}\n\t}\n", g.violated(fn, e, true))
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
	var b strings.Builder
	b.WriteString(g.boxedRequires(fn))
	g.bindNativeVar(resultVar, nil)
	fmt.Fprintf(&b, "\t%s := func() meow.Value {\n", resultVar)
	b.WriteString(body)
	b.WriteString("\t}()\n")
	b.WriteString(g.boxedEnsures(fn))
	fmt.Fprintf(&b, "\treturn %s\n", resultVar)
	return b.String()
}
