package checker

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/desugar"
	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/types"
)

// Check checks a program. The predeclared types are declared before it, as if
// it began with them, and the sugar of `?` is rewritten to a match, so that
// what is checked, and what the code generator and the interpreter see after
// it, is the program with only the forms they know.
func (c *Checker) Check(prog *ast.Program) (*TypeInfo, []*TypeError) {
	prelude.Inject(prog)
	desugar.Program(prog, c.dialect)
	return c.check(prog)
}

// inferValue infers an expression used as a value. A Result is a value like
// any other, so this is inferExpr; what a program may do with one is held to
// the types of the operations it is used in.
func (c *Checker) inferValue(e ast.Expr) types.Type {
	return c.inferExpr(e)
}

// rejectDiscarded reports an expression statement that is a Result and
// nothing else: its value, or its error, would be dropped without a word.
func (c *Checker) rejectDiscarded(e ast.Expr, t types.Type) {
	if _, _, ok := c.resultOf(t); !ok {
		return
	}
	c.addError(e.Pos(), "%s gives a Result, and it is thrown away here: add ? to pass an Err on, or take it apart with %s on Ok and Err",
		c.describe(e), c.term("peek"))
}

// describe names the expression that gives a Result, for a message.
func (c *Checker) describe(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.CallExpr:
		return ast.ExprStringIn(e.Fn, c.dialect)
	case *ast.Ident:
		return e.Name
	}
	return "this expression"
}

// inferTryMatch checks the exit form of a `?` (see pkg/desugar): where there is
// no function to return from, an Err ends the program, and the value of the
// match is the one the Ok holds.
func (c *Checker) inferTryMatch(e *ast.MatchExpr) types.Type {
	t := c.inferExpr(e.Subject)
	value, _, ok := c.tryRules(e, t)
	if !ok {
		return types.AnyType{}
	}
	return value
}

// tryRules holds a `?` to its rules: what it is applied to is a Result[T, E],
// and, where it returns the Err, the function around it returns a Result[U, E2]
// with the E assignable to E2. It answers the T, and the E.
func (c *Checker) tryRules(e *ast.MatchExpr, t types.Type) (value, errType types.Type, ok bool) {
	pos := e.Try.Token.Pos
	if c.inContractClause && c.fn == c.contractFn {
		c.addError(pos, "? cannot be used in a contract clause: a clause states what is true and does not leave the function; work the value out in the body and state a fact about it")
	}
	if !c.isPredeclared(prelude.Ok) || !c.isPredeclared(prelude.Err) {
		c.addError(pos, "? needs the predeclared Result, and this program declares its own Ok or Err")
		return nil, nil, false
	}
	value, errType = types.AnyType{}, types.AnyType{}
	if u := types.Unwrap(t); !types.IsAny(u) {
		v, er, isResult := c.resultOf(u)
		if !isResult {
			c.addError(pos, "? takes a Result[T, E], but %s is %s: ? passes an Err on, and only a Result has one", ast.ExprStringIn(e.Subject, c.dialect), c.typeName(t))
			return nil, nil, false
		}
		value, errType = v, er
	}
	if !e.Try.Exit && !c.checkTryReturn(e, errType) {
		return nil, nil, false
	}
	return value, errType, true
}

// unplacedTry is the refusal of a `?` the desugar pass could not bind over the
// rest of its block.
func (c *Checker) unplacedTry(e *ast.TryExpr) types.Type {
	c.addError(e.Token.Pos, "? cannot be used here: it passes an Err on and carries on with the rest of the block, so it has to be in a statement of the function's own body, or of a branch or an arm that ends it, and not in a part that may not run (the right side of && or ||, a guard, a contract clause) or in a block that something follows: work it out on a line of its own first")
	c.inferExpr(e.X)
	return types.AnyType{}
}

// checkTryReturn holds the function around a `?` to the rule that makes the
// return in its Err arm well typed: the function returns a Result[U, E2], and
// the E of what `?` was applied to is assignable to E2.
func (c *Checker) checkTryReturn(e *ast.MatchExpr, errType types.Type) bool {
	f := c.fn
	if f == nil || f.lambda {
		// A lambda declares no result type, so what it returns is left to the
		// running program, as everything about a lambda is.
		return true
	}
	pos := e.Try.Token.Pos
	if !f.declared {
		c.addError(pos, "? returns an Err from function %s, which declares no result type: declare it as Result[T, E], with the E of what ? is applied to", f.name)
		return false
	}
	if types.IsAny(f.ret) {
		return true
	}
	_, want, ok := c.resultOf(f.ret)
	if !ok {
		c.addError(pos, "? returns an Err from function %s, which returns %s and not a Result: declare its result type as Result[T, E], with the E of what ? is applied to", f.name, c.typeName(f.ret))
		return false
	}
	if types.IsAny(errType) || types.IsAny(types.Unwrap(want)) {
		return true
	}
	if !c.assignable(want, errType) {
		c.addError(pos, "? returns the Err of %s from function %s as it is, so its error type %s has to be assignable to the error type %s of the Result the function returns",
			ast.ExprStringIn(e.Subject, c.dialect), f.name, c.typeName(errType), c.typeName(want))
		return false
	}
	return true
}

// listOf is the type of a list of the types of its items: one type when they
// agree, and a list of anything when they do not.
func (c *Checker) listOf(e *ast.ListLit, items []types.Type) types.Type {
	elem := items[0]
	for _, t := range items[1:] {
		if !types.IsAny(elem) && !types.IsAny(t) && !elem.Equals(t) {
			// A litter of mixed things is a litter of anything.
			elem = types.AnyType{}
		}
	}
	return types.ListType{Elem: elem}
}

// stdPackageResult is the type of a call to a function of Meow's own `file`,
// `http` or `json` package. What those read comes from outside the program, so each call
// is a Result[T, error]: the value, or the error that reading it met.
func (c *Checker) stdPackageResult(m *ast.MemberExpr) (types.Type, bool) {
	obj, ok := m.Object.(*ast.Ident)
	if !ok || c.bound(obj.Name) {
		return nil, false
	}
	path, ok := c.info.ImportNames[obj.Name]
	if !ok || c.goImports[obj.Name] {
		return nil, false
	}
	switch path {
	case "file":
		switch m.Member {
		case "snoop":
			return c.resultType(types.StringType{}, types.FurballType{}), true
		case "stalk":
			return c.resultType(types.ListType{Elem: types.StringType{}}, types.FurballType{}), true
		}
	case "http":
		return c.resultType(types.AnyType{}, types.FurballType{}), true
	case "json":
		switch m.Member {
		case "unravel":
			return c.resultType(types.AnyType{}, types.FurballType{}), true
		case "wind":
			return c.resultType(types.StringType{}, types.FurballType{}), true
		}
	}
	return nil, false
}

// convertedFrom is the type of to_int or fluff given args: text may not be a
// number, so converting it gives a Result[number, error]; a number or a bool
// always converts, so it gives the number. What is not known to be either is
// left unknown.
//
// Whisker's toFloat is the narrow one: it takes an Int and gives the Float,
// and reading text is parseFloat's job.
func (c *Checker) convertedFrom(e *ast.CallExpr, args []ast.Expr, target types.Type) types.Type {
	if len(args) != 1 {
		return target
	}
	argType := types.Unwrap(c.typeOf(args[0]))
	if c.dialect != nil && c.dialect.ShortBinding {
		switch argType.(type) {
		case types.IntType, types.AnyType, nil:
		default:
			hint := ""
			if _, isText := argType.(types.StringType); isText {
				hint = ": to read text, write parseFloat"
			}
			c.addError(args[0].Pos(), "toFloat takes an Int, but this is %s%s", c.typeName(argType), hint)
		}
		return target
	}
	switch argType.(type) {
	case types.StringType:
		return c.resultType(target, types.FurballType{})
	case types.AnyType, nil:
		return types.AnyType{}
	default:
		return target
	}
}

// parsedFrom is the type of chew_int or chew_float: they read text, and
// text is the only thing they take. What they give is a Result of the number,
// since text from outside the program may not be one.
func (c *Checker) parsedFrom(e *ast.CallExpr, args []ast.Expr, target types.Type) types.Type {
	name := ast.ExprStringIn(e.Fn, c.dialect)
	if len(args) == 1 {
		switch t := types.Unwrap(c.typeOf(args[0])).(type) {
		case types.StringType, types.AnyType, nil:
		default:
			c.addError(args[0].Pos(), "%s takes a String, but this is %s", name, c.typeName(t))
		}
	}
	return c.resultType(target, types.FurballType{})
}

// truncatedFrom is the type of clip: a Float in, the Int nearest zero out.
func (c *Checker) truncatedFrom(e *ast.CallExpr, args []ast.Expr) types.Type {
	name := ast.ExprStringIn(e.Fn, c.dialect)
	if len(args) == 1 {
		switch t := types.Unwrap(c.typeOf(args[0])).(type) {
		case types.FloatType, types.AnyType, nil:
		default:
			c.addError(args[0].Pos(), "%s takes a Float, but this is %s", name, c.typeName(t))
		}
	}
	return types.IntType{}
}

// checkPredicate refuses a function handed to picky that is known to answer
// with something other than a bool: there is no truthiness, so what it answers
// has to be true or false. One whose answer is not known is checked as picky
// runs.
func (c *Checker) checkPredicate(e *ast.CallExpr) {
	for _, arg := range e.Args {
		ft, ok := types.Unwrap(c.typeOf(arg)).(types.FuncType)
		if !ok || ft.Return == nil || types.IsAny(ft.Return) {
			continue
		}
		if _, isBool := types.Unwrap(ft.Return).(types.BoolType); !isBool {
			name := "picky"
			if c.builtinCallee(e) == "stalk" {
				name = "stalk"
			}
			if id, ok := e.Fn.(*ast.Ident); ok {
				name = id.Name
			}
			c.addError(arg.Pos(), "%s needs a function that answers bool, but this one answers %s", name, c.typeName(ft.Return))
		}
	}
}

// builtinCallee names the builtin a call reaches, by its canonical name; ""
// when it reaches none.
func (c *Checker) builtinCallee(e *ast.CallExpr) string {
	id, ok := e.Fn.(*ast.Ident)
	if !ok {
		return ""
	}
	if c.reachesBuiltin(id.Name) {
		return c.canon(id.Name)
	}
	return ""
}

// builtinOfPipeStage names the builtin a stage of a pipe reaches: a bare name,
// or a call.
func (c *Checker) builtinOfPipeStage(right ast.Expr) string {
	switch r := right.(type) {
	case *ast.Ident:
		if c.reachesBuiltin(r.Name) {
			return c.canon(r.Name)
		}
	case *ast.CallExpr:
		return c.builtinCallee(r)
	}
	return ""
}

// checkPipedArg holds the value on the left of a pipe to the first parameter of
// the function a bare name on the right names, as a call is held to it.
func (c *Checker) checkPipedArg(e *ast.PipeExpr, ft types.FuncType, leftType types.Type) {
	p := ft.Params[0]
	argType := leftType
	if argType != nil && !types.IsAny(argType) && !types.IsAny(p) && !c.assignable(p, argType) {
		c.addError(e.Token.Pos, "Argument 1: expected %s but got %s%s", c.typeName(p), c.typeName(argType), c.poseNote(p, argType))
	}
}

// unwrapOrResult is the type of settle(x, default) when x is a Result[T, E]:
// the T. settle takes an Option[T] or a Result[T, E] and gives the T (see
// the generic signature, which is the Option's). What is neither is left to the
// ordinary rule when it is not known, and refused when it is.
func (c *Checker) unwrapOrResult(e *ast.CallExpr, args []ast.Expr) (types.Type, bool) {
	t := types.Unwrap(c.typeOf(args[0]))
	if types.IsAny(t) {
		return nil, false
	}
	if v, _, ok := c.resultOf(t); ok {
		if d := c.typeOf(args[1]); d != nil && !types.IsAny(v) && !types.IsAny(d) && !c.assignable(v, d) {
			c.addError(e.Token.Pos, "%s: the default is %s, but the Result holds %s", ast.ExprStringIn(e.Fn, c.dialect), c.typeName(d), c.typeName(v))
		}
		return v, true
	}
	if st, ok := t.(types.SumType); ok && st.Name == prelude.Option {
		return nil, false
	}
	c.addError(args[0].Pos(), "%s needs an Option or a Result, but this is %s", ast.ExprStringIn(e.Fn, c.dialect), c.typeName(t))
	return types.AnyType{}, true
}
