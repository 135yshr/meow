package linter

import (
	"fmt"

	"github.com/135yshr/meow/pkg/ast"
)

// ShadowsOuterRule reports a `:=` that binds a name an outer block of the same
// function has already bound.
//
// A binding in an inner block is a new one: the outer value is not touched, and
// the name means the new one until the block ends. That is the rule and the
// checker accepts it, but it is the shape of a mistake as well — the writer
// meant to change the outer name, which Whisker has no way to do, or the
// reader takes the two names for one. Said at the `:=`, both are in sight.
//
// A name from the top level is not reported. A function's locals reuse the
// names a program is built from all the time, and the top level is not a block
// of the function. Only Whisker has `:=`, so only its linter has this rule.
type ShadowsOuterRule struct{}

func (r *ShadowsOuterRule) Name() string { return "shadows-outer" }

func (r *ShadowsOuterRule) Check(prog *ast.Program, report func(Diagnostic)) {
	w := &outerWalker{rule: r.Name(), report: report}
	for _, stmt := range prog.Stmts {
		w.stmt(stmt)
	}
}

// outerWalker follows the blocks of a function. scopes is empty outside any
// function, and from the first function on holds one set of names for each
// block that is open, innermost last; a lambda or a function inside a function
// continues the chain.
type outerWalker struct {
	rule   string
	report func(Diagnostic)
	scopes []map[string]bool
}

func (w *outerWalker) push(names ...string) {
	scope := map[string]bool{}
	for _, n := range names {
		scope[n] = true
	}
	w.scopes = append(w.scopes, scope)
}

func (w *outerWalker) pop() { w.scopes = w.scopes[:len(w.scopes)-1] }

// block opens a scope inside a function; outside one there is nothing to track.
func (w *outerWalker) block(stmts []ast.Stmt) {
	if len(w.scopes) == 0 {
		w.stmts(stmts)
		return
	}
	w.push()
	w.stmts(stmts)
	w.pop()
}

func (w *outerWalker) stmts(stmts []ast.Stmt) {
	for _, s := range stmts {
		w.stmt(s)
	}
}

// function reads a body whose parameters share its outermost scope.
func (w *outerWalker) function(params []ast.Param, body func()) {
	names := make([]string, len(params))
	for i, p := range params {
		names[i] = p.Name
	}
	w.push(names...)
	body()
	w.pop()
}

func (w *outerWalker) declare(name string) {
	if len(w.scopes) > 0 {
		w.scopes[len(w.scopes)-1][name] = true
	}
}

// hiddenByAnOuterBlock reports whether an enclosing block, not the innermost
// one, has bound the name. A name bound twice in the innermost block is the
// checker's to refuse.
func (w *outerWalker) hiddenByAnOuterBlock(name string) bool {
	for i := len(w.scopes) - 2; i >= 0; i-- {
		if w.scopes[i][name] {
			return true
		}
	}
	return false
}

func (w *outerWalker) stmt(stmt ast.Stmt) {
	switch n := stmt.(type) {
	case *ast.VarStmt:
		w.expr(n.Value)
		if !n.Implicit && n.Name != "_" && w.hiddenByAnOuterBlock(n.Name) {
			w.report(Diagnostic{
				Pos:      n.Token.Pos,
				Severity: Warning,
				Rule:     w.rule,
				Message: fmt.Sprintf("%q is bound again here with :=, hiding the %q of an outer block in this function; "+
					"the outer one is not changed, and is out of reach until this block ends", n.Name, n.Name),
			})
		}
		w.declare(n.Name)
	case *ast.DestructStmt:
		w.expr(n.Value)
		for _, b := range ast.PatternBindings(n.Pattern) {
			if b.Name != "_" && w.hiddenByAnOuterBlock(b.Name) {
				w.report(Diagnostic{
					Pos:      b.Token.Pos,
					Severity: Warning,
					Rule:     w.rule,
					Message: fmt.Sprintf("%q is bound again here, hiding the %q of an outer block in this function; "+
						"the outer one is not changed, and is out of reach until this block ends", b.Name, b.Name),
				})
			}
			w.declare(b.Name)
		}
	case *ast.FuncStmt:
		w.declare(n.Name)
		w.function(n.Params, func() { w.stmts(n.Body) })
	case *ast.IfStmt:
		w.expr(n.Condition)
		w.block(n.Body)
		w.block(n.ElseBody)
	case *ast.ReturnStmt:
		w.expr(n.Value)
	case *ast.ExprStmt:
		w.expr(n.Expr)
	case *ast.LearnStmt:
		for i := range n.Methods {
			m := &n.Methods[i]
			w.function(m.Params, func() { w.stmts(m.Body) })
		}
	}
}

func (w *outerWalker) expr(expr ast.Expr) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ast.LambdaExpr:
		w.function(e.Params, func() {
			w.expr(e.Body)
			w.stmts(e.Block)
		})
	case *ast.UnaryExpr:
		w.expr(e.Right)
	case *ast.BinaryExpr:
		w.expr(e.Left)
		w.expr(e.Right)
	case *ast.CallExpr:
		w.expr(e.Fn)
		for _, arg := range e.Args {
			w.expr(arg)
		}
	case *ast.ListLit:
		for _, item := range e.Items {
			w.expr(item)
		}
	case *ast.TupleLit:
		for _, item := range e.Elems {
			w.expr(item)
		}
	case *ast.IndexExpr:
		w.expr(e.Left)
		w.expr(e.Index)
	case *ast.PipeExpr:
		w.expr(e.Left)
		w.expr(e.Right)
	case *ast.TryExpr:
		w.expr(e.X)
	case *ast.MatchExpr:
		w.expr(e.Subject)
		if e.Try != nil {
			break
		}
		for _, arm := range e.Arms {
			var names []string
			for _, b := range ast.PatternBindings(arm.Pattern) {
				names = append(names, b.Name)
			}
			if len(w.scopes) > 0 {
				w.push(names...)
			}
			if arm.Guard != nil {
				w.expr(arm.Guard)
			}
			w.expr(arm.Body)
			if len(w.scopes) > 0 {
				w.pop()
			}
		}
	case *ast.IfStmt:
		w.stmt(e)
	case *ast.BlockExpr:
		w.block(e.Stmts)
	case *ast.MemberExpr:
		w.expr(e.Object)
	case *ast.MapLit:
		for _, v := range e.Vals {
			w.expr(v)
		}
	case *ast.UpdateExpr:
		w.expr(e.Base)
		for _, f := range e.Fields {
			w.expr(f.Value)
		}
	}
}
