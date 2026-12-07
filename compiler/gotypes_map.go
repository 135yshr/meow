package compiler

import (
	gotypes "go/types"

	"github.com/135yshr/meow/pkg/types"
)

// reprOverrides are the named types the runtime reads as something other than
// what their Go definition says. A named type whose underlying type is a basic
// one, a slice, an array or a string-keyed map is read as that underlying type
// without being listed; these are the rest.
var reprOverrides = map[string]types.Type{
	// time.Time is read as its RFC 3339 text.
	"time.Time": types.StringType{},
}

// convertGoType maps a Go type to the type the checker gives it. What the
// runtime has no shape for (an interface, a function, a channel, a generic
// type, a map keyed by anything but text) is the any type.
//
// A named type is a types.GoType, and nothing inside it is read here: its
// fields and methods are found on demand, so a type that refers to itself
// costs nothing.
func convertGoType(t gotypes.Type) types.Type {
	switch t := gotypes.Unalias(t).(type) {
	case *gotypes.Basic:
		return convertBasic(t)
	case *gotypes.Pointer:
		// A pointer to a number or text stays a pointer: it can be nil, and
		// what it points at can change, which the number or text cannot say.
		// The others (a struct, a slice) are read through.
		if plainPointee(t.Elem()) {
			return convertPlainPointer(t.Elem())
		}
		return convertGoType(t.Elem())
	case *gotypes.Slice:
		return convertSequence(t.Elem())
	case *gotypes.Array:
		// Only a byte slice is text; the bridge reads a byte array as a list.
		return types.ListType{Elem: convertGoType(t.Elem())}
	case *gotypes.Map:
		if k, ok := t.Key().Underlying().(*gotypes.Basic); ok && k.Kind() == gotypes.String {
			return types.MapType{Val: convertGoType(t.Elem())}
		}
		return types.AnyType{}
	case *gotypes.Named:
		return convertNamed(t)
	}
	return types.AnyType{}
}

func convertBasic(b *gotypes.Basic) types.Type {
	switch info := b.Info(); {
	case b.Kind() == gotypes.Uint || b.Kind() == gotypes.Uint64 || b.Kind() == gotypes.Uintptr:
		// These are 64 bits wide and may not fit an Int: they are a UInt.
		return types.UIntType{}
	case info&gotypes.IsInteger != 0:
		return types.IntType{}
	case info&gotypes.IsFloat != 0:
		return types.FloatType{}
	case info&gotypes.IsString != 0:
		return types.StringType{}
	case info&gotypes.IsBoolean != 0:
		return types.BoolType{}
	}
	return types.AnyType{}
}

// convertSequence maps a slice of elem: bytes are text, anything else a list.
func convertSequence(elem gotypes.Type) types.Type {
	if b, ok := gotypes.Unalias(elem).(*gotypes.Basic); ok && b.Kind() == gotypes.Byte {
		return types.StringType{}
	}
	return types.ListType{Elem: convertGoType(elem)}
}

func convertNamed(n *gotypes.Named) types.Type {
	obj := n.Obj()
	if obj.Pkg() == nil || n.TypeArgs().Len() > 0 || n.TypeParams().Len() > 0 {
		// error, or a generic type.
		return types.AnyType{}
	}
	g := types.GoType{Pkg: obj.Pkg().Path(), PkgName: obj.Pkg().Name(), Name: obj.Name(), Members: newGoMembers(n)}
	if repr, ok := reprOverrides[g.Pkg+"."+g.Name]; ok {
		g.Repr = repr
		return g
	}
	switch n.Underlying().(type) {
	case *gotypes.Basic, *gotypes.Slice, *gotypes.Array, *gotypes.Map:
		if repr := convertGoType(n.Underlying()); !types.IsAny(repr) {
			g.Repr = repr
		}
	}
	return g
}
