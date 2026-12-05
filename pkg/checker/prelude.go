package checker

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/types"
)

// This file is the checker's half of the predeclared types Option[T] and
// Result[T, E]; see pkg/prelude. Both are sums like any the program declares,
// with one exception that keeps the failures the language already has: a
// Result whose error type is `error` is the type `T | error`, and a value of
// it is the success value or a failure, not a variant. So
//
//   - Result[T, error] written as a type is a result (types.ResultType), the
//     same type `T | error` is;
//   - Ok(v) and Err(e) returned from a function that may fail are the value v
//     and the failure of e, rewritten to `v` and `err(e)` in the tree;
//   - Ok(p) and Err(p) as patterns over such a result match a value that is
//     not a failure and a failure (ConstructorPattern.Failure).
//
// A Result with any other error type is an ordinary sum.

// isPredeclared reports whether name, as a type or a constructor, is the
// predeclared one and not something the program declared in its place.
func (c *Checker) isPredeclared(name string) bool { return c.predeclared[name] }

// failureResult answers the result type of `Result[T, error]` when t writes
// that, and false for any other use of a name.
func (c *Checker) failureResult(t *ast.NamedType) (types.ResultType, bool) {
	if t.Name != prelude.Result || !c.isPredeclared(prelude.Result) || len(t.Args) != 2 {
		return types.ResultType{}, false
	}
	if _, ok := t.Args[1].(*ast.BasicType); !ok {
		return types.ResultType{}, false
	}
	if _, isErr := c.resolveTypeExpr(t.Args[1]).(types.FurballType); !isErr {
		return types.ResultType{}, false
	}
	return types.ResultType{Value: c.resolveTypeExpr(t.Args[0])}, true
}

// failureCtor reports whether a call is Ok(...) or Err(...) of the
// predeclared Result, by which name.
func (c *Checker) failureCtor(e ast.Expr) (*ast.CallExpr, string, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return nil, "", false
	}
	ident, ok := call.Fn.(*ast.Ident)
	if !ok || (ident.Name != prelude.Ok && ident.Name != prelude.Err) {
		return nil, "", false
	}
	if !c.isPredeclared(ident.Name) || !c.reachesConstructor(ident.Name) {
		return nil, "", false
	}
	return call, ident.Name, true
}

// returnFailureForm checks a return of Ok(v) or Err(e) from a function that
// declares `T | error`, and reports whether the statement was one. Ok(v)
// returns v, and Err(e) fails with e, as err(e) does; the tree is rewritten so
// that the generator and the interpreter see only what they already know.
func (c *Checker) returnFailureForm(s *ast.ReturnStmt, ctx *fnContext) bool {
	call, name, ok := c.failureCtor(s.Value)
	if !ok || len(call.Args) != 1 {
		return false
	}
	arg := call.Args[0]
	argType := c.typeOf(arg)
	pos := call.Token.Pos
	switch name {
	case prelude.Ok:
		if ctx.noValue {
			c.addError(pos, "Function %s returns no value on success, so it cannot return Ok(%s)", ctx.name, ast.ExprString(arg))
			return true
		}
		if _, isResult := types.Unwrap(argType).(types.ResultType); isResult {
			c.addError(pos, "Ok holds a value, and %s may fail: add ? to pass the failure on, or handle it with %s", ast.ExprString(arg), c.catchForms())
			return true
		}
		if argType != nil && !types.IsAny(argType) && !types.IsAny(ctx.ret) && !c.assignable(ctx.ret, argType) {
			c.addError(s.Token.Pos, "Return type mismatch: expected %s but got %s%s", c.typeName(ctx.ret), c.typeName(argType), c.poseNote(ctx.ret, argType))
			return true
		}
		if !c.probe {
			s.Value = arg
		}
	case prelude.Err:
		n := len(c.errors)
		c.checkFailureOf(pos, call.Args)
		if len(c.errors) > n {
			return true
		}
		if !c.probe {
			fn := &ast.Ident{Token: call.Token, Name: "hiss"}
			hiss := &ast.CallExpr{Token: call.Token, Fn: fn, Args: call.Args}
			c.info.BuiltinRefs[fn] = true
			c.info.ExprTypes[fn] = types.AnyType{}
			c.info.ExprTypes[hiss] = types.AnyType{}
			s.Value = hiss
		}
		c.info.FailReturns[s] = true
	}
	return true
}

// failurePatterns reports whether a match over a `T | error` is written with
// the patterns of a Result, Ok(...) or Err(...), so that its subject is taken
// as a result rather than refused for being one.
func (c *Checker) namesFailurePattern(e *ast.MatchExpr) bool {
	for _, arm := range e.Arms {
		if p, ok := arm.Pattern.(*ast.ConstructorPattern); ok && c.isFailurePatternName(p.Name) {
			return true
		}
	}
	return false
}

func (c *Checker) isFailurePatternName(name string) bool {
	return (name == prelude.Ok || name == prelude.Err) && c.isPredeclared(name)
}

// checkFailurePattern checks Ok(p) or Err(p) matched against a result: p is
// matched against the value on success, or against the error.
func (c *Checker) checkFailurePattern(p *ast.ConstructorPattern, r types.ResultType) {
	p.Failure = true
	if len(p.Args) != 1 {
		c.addError(p.Token.Pos, "%s has 1 field(s) but the pattern gives %d", p.Name, len(p.Args))
	}
	var inner types.Type = types.AnyType{}
	switch p.Name {
	case prelude.Ok:
		if r.Value != nil {
			inner = c.completeType(types.Unwrap(r.Value))
		}
	case prelude.Err:
		inner = types.FurballType{}
	}
	for _, a := range p.Args {
		c.checkPattern(a, inner)
	}
}

// resultConstructors are the two ways a result is built, for the coverage
// check: Ok holds the value it succeeded with, Err the error.
func resultConstructors(r types.ResultType) []constructor {
	var value types.Type = types.AnyType{}
	if r.Value != nil {
		value = r.Value
	}
	return []constructor{
		{name: prelude.Ok, arity: 1, fields: []types.Type{value}},
		{name: prelude.Err, arity: 1, fields: []types.Type{types.FurballType{}}},
	}
}

// resultSubject reports whether a type is a result, the type of a value that
// is its success value or a failure.
func resultSubject(t types.Type) (types.ResultType, bool) {
	r, ok := types.Unwrap(t).(types.ResultType)
	return r, ok
}

// builtinResult is the type a call of a generic builtin has. head and find
// answer an Option; a program that took the name over with something that is
// not a sum (a type of another kind, or none at all) is told nothing of what
// they give.
func (c *Checker) builtinResult(builtin string, ret types.Type) types.Type {
	switch builtin {
	case "head", "find", "get":
		if _, ok := c.info.SumTypes[prelude.Option]; !ok {
			return types.AnyType{}
		}
	}
	return ret
}
