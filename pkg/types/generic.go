package types

import "strings"

// TypeVar is a type parameter of a generic function or type.
type TypeVar struct {
	Name string
	// ID identifies the parameter: two TypeVars are the same parameter when
	// their IDs are. The checker allocates one per parameter of a declaration.
	ID int
	// Constraint is "comparable" (== and != are allowed on values of the
	// type), "ordered" (those and < > <= >= as well), or "" for neither.
	Constraint string
}

func (v TypeVar) String() string { return v.Name }
func (v TypeVar) Equals(t Type) bool {
	o, ok := Unwrap(t).(TypeVar)
	return ok && o.ID == v.ID
}

// Comparable reports whether values of the type may be compared for equality.
func (v TypeVar) Comparable() bool { return v.Constraint == "comparable" || v.Constraint == "ordered" }

// Ordered reports whether values of the type may be ordered.
func (v TypeVar) Ordered() bool { return v.Constraint == "ordered" }

func nameWithArgs(name string, args []Type) string {
	if len(args) == 0 {
		return name
	}
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = a.String()
	}
	return name + "[" + strings.Join(parts, ", ") + "]"
}

// argsEqual compares the type arguments of two instantiations of one name. An
// instantiation with no arguments is the bare name, whose arguments are
// unknown, and an unknown argument agrees with anything.
func argsEqual(a, b []Type) bool {
	if len(a) == 0 || len(b) == 0 {
		return true
	}
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !gradualEquals(a[i], b[i]) {
			return false
		}
	}
	return true
}

// HasVar reports whether t mentions a type variable.
func HasVar(t Type) bool {
	found := false
	mapType(t, func(TypeVar) Type { found = true; return nil })
	return found
}

// mapType applies f to each TypeVar in t, rebuilding the types around it. A
// nil from f keeps the variable.
func mapType(t Type, f func(TypeVar) Type) Type {
	switch t := t.(type) {
	case nil:
		return nil
	case TypeVar:
		if r := f(t); r != nil {
			return r
		}
		return t
	case ListType:
		return ListType{Elem: mapType(t.Elem, f)}
	case MapType:
		return MapType{Val: mapType(t.Val, f)}
	case DecoderType:
		return DecoderType{Elem: mapType(t.Elem, f)}
	case TupleType:
		return TupleType{Elems: mapTypes(t.Elems, f)}
	case FuncType:
		out := t
		out.Params = make([]Type, len(t.Params))
		for i, p := range t.Params {
			out.Params[i] = mapType(p, f)
		}
		out.Return = mapType(t.Return, f)
		return out
	case SumType:
		t.Args = mapTypes(t.Args, f)
		return t
	case KittyType:
		t.Args = mapTypes(t.Args, f)
		return t
	case AliasType:
		t.Underlying = mapType(t.Underlying, f)
		return t
	}
	return t
}

func mapTypes(ts []Type, f func(TypeVar) Type) []Type {
	if len(ts) == 0 {
		return ts
	}
	out := make([]Type, len(ts))
	for i, a := range ts {
		out[i] = mapType(a, f)
	}
	return out
}

// Erase replaces every type variable in t with AnyType: what a back end sees,
// since a generic function is generated once, boxed, for every instantiation.
func Erase(t Type) Type {
	return mapType(t, func(TypeVar) Type { return AnyType{} })
}

// Subst replaces the variables of t that m binds (by ID); others stay.
func Subst(t Type, m map[int]Type) Type {
	if len(m) == 0 {
		return t
	}
	return mapType(t, func(v TypeVar) Type { return m[v.ID] })
}

// Instantiate replaces the variables in vars with what m binds them to, or
// with AnyType for one that nothing bound.
func Instantiate(t Type, vars []TypeVar, m map[int]Type) Type {
	if len(vars) == 0 {
		return t
	}
	set := make(map[int]bool, len(vars))
	for _, v := range vars {
		set[v.ID] = true
	}
	return mapType(t, func(v TypeVar) Type {
		if !set[v.ID] {
			return nil
		}
		if b, ok := m[v.ID]; ok && b != nil {
			return b
		}
		return AnyType{}
	})
}

// Bind unifies a parameter type with the type of the argument given for it,
// recording in m what each variable of vars (by ID) stands for. The first
// binding of a variable wins; a later disagreement is not Bind's to report, as
// the caller checks the argument against the instantiated parameter. An
// argument of unknown type binds a variable to AnyType, so that what is
// inferred from it stays unknown.
func Bind(param, arg Type, vars map[int]bool, m map[int]Type) {
	if param == nil || arg == nil {
		return
	}
	if v, ok := param.(TypeVar); ok {
		if !vars[v.ID] {
			return
		}
		if _, bound := m[v.ID]; !bound {
			m[v.ID] = arg
		}
		return
	}
	arg = Unwrap(arg)
	if IsAny(arg) {
		// Whatever the parameter mentions is then of no known type.
		mapType(param, func(v TypeVar) Type {
			if vars[v.ID] {
				if _, bound := m[v.ID]; !bound {
					m[v.ID] = AnyType{}
				}
			}
			return nil
		})
		return
	}
	switch p := Unwrap(param).(type) {
	case ListType:
		if a, ok := arg.(ListType); ok {
			Bind(p.Elem, a.Elem, vars, m)
		}
	case MapType:
		if a, ok := arg.(MapType); ok {
			Bind(p.Val, a.Val, vars, m)
		}
	case DecoderType:
		if a, ok := arg.(DecoderType); ok {
			Bind(p.Elem, a.Elem, vars, m)
		}
	case TupleType:
		if a, ok := arg.(TupleType); ok && len(a.Elems) == len(p.Elems) {
			bindArgs(p.Elems, a.Elems, vars, m)
		}
	case FuncType:
		a, ok := arg.(FuncType)
		if !ok {
			return
		}
		for i := range p.Params {
			if i < len(a.Params) {
				Bind(p.Params[i], a.Params[i], vars, m)
			}
		}
		ret := a.Return
		if ret == nil {
			ret = AnyType{}
		}
		Bind(p.Return, ret, vars, m)
	case SumType:
		if a, ok := arg.(SumType); ok && a.Name == p.Name {
			bindArgs(p.Args, a.Args, vars, m)
		}
	case KittyType:
		if a, ok := arg.(KittyType); ok && a.Name == p.Name {
			bindArgs(p.Args, a.Args, vars, m)
		}
	}
}

func bindArgs(params, args []Type, vars map[int]bool, m map[int]Type) {
	for i := range params {
		if i < len(args) {
			Bind(params[i], args[i], vars, m)
		} else {
			// The bare name: its arguments are unknown.
			Bind(params[i], AnyType{}, vars, m)
		}
	}
}
