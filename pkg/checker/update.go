package checker

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// Record update: `{ u | age: 21 }` is a copy of the struct u with the named
// fields replaced. The base has to be a struct; one of unknown type is let
// through and the runtime checks the fields. A sum type is refused: which
// variant a value is, is known only when it is taken apart, and the fields
// each variant has differ.
func (c *Checker) inferUpdate(e *ast.UpdateExpr) types.Type {
	base := c.inferValue(e.Base)
	c.rejectNoValue(e.Token.Pos, e.Base)
	var kt types.KittyType
	known := false
	switch t := c.completeType(types.Unwrap(base)).(type) {
	case types.KittyType:
		kt, known = t, true
	case types.SumType:
		c.addError(e.Token.Pos, "cannot update a value of %s, a %s with variants: an update copies a %s whose fields are known, so take the value apart with %s and build the variant you want",
			t.Name, c.term("kitty"), c.term("kitty"), c.term("peek"))
	case types.CollarType:
		c.addError(e.Token.Pos, "cannot update a value of %s: a %s wraps one value and has no fields to replace", t.Name, c.term("collar"))
	default:
		if !types.IsAny(t) {
			c.addError(e.Token.Pos, "an update copies a %s, but %s is %s", c.term("kitty"), ast.ExprString(e.Base), c.typeName(base))
		}
	}
	seen := map[string]bool{}
	for _, f := range e.Fields {
		valType := c.inferValue(f.Value)
		c.rejectNoValue(f.Pos, f.Value)
		if seen[f.Name] {
			c.addError(f.Pos, "field %s is updated twice", f.Name)
			continue
		}
		seen[f.Name] = true
		if !known {
			continue
		}
		var want types.Type
		found := false
		for _, kf := range kt.Fields {
			if kf.Name == f.Name {
				want, found = kf.Type, true
				break
			}
		}
		if !found {
			c.addError(f.Pos, "%s has no field %s", kt.Name, f.Name)
			continue
		}
		if valType != nil && !types.IsAny(valType) && want != nil && !types.IsAny(types.Unwrap(want)) && !c.assignable(want, valType) {
			c.addError(f.Pos, "Field %s of %s expects %s but got %s%s",
				f.Name, kt.Name, c.typeName(want), c.typeName(valType), c.poseNote(want, valType))
		}
	}
	if known {
		return kt
	}
	return types.AnyType{}
}

// Composition: `f >> g` is a function that gives g(f(x)), and `f << g` one that
// gives f(g(x)). The operand that runs first is f for >> and g for <<.
func (c *Checker) inferCompose(e *ast.BinaryExpr) types.Type {
	left := c.inferValue(e.Left)
	right := c.inferValue(e.Right)
	c.rejectNoValue(e.Token.Pos, e.Left)
	c.rejectNoValue(e.Token.Pos, e.Right)
	first, second := e.Left, e.Right
	firstType, secondType := left, right
	if e.Op == token.COMPOSE_L {
		first, second = second, first
		firstType, secondType = secondType, firstType
	}
	op := ">>"
	if e.Op == token.COMPOSE_L {
		op = "<<"
	}
	var fs [2]*types.FuncType
	ok := true
	for i, operand := range []struct {
		expr ast.Expr
		t    types.Type
	}{{first, firstType}, {second, secondType}} {
		switch t := types.Unwrap(operand.t).(type) {
		case types.FuncType:
			if len(t.Params) != 1 {
				c.addError(e.Token.Pos, "%s composes functions of one argument, but %s takes %d", op, ast.ExprString(operand.expr), len(t.Params))
				ok = false
				continue
			}
			fs[i] = &t
		default:
			if !types.IsAny(t) {
				c.addError(e.Token.Pos, "%s composes two functions, but %s is %s", op, ast.ExprString(operand.expr), c.typeName(operand.t))
				ok = false
			}
		}
	}
	if !ok {
		return types.AnyType{}
	}
	if fs[0] != nil && fs[0].MayFail {
		c.addError(e.Token.Pos, "%s may fail, so it cannot be composed with %s: handle the failure first, with ? or %s, in a function of your own",
			ast.ExprString(first), op, c.catchWord())
	}
	if fs[0] != nil && fs[1] != nil {
		mid, want := fs[0].Return, fs[1].Params[0]
		if mid != nil && want != nil && !types.IsAny(types.Unwrap(mid)) && !types.IsAny(types.Unwrap(want)) && !c.assignable(want, mid) {
			c.addError(e.Token.Pos, "cannot compose with %s: %s gives %s, but %s takes %s",
				op, ast.ExprString(first), c.typeName(mid), ast.ExprString(second), c.typeName(want))
		}
	}
	out := types.FuncType{Params: []types.Type{types.AnyType{}}, Return: types.AnyType{}}
	if fs[0] != nil {
		out.Params = fs[0].Params
		out.Effect = fs[0].Effect
	}
	if fs[1] != nil {
		out.Return = fs[1].Return
		out.MayFail = fs[1].MayFail
		out.NoValue = fs[1].NoValue
		out.NoResult = fs[1].NoResult
		out.Effect = out.Effect || fs[1].Effect
	}
	return out
}
