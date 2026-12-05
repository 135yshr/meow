package checker

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/types"
)

// takesResults are the builtins that exist to be given whatever there is,
// result or not, to print it, test it or look at what it holds. Every other
// builtin takes values, so a result handed to one is refused where it is passed
// (#254).
var takesResults = map[string]bool{
	"nya":    true,
	"hiss":   true, // its argument is checked as a message of a failure
	"gag":    true,
	"seed":   true,
	"scram":  true,
	"judge":  true,
	"expect": true,
	"refuse": true,
	// A test that a function breaks its contract runs a function and looks at
	// what happens.
	"betray":     true,
	"is_furball": true,
}

// builtinCallee names the builtin a call reaches, by its canonical name, or
// "conversion" for a call of a numeric type name; "" when it is neither.
func (c *Checker) builtinCallee(e *ast.CallExpr) string {
	id, ok := e.Fn.(*ast.Ident)
	if !ok {
		return ""
	}
	if _, ok := c.conversionTarget(id); ok {
		return "conversion"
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

// checkCallbacks looks at the functions a builtin is handed. One that may fail
// is refused, except by lick (map), which gives a list of results: the call of
// the function is the builtin's, so the failure is an element of what it gives.
// It answers the type of those elements, or nil when there is nothing to say.
func (c *Checker) checkCallbacks(e *ast.CallExpr, builtin string) types.Type {
	var elem types.Type
	for _, arg := range e.Args {
		ft, ok := types.Unwrap(c.info.ExprTypes[arg]).(types.FuncType)
		if !ok || !ft.MayFail {
			continue
		}
		if builtin == "lick" {
			if elem == nil {
				if ft.NoValue || ft.Return == nil {
					elem = types.ResultType{}
				} else {
					elem = types.ResultType{Value: ft.Return}
				}
			}
			continue
		}
		name := builtin
		if id, ok := e.Fn.(*ast.Ident); ok {
			name = id.Name
		}
		c.addError(arg.Pos(), "%s calls the function it is given, which may fail, and has nowhere to put the failure: handle it inside the function, with ? or %s",
			name, c.catchForms())
	}
	return elem
}

// requireValue reports a result used where a value is wanted, naming the ways
// to handle it, and answers what it would hold.
func (c *Checker) requireValue(e ast.Expr, t types.Type) types.Type {
	r, ok := types.Unwrap(t).(types.ResultType)
	if !ok {
		return t
	}
	c.addError(e.Pos(), "%s may fail, so it gives %s and not %s: add ? to pass the failure on, or handle it with %s",
		c.describeResult(e), c.typeName(t), c.describeValue(r), c.catchForms())
	return types.Success(t)
}

// argHint is what to add to a message about an argument of the wrong type when
// that argument is a result.
func (c *Checker) argHint(argType types.Type) string {
	if _, ok := types.Unwrap(argType).(types.ResultType); !ok {
		return ""
	}
	return "; it may fail: add ? to pass the failure on, or handle it with " + c.catchForms()
}

// inferredFailing finds the functions written with no result type that may
// fail: one that passes a failure on with ?, makes one with hiss (Whisker: err),
// or ends in a call of a function that may fail. They are results like any
// other, so their calls are checked as such (#254). A lambda is its own
// function, and a function written inside another one is its own.
func (c *Checker) inferredFailing(prog *ast.Program) {
	var funcs []*ast.FuncStmt
	failing := map[string]bool{}
	for n := range ast.Preorder(prog) {
		fn, ok := n.(*ast.FuncStmt)
		if !ok {
			continue
		}
		if fn.ReturnType == nil {
			funcs = append(funcs, fn)
		} else if _, ok := fn.ReturnType.(*ast.ResultType); ok || isBareError(fn.ReturnType) {
			failing[fn.Name] = true
		}
	}
	owned := map[*ast.FuncStmt]map[ast.Node]bool{}
	for _, fn := range funcs {
		owned[fn] = c.ownNodes(fn)
	}
	for changed := true; changed; {
		changed = false
		for _, fn := range funcs {
			if c.inferred[fn] {
				continue
			}
			if c.bodyMayFail(fn, owned[fn], failing) {
				c.inferred[fn] = true
				failing[fn.Name] = true
				changed = true
			}
		}
	}
}

// ownNodes are the nodes of a function's body that belong to it: not those of a
// lambda or of a function written inside.
func (c *Checker) ownNodes(fn *ast.FuncStmt) map[ast.Node]bool {
	own := map[ast.Node]bool{}
	for n := range ast.Preorder(fn) {
		own[n] = true
	}
	for n := range ast.Preorder(fn) {
		if n == ast.Node(fn) {
			continue
		}
		switch n.(type) {
		case *ast.LambdaExpr, *ast.FuncStmt:
			for m := range ast.Preorder(n) {
				delete(own, m)
			}
		}
	}
	return own
}

func (c *Checker) bodyMayFail(fn *ast.FuncStmt, own map[ast.Node]bool, failing map[string]bool) bool {
	isFailer := func(x ast.Expr) bool {
		id, ok := x.(*ast.Ident)
		return ok && c.canon(id.Name) == "hiss"
	}
	for n := range own {
		switch n := n.(type) {
		case *ast.TryExpr:
			return true
		case *ast.CallExpr:
			if isFailer(n.Fn) {
				return true
			}
		case *ast.PipeExpr:
			if isFailer(n.Right) {
				return true
			}
		}
	}
	// The last expression is what the function returns.
	if len(fn.Body) == 0 {
		return false
	}
	last, ok := fn.Body[len(fn.Body)-1].(*ast.ExprStmt)
	if !ok {
		return false
	}
	var callee ast.Expr
	switch x := last.Expr.(type) {
	case *ast.CallExpr:
		callee = x.Fn
	case *ast.PipeExpr:
		callee = x.Right
		if call, isCall := x.Right.(*ast.CallExpr); isCall {
			callee = call.Fn
		}
	}
	id, ok := callee.(*ast.Ident)
	return ok && failing[id.Name]
}

// checkPipedArg holds the value on the left of a pipe to the first parameter of
// the function a bare name on the right names, as a call is held to it.
func (c *Checker) checkPipedArg(e *ast.PipeExpr, ft types.FuncType, leftType types.Type) {
	p := ft.Params[0]
	argType := c.adaptConst(e.Left, leftType, p)
	if argType != nil && !types.IsAny(argType) && !types.IsAny(p) && !c.assignable(p, argType) {
		c.addError(e.Token.Pos, "Argument 1: expected %s but got %s%s%s", c.typeName(p), c.typeName(argType), c.poseNote(p, argType), c.argHint(argType))
	}
}

// catchResult is the type of a catch whose fallback or handler is a result
// itself: the catch is that result, whichever of its two sides gave it, and has
// to be handled again. It is remembered by what the fallback called.
func (c *Checker) catchResult(e *ast.CatchExpr, success, fallback types.Type) (types.Type, bool) {
	r, ok := types.Unwrap(fallback).(types.ResultType)
	if !ok {
		return nil, false
	}
	value := r.Value
	if success != nil && !types.IsAny(success) {
		value = success
	}
	c.callees[e] = "the fallback of the catch (" + c.calleeOf(fallbackExpr(e)) + ")"
	if value == nil {
		return types.ResultType{}, true
	}
	return types.ResultType{Value: value}, true
}

func fallbackExpr(e *ast.CatchExpr) ast.Expr {
	if e.Handler == nil {
		return e.Right
	}
	if e.Handler.Block == nil {
		return e.Handler.Body
	}
	if n := len(e.Handler.Block); n > 0 {
		if es, ok := e.Handler.Block[n-1].(*ast.ExprStmt); ok {
			return es.Expr
		}
	}
	return e.Handler
}

// listOf is the type of a list of the types of its items. Results among them
// make a list of results, when every plain value fits what a result holds; a
// mixture of anything else is a list of anything.
func (c *Checker) listOf(e *ast.ListLit, items []types.Type) types.Type {
	var results []types.ResultType
	for _, t := range items {
		if r, ok := types.Unwrap(t).(types.ResultType); ok {
			results = append(results, r)
		}
	}
	if len(results) == 0 {
		elem := items[0]
		for _, t := range items[1:] {
			if !types.IsAny(elem) && !types.IsAny(t) && !elem.Equals(t) {
				// A litter of mixed things is a litter of anything. This is what
				// already happened to `[Cat(...), Dog(...)]`; primitives were
				// singled out for a refusal on top, so `[1, "a"]` was turned down
				// while the same shape in kitties was waved through, and the
				// playground ran both.
				elem = types.AnyType{}
			}
		}
		return types.ListType{Elem: elem}
	}
	// The values the results hold: one type when they agree, anything when they
	// do not.
	held := results[0].Value
	for _, r := range results[1:] {
		if held == nil && r.Value == nil {
			continue
		}
		if held == nil || r.Value == nil || !held.Equals(r.Value) {
			held = types.AnyType{}
		}
	}
	for i, t := range items {
		if _, isResult := types.Unwrap(t).(types.ResultType); isResult {
			continue
		}
		fits := held != nil && (types.IsAny(held) || types.IsAny(t) || held.Equals(t) || c.assignable(held, t))
		if !fits {
			c.addError(e.Items[i].Pos(), "a list cannot hold both results, which may fail, and %s, which is not one that fits: handle the results with ? or %s, or make every item one",
				c.typeName(t), c.catchForms())
		}
	}
	return types.ListType{Elem: types.ResultType{Value: held}}
}
