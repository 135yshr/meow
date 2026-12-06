package checker

import (
	"fmt"
	"slices"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// This file is the checker's half of generics; see the package comment of
// pkg/types for the representation. A generic function is checked once, with
// its type parameters opaque (types.TypeVar); every call of it instantiates
// the parameters by unifying, left to right, the parameter types with the
// types of the arguments. What nothing determines becomes `any`, so inference
// never fails: it falls back to the gradual type.

// setType records the type of an expression. The checker keeps the type with
// its type variables, since a generic body is checked against them; what is
// recorded in the TypeInfo for the back ends has them erased.
func (c *Checker) setType(e ast.Expr, t types.Type) {
	c.exprTypes[e] = t
	c.info.ExprTypes[e] = types.Erase(t)
}

// typeOf is the type recorded for an expression, with its type variables.
func (c *Checker) typeOf(e ast.Expr) types.Type {
	if t, ok := c.exprTypes[e]; ok {
		return t
	}
	return c.info.ExprTypes[e]
}

// typeVarsOf creates the type variables of a declaration once, and answers the
// same ones every time it is asked, so that the signature recorded for a
// function and the body checked against it speak of the same parameters.
func (c *Checker) typeVarsOf(decl any, ps []ast.TypeParam) []types.TypeVar {
	if len(ps) == 0 {
		return nil
	}
	if vars, ok := c.declVars[decl]; ok {
		return vars
	}
	vars := make([]types.TypeVar, len(ps))
	seen := map[string]bool{}
	for i, p := range ps {
		if seen[p.Name] {
			c.addError(p.Pos, "type parameter %s is declared twice", p.Name)
		}
		seen[p.Name] = true
		c.nextVar++
		vars[i] = types.TypeVar{Name: p.Name, ID: c.nextVar, Constraint: p.Constraint}
	}
	c.declVars[decl] = vars
	return vars
}

// withTypeVars makes the given type parameters nameable, until the returned
// function is called.
func (c *Checker) withTypeVars(vars []types.TypeVar) func() {
	if len(vars) == 0 {
		return func() {}
	}
	scope := make(map[string]types.TypeVar, len(vars))
	for _, v := range vars {
		scope[v.Name] = v
	}
	c.typeScopes = append(c.typeScopes, scope)
	return func() { c.typeScopes = c.typeScopes[:len(c.typeScopes)-1] }
}

func (c *Checker) lookupTypeVar(name string) (types.TypeVar, bool) {
	for _, scope := range slices.Backward(c.typeScopes) {
		if v, ok := scope[name]; ok {
			return v, true
		}
	}
	return types.TypeVar{}, false
}

// groomVars gives the parameters of a generic type the names a groom block
// (or a method's receiver) calls them by. The variables are the declaration's
// own: the block says what to call them in its methods.
func (c *Checker) groomVars(s *ast.LearnStmt) []types.TypeVar {
	var params []types.TypeVar
	if st, ok := c.info.SumTypes[s.TypeName]; ok {
		params = st.Params
	} else if kt, ok := c.info.KittyTypes[s.TypeName]; ok {
		params = kt.Params
	}
	if len(s.TypeParams) == 0 {
		return nil
	}
	if len(s.TypeParams) != len(params) {
		if len(params) == 0 {
			c.addError(s.Token.Pos, "%s is not a generic type, so it has no type parameters to name", s.TypeName)
		} else {
			c.addError(s.Token.Pos, "%s has %d type parameter(s) but %d are named", s.TypeName, len(params), len(s.TypeParams))
		}
		return nil
	}
	out := make([]types.TypeVar, len(params))
	for i, p := range params {
		p.Name = s.TypeParams[i].Name
		out[i] = p
	}
	return out
}

// asArgs is a list of type variables as types.
func asArgs(vars []types.TypeVar) []types.Type {
	out := make([]types.Type, len(vars))
	for i, v := range vars {
		out[i] = v
	}
	return out
}

// anyArgs is n unknown type arguments.
func anyArgs(n int) []types.Type {
	out := make([]types.Type, n)
	for i := range out {
		out[i] = types.AnyType{}
	}
	return out
}

// resolveTypeArgs resolves the type arguments written after a type's name.
func (c *Checker) resolveTypeArgs(args []ast.TypeExpr) []types.Type {
	out := make([]types.Type, len(args))
	for i, a := range args {
		out[i] = c.resolveTypeExpr(a)
	}
	return out
}

// argsFor checks the number of type arguments given to a type against the
// number it declares, and answers the arguments to keep: none when the type is
// written bare (its arguments are then unknown) or the count is wrong.
func (c *Checker) argsFor(name string, pos token.Position, nparams int, args []types.Type) []types.Type {
	switch {
	case len(args) == 0:
		return nil
	case nparams == 0:
		c.addError(pos, "%s is not a generic type, so it takes no type arguments", name)
		return nil
	case len(args) != nparams:
		c.addError(pos, "%s takes %d type argument(s) but %d are given", name, nparams, len(args))
		return nil
	}
	return args
}

// bindParams maps the parameters of a generic type to the arguments it is
// instantiated with; a parameter with no argument is unknown.
func bindParams(params []types.TypeVar, args []types.Type) map[int]types.Type {
	m := make(map[int]types.Type, len(params))
	for i, p := range params {
		if i < len(args) {
			m[p.ID] = args[i]
		} else {
			m[p.ID] = types.AnyType{}
		}
	}
	return m
}

// applyAlias expands a use of a type alias. A generic alias is a template: the
// use replaces its parameters with the arguments written, so the result holds
// no parameters.
func (c *Checker) applyAlias(t *ast.NamedType, at types.AliasType) types.Type {
	args := c.argsFor(t.Name, t.Token.Pos, len(at.Params), c.resolveTypeArgs(t.Args))
	if len(at.Params) == 0 {
		return at
	}
	at.Underlying = types.Instantiate(at.Underlying, at.Params, bindParams(at.Params, args))
	at.Params = nil
	return at
}

// instantiateDecl answers a kitty or sum with the types of its fields written
// for its arguments (or, bare, for unknown ones), so that what reads a field
// sees `int` where the declaration says `T`.
func instantiateKitty(k types.KittyType) types.KittyType {
	if len(k.Params) == 0 {
		return k
	}
	m := bindParams(k.Params, k.Args)
	fields := make([]types.KittyFieldType, len(k.Fields))
	for i, f := range k.Fields {
		fields[i] = types.KittyFieldType{Name: f.Name, Type: types.Instantiate(f.Type, k.Params, m)}
	}
	k.Fields = fields
	return k
}

func instantiateSum(s types.SumType) types.SumType {
	if len(s.Params) == 0 {
		return s
	}
	m := bindParams(s.Params, s.Args)
	variants := make([]types.VariantType, len(s.Variants))
	for i, v := range s.Variants {
		fields := make([]types.KittyFieldType, len(v.Fields))
		for j, f := range v.Fields {
			fields[j] = types.KittyFieldType{Name: f.Name, Type: types.Instantiate(f.Type, s.Params, m)}
		}
		variants[i] = types.VariantType{Name: v.Name, Fields: fields}
	}
	s.Variants = variants
	return s
}

// variantFields answers the fields of a variant (or kitty) as they are for the
// value being matched or built: `Some(x)` taken from an Option[int] has an int.
func (c *Checker) variantFields(kt types.KittyType, want types.Type) []types.KittyFieldType {
	if len(kt.Params) == 0 {
		return kt.Fields
	}
	switch w := types.Unwrap(want).(type) {
	case types.SumType:
		kt.Args = w.Args
	case types.KittyType:
		kt.Args = w.Args
	}
	return instantiateKitty(kt).Fields
}

// inMethodOf instantiates the signature of a method of a generic type for the
// receiver it is called on: the parameters of the type become its arguments.
func inMethodOf(recv types.Type, ft types.FuncType) types.FuncType {
	var params []types.TypeVar
	var args []types.Type
	switch r := types.Unwrap(recv).(type) {
	case types.SumType:
		params, args = r.Params, r.Args
	case types.KittyType:
		params, args = r.Params, r.Args
	}
	if len(params) == 0 {
		return ft
	}
	m := bindParams(params, args)
	ps := make([]types.Type, len(ft.Params))
	for i, p := range ft.Params {
		ps[i] = types.Instantiate(p, params, m)
	}
	ft.Params = ps
	ft.Return = types.Instantiate(ft.Return, params, m)
	return ft
}

// --- calls ---

// genericCall is a call of a generic callee worked out: the signature as
// declared, what each type parameter was inferred to be, and the signature as
// it is for this call.
type genericCall struct {
	sig  types.FuncType
	vars map[int]bool
	m    map[int]types.Type
	inst types.FuncType
	// builtin is set for a builtin's signature: a mismatch is not reported
	// there, the builtin only gets a more precise result type.
	builtin bool
}

// genericCallee answers the generic signature a call reaches, if it reaches
// one: a generic function, the constructor of a generic type, or a builtin
// given a generic signature.
func (c *Checker) genericCallee(e *ast.CallExpr) (types.FuncType, bool, bool) {
	ident, ok := e.Fn.(*ast.Ident)
	if !ok {
		return types.FuncType{}, false, false
	}
	if c.reachesBuiltin(ident.Name) {
		sig, ok := genericBuiltins[c.canon(ident.Name)]
		return sig, ok, true
	}
	if c.reachesConstructor(ident.Name) {
		if kt, ok := c.info.KittyTypes[ident.Name]; ok && len(kt.Params) > 0 {
			return c.constructorSig(kt), true, false
		}
		return types.FuncType{}, false, false
	}
	if ft, ok := types.Unwrap(c.lookup(ident.Name)).(types.FuncType); ok && len(ft.TypeParams) > 0 {
		return ft, true, false
	}
	return types.FuncType{}, false, false
}

// constructorSig is the signature of the constructor of a generic kitty or
// variant: its fields in, the type instantiated at the parameters out.
func (c *Checker) constructorSig(kt types.KittyType) types.FuncType {
	ps := make([]types.Type, len(kt.Fields))
	for i, f := range kt.Fields {
		ps[i] = f.Type
	}
	var ret types.Type = types.KittyType{Name: kt.Name, Fields: kt.Fields, Params: kt.Params, Args: asArgs(kt.Params)}
	if sum, ok := c.info.VariantSum[kt.Name]; ok {
		st := c.info.SumTypes[sum]
		st.Args = asArgs(st.Params)
		ret = st
	}
	return types.FuncType{TypeParams: kt.Params, Params: ps, Return: ret}
}

func (c *Checker) beginGenericCall(e *ast.CallExpr) *genericCall {
	sig, ok, builtin := c.genericCallee(e)
	if !ok {
		return nil
	}
	gc := &genericCall{sig: sig, vars: map[int]bool{}, m: map[int]types.Type{}, builtin: builtin}
	for _, v := range sig.TypeParams {
		gc.vars[v.ID] = true
	}
	if left, piped := c.pipedInto[e]; piped && len(sig.Params) > 0 {
		types.Bind(sig.Params[0], c.typeOf(left), gc.vars, gc.m)
	}
	return gc
}

// hintLambda tells a lambda written as the i-th argument what the callee
// expects of it, so that its unannotated parameters take the types inferred so
// far: in `map_option(o, fn(x) { x + 1 })` x is what o holds.
func (c *Checker) hintLambda(gc *genericCall, e *ast.CallExpr, i int, arg ast.Expr) {
	lam, ok := arg.(*ast.LambdaExpr)
	pi := i + c.pipedArgs(e)
	if !ok || pi >= len(gc.sig.Params) {
		return
	}
	if want, ok := types.Unwrap(gc.sig.Params[pi]).(types.FuncType); ok {
		if hint, ok := types.Instantiate(want, gc.sig.TypeParams, gc.m).(types.FuncType); ok {
			c.lambdaHint[lam] = hint
		}
	}
}

// bindArg unifies the i-th argument's type with the parameter it is passed for.
func (c *Checker) bindArg(gc *genericCall, e *ast.CallExpr, i int, arg ast.Expr) {
	pi := i + c.pipedArgs(e)
	if pi < len(gc.sig.Params) {
		types.Bind(gc.sig.Params[pi], c.typeOf(arg), gc.vars, gc.m)
	}
}

// finishGenericCall instantiates the signature for the call and holds what
// was inferred to the constraints of the parameters.
func (c *Checker) finishGenericCall(e *ast.CallExpr, gc *genericCall) {
	sig := gc.sig
	ps := make([]types.Type, len(sig.Params))
	for i, p := range sig.Params {
		ps[i] = types.Instantiate(p, sig.TypeParams, gc.m)
	}
	gc.inst = sig
	gc.inst.TypeParams = nil
	gc.inst.Params = ps
	gc.inst.Return = types.Instantiate(sig.Return, sig.TypeParams, gc.m)
	c.genInst[e] = gc
	if gc.builtin {
		return
	}
	for _, v := range sig.TypeParams {
		if v.Constraint == "" {
			continue
		}
		bound, ok := gc.m[v.ID]
		if !ok || types.IsAny(bound) || satisfies(v.Constraint, bound) {
			continue
		}
		c.addError(e.Token.Pos, "%s must be %s, but %s is not", v.Name, v.Constraint, c.typeName(bound))
	}
}

// satisfies reports whether a type may stand for a parameter with a constraint.
func satisfies(constraint string, t types.Type) bool {
	switch u := types.Unwrap(t).(type) {
	case types.TypeVar:
		if constraint == "ordered" {
			return u.Ordered()
		}
		return u.Comparable()
	case types.CollarType:
		return satisfies(constraint, u.Underlying)
	case types.FuncType:
		return false
	case types.IntType, types.FloatType:
		return true
	case types.StringType:
		// Strings are compared for equality, but the language has no order on them.
		return constraint == "comparable"
	}
	return constraint == "comparable"
}

// genericBuiltins are the builtins whose result type follows from the types of
// their arguments, written as the generic signatures they have. A call is
// worked out like that of any generic function, but with nothing reported: the
// builtin only gets a result type more precise than a list of anything.
var genericBuiltins = func() map[string]types.FuncType {
	a := types.TypeVar{Name: "A", ID: -1}
	b := types.TypeVar{Name: "B", ID: -2}
	listA := types.ListType{Elem: a}
	listB := types.ListType{Elem: b}
	opt := types.SumType{Name: prelude.Option, Args: []types.Type{a}}
	res := types.SumType{Name: prelude.Result, Args: []types.Type{a, b}}
	fn := func(ret types.Type, ps ...types.Type) types.Type { return types.FuncType{Params: ps, Return: ret} }
	sig := func(ret types.Type, ps ...types.Type) types.FuncType {
		return types.FuncType{TypeParams: []types.TypeVar{a, b}, Params: ps, Return: ret}
	}
	return map[string]types.FuncType{
		"sift":    sig(types.TupleType{Elems: []types.Type{listA, listB}}, types.ListType{Elem: res}),
		"lick":    sig(listB, listA, fn(b, a)),
		"picky":   sig(listA, listA, fn(types.BoolType{}, a)),
		"curl":    sig(b, listA, b, fn(b, b, a)),
		"knead":   sig(listB, listA, fn(listB, a)),
		"head":    sig(opt, listA),
		"stalk":   sig(opt, listA, fn(types.BoolType{}, a)),
		"snag":    sig(opt, types.MapType{Val: a}, types.StringType{}),
		"settle":  sig(a, opt, a),
		"tail":    sig(listA, listA),
		"append":  sig(listA, listA, a),
		"reverse": sig(listA, listA),
		"sort":    sig(listA, listA),
	}
}()

// --- operators ---

// typeVarOperand reports whether either operand is a type parameter, and
// checks the operator against what the parameter's constraint allows.
func (c *Checker) typeVarOperand(e *ast.BinaryExpr, left, right types.Type) (types.Type, bool) {
	lv, lok := types.Unwrap(left).(types.TypeVar)
	rv, rok := types.Unwrap(right).(types.TypeVar)
	if !lok && !rok {
		return nil, false
	}
	v := lv
	if !lok {
		v = rv
	}
	op := e.Token.Literal
	switch e.Op {
	case token.EQ, token.NEQ:
		if !v.Comparable() {
			c.addError(e.Token.Pos, "cannot use %s on %s: a type parameter allows no operators unless it is constrained; write %s",
				op, v.Name, c.constrainHint(v, "comparable"))
		} else if !(lok && rok && lv.ID == rv.ID) && !types.IsAny(types.Unwrap(left)) && !types.IsAny(types.Unwrap(right)) {
			c.addError(e.Token.Pos, "Cannot compare %s and %s", c.typeName(left), c.typeName(right))
		}
		return types.BoolType{}, true
	case token.LT, token.GT, token.LTE, token.GTE:
		if !v.Ordered() {
			c.addError(e.Token.Pos, "cannot use %s on %s: a type parameter allows no operators unless it is constrained; write %s",
				op, v.Name, c.constrainHint(v, "ordered"))
		} else if !(lok && rok && lv.ID == rv.ID) && !types.IsAny(types.Unwrap(left)) && !types.IsAny(types.Unwrap(right)) {
			c.addError(e.Token.Pos, "Cannot compare %s and %s", c.typeName(left), c.typeName(right))
		}
		return types.BoolType{}, true
	}
	if types.IsAny(types.Unwrap(left)) || types.IsAny(types.Unwrap(right)) {
		return nil, false
	}
	c.addError(e.Token.Pos, "cannot use %s on %s: a type parameter has no arithmetic, only == and != (comparable) and ordering (ordered)", op, v.Name)
	return types.AnyType{}, true
}

func (c *Checker) constrainHint(v types.TypeVar, word string) string {
	return fmt.Sprintf("[%s %s]", v.Name, word)
}
