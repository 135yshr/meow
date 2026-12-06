package types

// GoFunc is the signature of a Go function or method, in the neutral terms the
// checker needs: what each parameter takes, where `_` may stand, and what the
// results fold into. Nothing here knows go/types.
//
// The result a call has depends on where the program wrote `_`, so the
// signature is kept raw and Outcome folds it for a call.
type GoFunc struct {
	// Params are the parameters a program passes: a leading context.Context,
	// which the bridge supplies, is not among them.
	Params []GoParam
	// Variadic says the last parameter repeats; its Type is the element's.
	Variadic bool
	// Results are the function's own results, a trailing error excluded.
	Results []Type
	// Fails says the last result is an error, which makes the call a Result
	// whose failure is the text of the error.
	Fails bool
}

// GoParam is a parameter of a GoFunc.
type GoParam struct {
	// Type is the type a program passes. It is the any type when the runtime
	// has no shape for the parameter.
	Type Type
	// Go is the parameter's type as Go spells it, for messages.
	Go string
	// Out is the type written into when the argument is `_`, and nil when the
	// parameter cannot take one: only a pointer or an empty interface can.
	Out Type
	// Nilable says () can be passed: the parameter is a pointer, an interface,
	// a slice or a map.
	Nilable bool
}

// ParamAt is the parameter that argument position i (from zero) lands on.
func (f GoFunc) ParamAt(i int) (GoParam, bool) {
	if i < 0 || len(f.Params) == 0 {
		return GoParam{}, false
	}
	if i < len(f.Params) {
		return f.Params[i], true
	}
	if f.Variadic {
		return f.Params[len(f.Params)-1], true
	}
	return GoParam{}, false
}

// Arity is the fewest arguments a call takes and the most, which is -1 for a
// variadic function.
func (f GoFunc) Arity() (lo, hi int) {
	if f.Variadic {
		return len(f.Params) - 1, -1
	}
	return len(f.Params), len(f.Params)
}

// Outcome is what a call gives back, with `_` written at the argument
// positions outAt (in the order written). It follows the runtime: the
// out-values come first, then the function's own results; none is unit, one is
// itself, more are a tuple. fails says the whole is the Ok of a Result whose
// failure is a String.
func (f GoFunc) Outcome(outAt ...int) (value Type, fails bool) {
	items := make([]Type, 0, len(outAt)+len(f.Results))
	for _, pos := range outAt {
		var t Type = AnyType{}
		if p, ok := f.ParamAt(pos); ok && p.Out != nil {
			t = p.Out
		}
		items = append(items, t)
	}
	items = append(items, f.Results...)
	switch len(items) {
	case 0:
		return UnitType{}, f.Fails
	case 1:
		return items[0], f.Fails
	}
	return TupleType{Elems: items}, f.Fails
}
