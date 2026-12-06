package linter

import (
	"slices"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
)

// UnusedVarRule detects variables that are declared but never referenced.
type UnusedVarRule struct{}

func (r *UnusedVarRule) Name() string { return "unused-var" }

type varEntry struct {
	pos  token.Position
	name string
	used bool
}

type unusedScope struct {
	vars map[string]*varEntry
}

func (r *UnusedVarRule) Check(prog *ast.Program, report func(Diagnostic)) {
	v := &unusedChecker{rule: r.Name(), report: report}
	v.pushScope()
	// First pass: register top-level function names so calls count as references
	for _, stmt := range prog.Stmts {
		if fn, ok := stmt.(*ast.FuncStmt); ok {
			v.define(fn.Name, fn.Token.Pos)
			v.markUsed(fn.Name) // function definitions are always "used"
		}
	}
	for _, stmt := range prog.Stmts {
		v.checkStmt(stmt)
	}
	v.reportUnused()
	v.popScope()
}

type unusedChecker struct {
	rule   string
	report func(Diagnostic)
	scopes []unusedScope
}

func (c *unusedChecker) pushScope() {
	c.scopes = append(c.scopes, unusedScope{vars: make(map[string]*varEntry)})
}

func (c *unusedChecker) popScope() {
	c.scopes = c.scopes[:len(c.scopes)-1]
}

func (c *unusedChecker) define(name string, pos token.Position) {
	scope := c.scopes[len(c.scopes)-1]
	if prev, ok := scope.vars[name]; ok && !prev.used && prev.name != "_" {
		c.report(Diagnostic{
			Pos:      prev.pos,
			Severity: Warning,
			Rule:     c.rule,
			Message:  "variable \"" + prev.name + "\" is declared but never used",
		})
	}
	scope.vars[name] = &varEntry{pos: pos, name: name}
}

func (c *unusedChecker) markUsed(name string) {
	for _, scope := range slices.Backward(c.scopes) {
		if v, ok := scope.vars[name]; ok {
			v.used = true
			return
		}
	}
}

func (c *unusedChecker) reportUnused() {
	scope := c.scopes[len(c.scopes)-1]
	for _, v := range scope.vars {
		if !v.used && v.name != "_" {
			c.report(Diagnostic{
				Pos:      v.pos,
				Severity: Warning,
				Rule:     c.rule,
				Message:  "variable \"" + v.name + "\" is declared but never used",
			})
		}
	}
}

func (c *unusedChecker) checkStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.VarStmt:
		c.checkExpr(s.Value)
		c.define(s.Name, s.Token.Pos)
	case *ast.DestructStmt:
		c.checkExpr(s.Value)
		for _, b := range ast.PatternBindings(s.Pattern) {
			c.define(b.Name, b.Token.Pos)
		}
	case *ast.FuncStmt:
		c.pushScope()
		// Parameters are not checked for unused (caller provides them)
		for _, p := range s.Params {
			c.define(p.Name, s.Token.Pos)
			c.markUsed(p.Name)
		}
		for _, stmt := range s.Body {
			c.checkStmt(stmt)
		}
		c.reportUnused()
		c.popScope()
	case *ast.IfStmt:
		c.checkExpr(s.Condition)
		c.pushScope()
		for _, stmt := range s.Body {
			c.checkStmt(stmt)
		}
		c.reportUnused()
		c.popScope()
		if len(s.ElseBody) > 0 {
			c.pushScope()
			for _, stmt := range s.ElseBody {
				c.checkStmt(stmt)
			}
			c.reportUnused()
			c.popScope()
		}
	case *ast.ReturnStmt:
		if s.Value != nil {
			c.checkExpr(s.Value)
		}
	case *ast.ExprStmt:
		c.checkExpr(s.Expr)
	case *ast.FetchStmt:
		// no-op
	}
}

func (c *unusedChecker) checkExpr(expr ast.Expr) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ast.Ident:
		c.markUsed(e.Name)
	case *ast.UnaryExpr:
		c.checkExpr(e.Right)
	case *ast.BinaryExpr:
		c.checkExpr(e.Left)
		c.checkExpr(e.Right)
	case *ast.CallExpr:
		c.checkExpr(e.Fn)
		for _, arg := range e.Args {
			c.checkExpr(arg)
		}
	case *ast.LambdaExpr:
		c.pushScope()
		for _, p := range e.Params {
			c.define(p.Name, e.Token.Pos)
			c.markUsed(p.Name)
		}
		if e.Body != nil {
			c.checkExpr(e.Body)
		}
		for _, stmt := range e.Block {
			c.checkStmt(stmt)
		}
		c.reportUnused()
		c.popScope()
	case *ast.ListLit:
		for _, item := range e.Items {
			c.checkExpr(item)
		}
	case *ast.TupleLit:
		for _, item := range e.Elems {
			c.checkExpr(item)
		}
	case *ast.IndexExpr:
		c.checkExpr(e.Left)
		c.checkExpr(e.Index)
	case *ast.PipeExpr:
		c.checkExpr(e.Left)
		c.checkExpr(e.Right)
	case *ast.TryExpr:
		c.checkExpr(e.X)
	case *ast.MatchExpr:
		c.checkExpr(e.Subject)
		if e.Try != nil {
			break
		}
		for _, arm := range e.Arms {
			// An arm's bindings are its own: a guard or body naming one does
			// not use a variable of that name outside. They are not reported
			// themselves, as a parameter is not.
			c.pushScope()
			c.checkPattern(arm.Pattern)
			if arm.Guard != nil {
				c.checkExpr(arm.Guard)
			}
			c.checkExpr(arm.Body)
			c.popScope()
		}
	case *ast.IfStmt:
		// An if written as a value is the same if.
		c.checkStmt(e)
	case *ast.BlockExpr:
		c.pushScope()
		for _, stmt := range e.Stmts {
			c.checkStmt(stmt)
		}
		c.reportUnused()
		c.popScope()
	case *ast.MemberExpr:
		c.checkExpr(e.Object)
	case *ast.UpdateExpr:
		c.checkExpr(e.Base)
		for _, f := range e.Fields {
			c.checkExpr(f.Value)
		}
	case *ast.MapLit:
		for _, k := range e.Keys {
			c.checkExpr(k)
		}
		for _, v := range e.Vals {
			c.checkExpr(v)
		}
	}
}

// checkPattern visits a pattern in the order it is written: the expressions
// it compares against use whatever they name at that point, and each binding
// takes its name from there on, so P(same(x), x) uses an outer x before
// binding its own.
func (c *unusedChecker) checkPattern(p ast.Pattern) {
	switch q := p.(type) {
	case *ast.BindPattern:
		c.define(q.Name, q.Token.Pos)
		c.markUsed(q.Name)
	case *ast.LiteralPattern:
		c.checkExpr(q.Value)
	case *ast.RangePattern:
		c.checkExpr(q.Low)
		c.checkExpr(q.High)
	case *ast.ConstructorPattern:
		for _, a := range q.Args {
			c.checkPattern(a)
		}
	case *ast.ListPattern:
		for _, a := range q.Elems {
			c.checkPattern(a)
		}
		if q.Rest != nil {
			c.checkPattern(q.Rest)
		}
	case *ast.TuplePattern:
		for _, a := range q.Elems {
			c.checkPattern(a)
		}
	}
}
