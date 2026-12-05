package checker

import (
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/builtins"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// Effects.
//
// A function, a method or a lambda is either pure or marked as having effects
// (meow: `pounce meow`, `pounce paw`; whisker: `effect fn`). The marker is part
// of a function's type, so that passing a function around does not lose it.
//
// The rules below are enforced only when strict effects are on
// (SetStrictEffects); with them off the markers are read and recorded and
// nothing more is refused. With them on:
//
//   - a pure function or method may not call anything that has effects: an
//     effect builtin, a function, method or lambda whose type says it has
//     them, or a member of an imported package;
//   - a lambda that is not marked takes its effect from its body, so a lambda
//     that prints is a function with effects without being marked; the
//     violation surfaces where that function flows into something pure;
//   - a function with effects is not a pure function: it may not be passed
//     where a pure function type is wanted, nor to the builtins that call the
//     function they are given as a pure one (map, filter, fold, flat_map);
//   - the top level and the tests are where effects happen, so both may
//     call whatever they like;
//   - a contract clause is a pure place.
//
// Calling a value whose type is not known (the gradual `any`) is allowed
// anywhere: nothing can be said about it, and refusing it would make every
// program that mixes typed and untyped code unwritable. It is the escape hatch
// of the gradual system, and the one place a pure function can reach an effect.

// effectBuiltin reports whether a call of the builtin of that canonical name
// has effects: one rated impure, or not rated at all (the test assertions).
func effectBuiltin(canon string) bool {
	b, ok := builtins.Lookup(canon)
	return ok && b.Purity != builtins.Pure
}

// pureCallbackBuiltins call the function they are given as a pure one.
var pureCallbackBuiltins = map[string]bool{"lick": true, "picky": true, "curl": true, "flat_map": true}

// effectWord is the dialect's word for the marker: pounce, or effect.
func (c *Checker) effectWord() string { return c.term("pounce") }

// effectFn is how the dialect writes a function that has effects: pounce
// meow, or effect fn.
func (c *Checker) effectFn() string { return c.effectWord() + " " + c.term("meow") }

// isEffectName reports whether a function's name marks it as an entry the
// test runner calls: a test, a property, a fuzz target or an example. They
// have effects without being marked.
func (c *Checker) isEffectName(name string) bool {
	d := dialect.Meow
	if c.dialect != nil {
		d = c.dialect
	}
	for _, prefix := range []string{d.Prefixes.Test, d.Prefixes.Prop, d.Prefixes.Fuzz, d.Prefixes.Output} {
		if prefix != "" && strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// declEffect reports whether a declared function or method has effects: it is
// marked so, or (under strict effects) it is a test.
func (c *Checker) declEffect(fn *ast.FuncStmt) bool {
	return fn.Effect || (c.strictEffects && c.isEffectName(fn.Name))
}

// methodSignature is the function type a method declaration makes.
func (c *Checker) methodSignature(m *ast.FuncStmt) types.FuncType {
	ft := c.signatureOf(m.Params, m.ReturnType)
	ft.Effect = c.declEffect(m)
	return ft
}

// noteEffect says that the code being checked does what, which has effects.
// Where that is not allowed it is an error; in a lambda that is not marked it
// is what makes the lambda a function with effects.
func (c *Checker) noteEffect(pos token.Position, what string) {
	if !c.strictEffects {
		return
	}
	f := c.fn
	switch {
	case f != nil && f.lambda:
		if !f.markedEffect && !f.effect {
			f.effect, f.effectReason = true, what
		}
	case c.inContractClause:
		c.addError(pos, "a contract clause must be pure, so it cannot %s", what)
	case f != nil && f.pure:
		c.addError(pos, "%s %s is pure, so it cannot %s; declare it as %s to let it have side effects", f.kind, f.name, what, c.effectFn())
	}
}

// packageHasEffects reports whether a member of the package of that import
// path has effects: a Go package's does, and so do meow's own that reach the
// world (file, http, clock, random, env). Only json is pure.
func packageHasEffects(path string, isGo bool) bool {
	return isGo || path != "json"
}

// effectfulMember answers the package a member expression reaches when
// that package's members have effects.
func (c *Checker) effectfulMember(m *ast.MemberExpr) (string, bool) {
	obj, ok := m.Object.(*ast.Ident)
	if !ok || c.bound(obj.Name) {
		return "", false
	}
	path, ok := c.info.ImportNames[obj.Name]
	if !ok || !packageHasEffects(path, c.goImports[obj.Name]) {
		return "", false
	}
	return obj.Name + "." + m.Member, true
}

// noteCallEffects looks at the call of a function of type ft that has every
// argument it needs, and notes its effects, if it has any.
func (c *Checker) noteCallEffects(e *ast.CallExpr, ft types.FuncType, calleeName string) {
	if !ft.Effect {
		return
	}
	if calleeName == "" {
		calleeName = ast.ExprString(e.Fn)
	}
	c.noteEffect(e.Token.Pos, fmt.Sprintf("call %s, which has side effects", calleeName))
}

// noteBareCall is noteCallEffects for a name that a pipe calls without
// writing a call: `x |=| nya`.
func (c *Checker) noteBareCall(e ast.Expr, t types.Type) {
	switch r := e.(type) {
	case *ast.Ident:
		if c.reachesBuiltin(r.Name) {
			if effectBuiltin(c.canon(r.Name)) {
				c.noteEffect(r.Token.Pos, fmt.Sprintf("call %s, which has side effects", r.Name))
			}
			return
		}
		if ft, ok := types.Unwrap(t).(types.FuncType); ok && ft.Effect && len(ft.Params) <= 1 {
			c.noteEffect(r.Token.Pos, fmt.Sprintf("call %s, which has side effects", r.Name))
		}
	case *ast.MemberExpr:
		if name, ok := c.effectfulMember(r); ok {
			c.noteEffect(r.Token.Pos, fmt.Sprintf("call %s, which has side effects", name))
		}
	}
}

// isEffectValue reports whether an argument is a function that has effects,
// and what gave it them when that is known.
func (c *Checker) isEffectValue(arg ast.Expr) (reason string, ok bool) {
	if id, isIdent := arg.(*ast.Ident); isIdent && c.info.BuiltinRefs[id] && effectBuiltin(c.canon(id.Name)) {
		return id.Name + " has side effects", true
	}
	ft, isFunc := types.Unwrap(c.info.ExprTypes[arg]).(types.FuncType)
	if !isFunc || !ft.Effect {
		return "", false
	}
	if lam, isLambda := arg.(*ast.LambdaExpr); isLambda {
		if why := c.lambdaEffects[lam]; why != "" {
			return "it can " + why, true
		}
		return "it is marked " + c.effectWord(), true
	}
	return "it has side effects", true
}

// checkPureCallbacks refuses a function with effects given to a builtin that
// calls it as a pure one. each is the builtin that takes them.
func (c *Checker) checkPureCallbacks(e *ast.CallExpr, canon, written string) {
	if !c.strictEffects || !pureCallbackBuiltins[canon] {
		return
	}
	for _, arg := range c.callArgs(e) {
		if why, ok := c.isEffectValue(arg); ok {
			c.addError(arg.Pos(), "%s takes a pure function, but %s; use each for a function that has side effects", written, why)
		}
	}
}

// effectNote explains, for a message, why a function type does not fit another
// one that has no effects.
func (c *Checker) effectNote(dst, src types.FuncType) string {
	return fmt.Sprintf(" (the function has side effects, which %s does not allow; declare the type as %s)",
		c.typeName(dst), c.typeName(types.FuncType{Params: dst.Params, Return: dst.Return, MayFail: dst.MayFail, NoValue: dst.NoValue, NoResult: dst.NoResult, Effect: true}))
}
