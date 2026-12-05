package checker

import (
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// isUnit reports whether t is the type of what has no value.
func isUnit(t types.Type) bool {
	_, ok := types.Unwrap(t).(types.UnitType)
	return ok
}

// ifValueForm names an if written as a value in the program's own words.
func (c *Checker) ifValueForm() string {
	word := c.term("sniff")
	article := "a"
	if strings.ContainsRune("aeiou", rune(word[0])) {
		article = "an"
	}
	return article + " " + word + " that is a value"
}

// checkCondition checks the condition of an if, which is a bool.
func (c *Checker) checkCondition(s *ast.IfStmt) {
	condType := types.Unwrap(c.inferValue(s.Condition))
	c.rejectNoValue(s.Token.Pos, s.Condition)
	if !types.IsAny(condType) {
		if _, ok := condType.(types.BoolType); !ok {
			c.addError(s.Token.Pos, "Condition must be bool, got %s", condType)
		}
	}
}

// noElseMessage is what is said of an if with no else where a value is wanted.
func (c *Checker) noElseMessage() string {
	other := c.term("scratch")
	article := "a"
	if strings.ContainsRune("aeiou", rune(other[0])) {
		article = "an"
	}
	return c.term("sniff") + " without " + other + " has no value; add " + article + " " + other + " branch"
}

// reportMissingReturn says that a function or method that declares a result
// does not give one on every path. When the path that falls short is an if
// whose value was meant to be the result, the missing else is what to say.
func (c *Checker) reportMissingReturn(pos token.Position, kind, name string, ret types.Type, body []ast.Stmt) {
	if n := len(body); n > 0 {
		if ife, ok := body[n-1].(*ast.IfStmt); ok && len(ife.ElseBody) == 0 && len(ife.Body) > 0 {
			if _, isExpr := ife.Body[len(ife.Body)-1].(*ast.ExprStmt); isExpr {
				c.addError(ife.Token.Pos, "%s", c.noElseMessage())
				return
			}
		}
	}
	c.addError(pos, "%s %s declares return type %s but does not return on all paths", kind, name, c.typeName(ret))
}

// inferIfExpr gives the type of an if used as a value: the type its two
// branches share. A branch that may fail and one that gives the value make a
// result, as two returns of them would. An if with no else has no value, so
// what its branch gives must be nothing.
func (c *Checker) inferIfExpr(e *ast.IfStmt) types.Type {
	c.checkCondition(e)
	thenT := c.lazily(func() types.Type { return c.inferBranch(e.Body) })
	if len(e.ElseBody) == 0 {
		if !types.IsAny(thenT) && !isUnit(thenT) {
			if _, isNil := types.Unwrap(thenT).(types.NilType); !isNil {
				c.addError(e.Token.Pos, "%s", c.noElseMessage())
			}
		}
		return types.UnitType{}
	}
	elseT := c.lazily(func() types.Type { return c.inferBranch(e.ElseBody) })
	return c.joinBranches(e, thenT, elseT)
}

// inferBranch checks the statements of a branch of an if used as a value and
// gives the type of its last expression. A branch that ends in anything else
// has no value.
func (c *Checker) inferBranch(stmts []ast.Stmt) types.Type {
	c.pushScope()
	defer c.popScope()
	c.inIfValue++
	defer func() { c.inIfValue-- }()
	for _, stmt := range stmts {
		if nested, ok := stmt.(*ast.FuncStmt); ok {
			c.define(nested.Name, c.funcSignatureType(nested))
		}
	}
	var t types.Type = types.UnitType{}
	c.badIfBranch = false
	for i, stmt := range stmts {
		if es, ok := stmt.(*ast.ExprStmt); ok && i == len(stmts)-1 {
			t = c.inferExpr(es.Expr)
			c.requireMayFailInHandler(es.Expr)
			continue
		}
		c.checkStmt(stmt)
	}
	if c.badIfBranch {
		// A bring was refused in it; one message about it is enough.
		c.badIfBranch = false
		return types.AnyType{}
	}
	return t
}

// joinBranches is the type of an if whose branches have types a and b.
func (c *Checker) joinBranches(e *ast.IfStmt, a, b types.Type) types.Type {
	if types.IsAny(a) || types.IsAny(b) {
		return types.AnyType{}
	}
	if a.Equals(b) {
		return a
	}
	av, afails := successOf(a)
	bv, bfails := successOf(b)
	if afails || bfails {
		switch {
		case av == nil:
			return types.ResultType{Value: bv}
		case bv == nil:
			return types.ResultType{Value: av}
		case av.Equals(bv):
			return types.ResultType{Value: av}
		}
	}
	c.addError(e.Token.Pos, "Branches of the %s have inconsistent types: %s vs %s",
		c.term("sniff"), c.typeName(a), c.typeName(b))
	return types.AnyType{}
}

// successOf splits a branch's type into the value it gives and whether it may
// be a failure instead: an error value is a failure with no value of its own.
func successOf(t types.Type) (value types.Type, fails bool) {
	switch u := types.Unwrap(t).(type) {
	case types.ResultType:
		return u.Value, true
	case types.FurballType:
		return nil, true
	}
	return t, false
}
