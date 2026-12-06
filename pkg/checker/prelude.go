package checker

import (
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// This file is the checker's half of the predeclared types Option[T] and
// Result[T, E]; see pkg/prelude. Both are ordinary sums, declared before the
// program as if it began with them, under names no program can declare, and
// nothing about them is special: `?` is sugar for a match (see pkg/desugar),
// and Ok and Err are constructors like Some and None.

// resultType is the type Result[value, errType]. The predeclared Result is
// always there to name, whatever sum types the program declares.
func (c *Checker) resultType(value, errType types.Type) types.Type {
	st, ok := c.info.SumTypes[prelude.Result]
	if !ok {
		return types.AnyType{}
	}
	st.Args = []types.Type{value, errType}
	return st
}

// optionType is the type Option[value].
func (c *Checker) optionType(value types.Type) types.Type {
	st, ok := c.info.SumTypes[prelude.Option]
	if !ok {
		return types.AnyType{}
	}
	st.Args = []types.Type{value}
	return st
}

// moduleError is the failure type of a standard module (FileError, ...), or
// anything when the program has not imported the module.
func (c *Checker) moduleError(name string) types.Type {
	if st, ok := c.info.SumTypes[name]; ok && c.preludeNames[name] == name {
		return st
	}
	return types.AnyType{}
}

// resultOf splits a Result[T, E] into T and E. ok is false for any other type.
func (c *Checker) resultOf(t types.Type) (value, errType types.Type, ok bool) {
	st, isSum := types.Unwrap(t).(types.SumType)
	if !isSum || st.Name != prelude.Result {
		return nil, nil, false
	}
	value, errType = types.AnyType{}, types.AnyType{}
	if len(st.Args) == 2 {
		value, errType = st.Args[0], st.Args[1]
	}
	return value, errType, true
}

// optionOf splits an Option[T] into T. ok is false for any other type.
func (c *Checker) optionOf(t types.Type) (value types.Type, ok bool) {
	st, isSum := types.Unwrap(t).(types.SumType)
	if !isSum || st.Name != prelude.Option {
		return nil, false
	}
	value = types.AnyType{}
	if len(st.Args) == 1 {
		value = st.Args[0]
	}
	return value, true
}

// checkReservedName refuses a type or variant the program declares under a name
// that opens with the prefix of the built-in ones: __Some and its kin are the
// names the predeclared types live under, and none is left for a program.
func (c *Checker) checkReservedName(pos token.Position, name string) {
	if strings.HasPrefix(name, prelude.Prefix) {
		c.addError(pos, "%s cannot be declared: names that start with %s are reserved for the language", name, prelude.Prefix)
	}
}

// preludeOrigin says, for a name that is already declared by the language, who
// declared it: the standard module whose failure type it belongs to.
func (c *Checker) preludeOrigin(name string) string {
	owner, ok := c.preludeNames[name]
	if !ok || prelude.IsInternal(owner) {
		return ""
	}
	if name == owner {
		return fmt.Sprintf(" by the module this program imports: %s is the error type of its failures", owner)
	}
	return fmt.Sprintf(" by the module this program imports: %s is a variant of %s, the error type of its failures", name, owner)
}
