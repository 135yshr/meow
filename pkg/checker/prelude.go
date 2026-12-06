package checker

import (
	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/types"
)

// This file is the checker's half of the predeclared types Option[T] and
// Result[T, E]; see pkg/prelude. Both are ordinary sums, declared before the
// program as if it began with them, and nothing about Result[T, error] is
// special: `?` is sugar for a match (see pkg/desugar), and Ok and Err are
// constructors like Some and None.

// isPredeclared reports whether name, as a type or a constructor, is the
// predeclared one and not something the program declared in its place.
func (c *Checker) isPredeclared(name string) bool { return c.predeclared[name] }

// resultType is the type Result[value, errType], as the predeclared Result
// builds it. A program that declared a Result of its own has none to name, and
// what a builtin gives is then left unknown.
func (c *Checker) resultType(value, errType types.Type) types.Type {
	st, ok := c.info.SumTypes[prelude.Result]
	if !ok || !c.isPredeclared(prelude.Result) {
		return types.AnyType{}
	}
	st.Args = []types.Type{value, errType}
	return st
}

// resultOf splits a Result[T, E] into T and E. ok is false for any other type.
func (c *Checker) resultOf(t types.Type) (value, errType types.Type, ok bool) {
	st, isSum := types.Unwrap(t).(types.SumType)
	if !isSum || st.Name != prelude.Result || !c.isPredeclared(prelude.Result) {
		return nil, nil, false
	}
	value, errType = types.AnyType{}, types.AnyType{}
	if len(st.Args) == 2 {
		value, errType = st.Args[0], st.Args[1]
	}
	return value, errType, true
}

// builtinResult is the type a call of a generic builtin has. head and find
// answer an Option; a program that took the name over with something that is
// not a sum (a type of another kind, or none at all) is told nothing of what
// they give.
func (c *Checker) builtinResult(builtin string, ret types.Type) types.Type {
	switch builtin {
	case "head", "stalk", "snag":
		if _, ok := c.info.SumTypes[prelude.Option]; !ok {
			return types.AnyType{}
		}
	}
	return ret
}
