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
// The rules:
//
//   - a pure function or method may not call anything that has effects: an
//     effect builtin, a function, method or lambda whose type says it has
//     them, or a member of an imported package;
//   - a lambda that is not marked takes its effect from its body, so a lambda
//     that prints is a function with effects without being marked; the
//     violation surfaces where that function flows into something pure;
//   - a function with effects is not a pure function: it may not be passed
//     where a pure function type is wanted;
//   - the builtins that call the function they are given (map, filter, fold,
//     knead, decodeMap, decodeAndThen) take that function's effect: with a pure function the call is
//     pure, with one that has effects the call has effects itself;
//   - the top level and the tests are where effects happen, so both may
//     call whatever they like;
//   - a contract clause is a pure place.
//
// Calling a value whose type is not known (the gradual `any`) is allowed
// anywhere: nothing can be said about it, and refusing it would make every
// program that mixes typed and untyped code unwritable. It is the escape hatch
// of the gradual system, and the one place a pure function can reach an effect.
//
// Strict mode (WithStrict) closes it, on the principle that what cannot be
// shown to hold is refused. There, what cannot be shown to have no side effects
// counts as having them, and goes through noteEffect like any other effect:
//
//   - calling a value whose type is not known (a name, a member, a pipe's
//     right-hand side, a function handed to map, filter and the like) is an
//     effect, so a pure function, method or contract clause may not do it, and
//     a lambda that does becomes a lambda with effects;
//   - calling a method of a Go value is an effect, as a member of an imported
//     package already is;
//   - a value whose type is not known may not stand where a pure function type
//     is wanted (an argument, a binding's value, a result, a field, an element
//     of a list or dict written out), since it could be a function with
//     effects; nor may a builtin that has them. The same goes for a type that
//     holds a pure function inside it (a list, an Option, a tuple, a struct
//     with a function field, a function that returns one).
//
// The way out is to give the value a type (read it with a decoder), or to
// declare the function as having effects. Outside strict mode nothing here
// applies.

// effectBuiltin reports whether a call of the builtin of that canonical name
// has effects: one rated impure.
func effectBuiltin(canon string) bool {
	b, ok := builtins.Lookup(canon)
	return ok && b.Purity == builtins.Impure
}

// callbackBuiltins call the function they are given, and have its effect.
var callbackBuiltins = map[string]bool{
	"lick": true, "picky": true, "curl": true, "knead": true, "stalk": true,
	"taste_map": true, "taste_map2": true, "taste_map3": true, "taste_map4": true, "taste_map5": true,
	"taste_map6": true, "taste_map7": true, "taste_map8": true, "taste_then": true,
}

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
		if prefix != "" && dialect.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// declEffect reports whether a declared function has effects: it is
// marked so, or it is a test.
func (c *Checker) declEffect(fn *ast.FuncStmt) bool {
	return fn.Effect || c.isEffectName(fn.Name)
}

// noteEffect says that the code being checked does what, which has effects.
// Where that is not allowed it is an error; in a lambda that is not marked it
// is what makes the lambda a function with effects.
func (c *Checker) noteEffect(pos token.Position, what string) {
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

// effectfulMember answers the package a member expression reaches when
// that package's members have effects.
func (c *Checker) effectfulMember(m *ast.MemberExpr) (string, bool) {
	obj, ok := m.Object.(*ast.Ident)
	if !ok || c.bound(obj.Name) {
		return "", false
	}
	if _, ok := c.info.ImportNames[obj.Name]; !ok {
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

// decodeWord is how the dialect writes the builtin that reads a value of no
// known type with a decoder: taste, or decode.
func (c *Checker) decodeWord() string {
	if c.dialect != nil {
		if name, ok := c.dialect.BuiltinName("taste"); ok {
			return name
		}
	}
	return "taste"
}

// noteUnknownCall notes, in strict mode, the call of name, a value whose type
// is not known: nothing says it has no side effects.
func (c *Checker) noteUnknownCall(pos token.Position, name string) {
	if !c.strict {
		return
	}
	c.noteEffect(pos, fmt.Sprintf("call %s, whose type is not known, so it cannot be shown to have no side effects (give it a type, for instance by reading it with %s)", name, c.decodeWord()))
}

// noteGoMethodCall notes, in strict mode, the call of a method of a Go value:
// the checker cannot see what Go code does.
func (c *Checker) noteGoMethodCall(pos token.Position, name string) {
	if !c.strict {
		return
	}
	c.noteEffect(pos, fmt.Sprintf("call %s, a method of a Go value, which cannot be shown to have no side effects", name))
}

// isUnknownValue reports whether arg is a value whose type is not known.
func (c *Checker) isUnknownValue(arg ast.Expr) bool {
	if arg == nil {
		return false
	}
	if t := c.typeOf(arg); t == nil || !types.IsAny(types.Unwrap(t)) {
		return false
	}
	// Any expression of no known type is unknown (an if or a match whose
	// branches are unknown, a call, a member, ...): what is not shown to be
	// pure is not. A name that is not bound is an error of its own.
	if a, ok := arg.(*ast.Ident); ok {
		return c.bound(a.Name)
	}
	return true
}

// argText is how a message names an argument: as it is written, or "the
// value" for one too large to write out (an if, a match, a block).
func (c *Checker) argText(arg ast.Expr) string {
	s := ast.ExprStringIn(arg, c.dialect)
	if strings.Contains(s, "…") {
		return "the value"
	}
	return s
}

// noteUnknownArg notes, in strict mode, a value whose type is not known handed
// to a builtin that calls it.
func (c *Checker) noteUnknownArg(arg ast.Expr, what string) {
	if !c.strict || !c.isUnknownValue(arg) {
		return
	}
	c.noteEffect(arg.Pos(), fmt.Sprintf("%s %s, whose type is not known, so it cannot be shown to have no side effects (give it a type, for instance by reading it with %s)", what, c.argText(arg), c.decodeWord()))
}

// checkUnknownFuncArg refuses, in strict mode, a value whose type is not known
// where a pure function type is wanted: it could be a function with effects,
// and the function that takes it would call it believing it pure.
func (c *Checker) checkUnknownFuncArg(i int, arg ast.Expr, param types.Type) {
	c.checkUnknownFuncSlot(fmt.Sprintf("Argument %d", i+1), "parameter", arg, param)
}

// checkUnknownFuncSlot is checkUnknownFuncArg for any place a value is held to
// a type: slot names it in a message ("the binding f", "the result of pick",
// "field f of Box") and noun says what to declare with effects instead
// ("parameter", "binding", "result", "field"). A list or dict written out is
// held to its element type, item by item. Only a pure function type counts: a
// type that has effects accepts anything. A value of no known type is also
// refused where the type merely holds a pure function (see containsPureFunc),
// since taking it apart would give a function believed pure.
func (c *Checker) checkUnknownFuncSlot(slot, noun string, arg ast.Expr, want types.Type) {
	if !c.strict || arg == nil || want == nil {
		return
	}
	switch t := types.Unwrap(want).(type) {
	case types.ListType:
		if lit, ok := arg.(*ast.ListLit); ok {
			for _, item := range lit.Items {
				c.checkUnknownFuncSlot("an element of "+slot, noun, item, t.Elem)
			}
			return
		}
	case types.MapType:
		if lit, ok := arg.(*ast.MapLit); ok {
			for _, v := range lit.Vals {
				c.checkUnknownFuncSlot("a value of "+slot, noun, v, t.Val)
			}
			return
		}
	}
	ft, ok := types.Unwrap(want).(types.FuncType)
	if !ok || ft.Effect {
		// Not itself a pure function type: a value of no known type is still
		// refused where the type holds a pure function somewhere inside, and
		// so is one whose type is only partly known.
		if c.isUnknownValue(arg) {
			if c.containsPureFunc(want, map[string]bool{}) {
				c.addError(arg.Pos(), "%s: %s has no known type, so it cannot be shown to hold only pure functions of type %s; give it a type, for instance by reading it with %s",
					slot, c.argText(arg), c.typeName(want), c.decodeWord())
			}
		} else if c.hidesPureFunc(want, c.typeOf(arg)) {
			c.addError(arg.Pos(), "%s: %s holds values of no known type, so it cannot be shown to hold only pure functions of type %s; give it a type, for instance by reading it with %s",
				slot, c.argText(arg), c.typeName(want), c.decodeWord())
		}
		return
	}
	// A builtin that has effects has no function type to compare, so it is
	// not caught by the check of the arguments' types.
	if id, isIdent := arg.(*ast.Ident); isIdent && c.info.BuiltinRefs[id] && effectBuiltin(c.canon(id.Name)) {
		c.addError(arg.Pos(), "%s: expected %s but got %s, which has side effects%s",
			slot, c.typeName(ft), id.Name, c.effectNote(ft, types.FuncType{Effect: true}))
		return
	}
	if !c.isUnknownValue(arg) {
		// A function whose result is not known could hand back a function
		// with effects where this type promises a pure one. Its parameters
		// are not looked at: what it is given is the caller's to know.
		if got, isFunc := types.Unwrap(c.typeOf(arg)).(types.FuncType); isFunc && ft.Return != nil && got.Return != nil &&
			c.hidesPureFunc(ft.Return, got.Return) {
			c.addError(arg.Pos(), "%s: %s gives back a value of no known type, so it cannot be shown to be a pure function of type %s; give its result a type",
				slot, c.argText(arg), c.typeName(want))
		}
		return
	}
	c.addError(arg.Pos(), "%s: %s has no known type, so it cannot be shown to be a pure function of type %s; give it a type, for instance by reading it with %s, or declare the %s as %s",
		slot, c.argText(arg), c.typeName(want), c.decodeWord(), noun, c.typeName(types.FuncType{Params: ft.Params, Return: ft.Return, Effect: true}))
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
		} else if c.bound(r.Name) && types.IsAny(types.Unwrap(t)) {
			c.noteUnknownCall(r.Token.Pos, r.Name)
		}
	case *ast.MemberExpr:
		if name, ok := c.effectfulMember(r); ok {
			c.noteEffect(r.Token.Pos, fmt.Sprintf("call %s, which has side effects", name))
		} else if _, ok := goOwnerOf(c.typeOf(r.Object)); ok {
			c.noteGoMethodCall(r.Token.Pos, ast.ExprStringIn(r, c.dialect))
		} else if t != nil && types.IsAny(types.Unwrap(t)) {
			c.noteUnknownCall(r.Token.Pos, ast.ExprStringIn(r, c.dialect))
		}
	case *ast.CallExpr:
	default:
		if t != nil && types.IsAny(types.Unwrap(t)) {
			c.noteUnknownCall(e.Pos(), ast.ExprStringIn(e, c.dialect))
		}
	}
}

// isEffectValue reports whether an argument is a function that has effects,
// and what gave it them when that is known.
func (c *Checker) isEffectValue(arg ast.Expr) (reason string, ok bool) {
	if id, isIdent := arg.(*ast.Ident); isIdent && c.info.BuiltinRefs[id] && effectBuiltin(c.canon(id.Name)) {
		return id.Name + " has side effects", true
	}
	ft, isFunc := types.Unwrap(c.typeOf(arg)).(types.FuncType)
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

// noteCallbackEffects notes the effect of a call of a builtin that calls the
// function it is given: if that function has effects, so does the call.
func (c *Checker) noteCallbackEffects(e *ast.CallExpr, canon, written string) {
	if !callbackBuiltins[canon] {
		return
	}
	for _, arg := range c.callArgs(e) {
		if _, ok := c.isEffectValue(arg); ok {
			c.noteEffect(e.Token.Pos, fmt.Sprintf("call %s with a function that has side effects", written))
			return
		}
	}
	if !c.strict {
		return
	}
	// The function they call is the first argument of a decoder builtin
	// (decodeMap(f, d), decodeAndThen(f, d)) and the last of the others
	// (map(xs, f), fold(xs, init, f)).
	if args := c.callArgs(e); len(args) > 0 {
		fn := args[len(args)-1]
		if strings.HasPrefix(canon, "taste_") {
			fn = args[0]
		}
		if id, ok := fn.(*ast.Ident); !ok || !c.info.BuiltinRefs[id] {
			c.noteUnknownArg(fn, "call "+written+" with")
		}
	}
}

// effectNote explains, for a message, why a function type does not fit another
// one that has no effects.
func (c *Checker) effectNote(dst, src types.FuncType) string {
	return fmt.Sprintf(" (the function has side effects, which %s does not allow; declare the type as %s)",
		c.typeName(dst), c.typeName(types.FuncType{Params: dst.Params, Return: dst.Return, Effect: true}))
}

// containsPureFunc reports whether t is, or holds anywhere inside it, a
// function type that has no effects: a list or dict of them, a type argument,
// a tuple member, a field of a kitty or a variant, or the parameters or result
// of a function type. Type variables and unknown types hold nothing. seen
// guards a recursive type: the type arguments of a kitty, a sum or a collar are
// always looked at (they are finite), but its fields and variants are expanded
// once per declaration name, not per instantiation, since a generic type can
// instantiate itself with ever larger arguments (Nest[T] holding
// List[Nest[List[T]]]). A pure function introduced through a type argument is
// found through the arguments.
func (c *Checker) containsPureFunc(t types.Type, seen map[string]bool) bool {
	switch tt := c.completeType(types.Unwrap(t)).(type) {
	case types.FuncType:
		if !tt.Effect {
			return true
		}
		for _, p := range tt.Params {
			if c.containsPureFunc(p, seen) {
				return true
			}
		}
		return tt.Return != nil && c.containsPureFunc(tt.Return, seen)
	case types.ListType:
		return c.containsPureFunc(tt.Elem, seen)
	case types.MapType:
		return c.containsPureFunc(tt.Val, seen)
	case types.DecoderType:
		return c.containsPureFunc(tt.Elem, seen)
	case types.TupleType:
		for _, e := range tt.Elems {
			if c.containsPureFunc(e, seen) {
				return true
			}
		}
	case types.CollarType:
		if !seen["collar "+tt.Name] {
			seen["collar "+tt.Name] = true
			return c.containsPureFunc(tt.Underlying, seen)
		}
	case types.KittyType:
		for _, a := range tt.Args {
			if c.containsPureFunc(a, seen) {
				return true
			}
		}
		if seen["kitty "+tt.Name] {
			return false
		}
		seen["kitty "+tt.Name] = true
		for _, f := range tt.Fields {
			if c.containsPureFunc(f.Type, seen) {
				return true
			}
		}
	case types.SumType:
		for _, a := range tt.Args {
			if c.containsPureFunc(a, seen) {
				return true
			}
		}
		if seen["sum "+tt.Name] {
			return false
		}
		seen["sum "+tt.Name] = true
		for _, v := range tt.Variants {
			for _, f := range v.Fields {
				if c.containsPureFunc(f.Type, seen) {
					return true
				}
			}
		}
	}
	return false
}

// hidesPureFunc reports whether a value of type got, only partly unknown,
// hides a pure function where want holds one: walking both types together, at
// some position want is or holds a pure function type (see containsPureFunc)
// and got is of no known type. A wholly unknown value is the caller's case.
func (c *Checker) hidesPureFunc(want, got types.Type) bool {
	return c.hides(want, got, 0)
}

// maxHideDepth bounds the walk of hides; the types it walks are finite, but a
// bound keeps a pathological one from costing much.
const maxHideDepth = 32

func (c *Checker) hides(want, got types.Type, depth int) bool {
	if want == nil || got == nil || depth > maxHideDepth {
		return false
	}
	want, got = types.Unwrap(want), types.Unwrap(got)
	if types.IsAny(got) {
		return c.containsPureFunc(want, map[string]bool{})
	}
	switch w := c.completeType(want).(type) {
	case types.ListType:
		if g, ok := c.completeType(got).(types.ListType); ok {
			return c.hides(w.Elem, g.Elem, depth+1)
		}
	case types.MapType:
		if g, ok := c.completeType(got).(types.MapType); ok {
			return c.hides(w.Val, g.Val, depth+1)
		}
	case types.DecoderType:
		if g, ok := c.completeType(got).(types.DecoderType); ok {
			return c.hides(w.Elem, g.Elem, depth+1)
		}
	case types.TupleType:
		if g, ok := c.completeType(got).(types.TupleType); ok && len(g.Elems) == len(w.Elems) {
			return c.hidesAll(w.Elems, g.Elems, depth)
		}
	case types.FuncType:
		if g, ok := c.completeType(got).(types.FuncType); ok {
			if c.hidesAll(w.Params, g.Params, depth) {
				return true
			}
			return w.Return != nil && g.Return != nil && c.hides(w.Return, g.Return, depth+1)
		}
	case types.KittyType:
		if g, ok := c.completeType(got).(types.KittyType); ok && g.Name == w.Name {
			return c.hidesAll(w.Args, g.Args, depth)
		}
	case types.SumType:
		if g, ok := c.completeType(got).(types.SumType); ok && g.Name == w.Name {
			return c.hidesAll(w.Args, g.Args, depth)
		}
	}
	return false
}

// hidesAll is hides for two lists of types, position by position.
func (c *Checker) hidesAll(want, got []types.Type, depth int) bool {
	for i := 0; i < len(want) && i < len(got); i++ {
		if c.hides(want[i], got[i], depth+1) {
			return true
		}
	}
	return false
}
