package types

import "strings"

// Type represents a Meow type.
type Type interface {
	String() string
	Equals(Type) bool
}

// IntType represents the int type.
type IntType struct{}

func (IntType) String() string     { return "int" }
func (IntType) Equals(t Type) bool { _, ok := Unwrap(t).(IntType); return ok }

// FloatType represents the float type.
type FloatType struct{}

func (FloatType) String() string     { return "float" }
func (FloatType) Equals(t Type) bool { _, ok := Unwrap(t).(FloatType); return ok }

// StringType represents the string type.
type StringType struct{}

func (StringType) String() string     { return "string" }
func (StringType) Equals(t Type) bool { _, ok := Unwrap(t).(StringType); return ok }

// BoolType represents the bool type.
type BoolType struct{}

func (BoolType) String() string     { return "bool" }
func (BoolType) Equals(t Type) bool { _, ok := Unwrap(t).(BoolType); return ok }

// NilType represents the nil type.
type NilType struct{}

func (NilType) String() string     { return "nil" }
func (NilType) Equals(t Type) bool { _, ok := Unwrap(t).(NilType); return ok }

// UnitType is the type of what has no value: an if without an else, a call of
// print, a function declared to return unit. It is a type of its own, so it is
// not a number nor a string, and a branch that has a value cannot stand where
// there is none. It is written `unit` (meow: unit).
type UnitType struct{}

func (UnitType) String() string     { return "unit" }
func (UnitType) Equals(t Type) bool { _, ok := Unwrap(t).(UnitType); return ok }

// FurballType represents an error (Furball) type: the built-in interface every
// failure value satisfies, whatever it carries.
type FurballType struct{}

func (FurballType) String() string     { return "furball" }
func (FurballType) Equals(t Type) bool { _, ok := Unwrap(t).(FurballType); return ok }

// ResultType is what a call of a function that may fail is: either the value
// the function returns on success, or the failure. `int | error` is a
// ResultType whose Value is int.
//
// A result is a value in its own right: it can be bound, put in a list and
// passed on, and is turned into the value or the failure it holds by `?` or by
// `catch`. It cannot be used as the value before that.
//
// Value is nil for a function that returns nothing on success, written `error`
// alone.
type ResultType struct{ Value Type }

func (r ResultType) String() string {
	if r.Value == nil {
		return "furball"
	}
	return r.Value.String() + " | furball"
}

func (r ResultType) Equals(t Type) bool {
	o, ok := Unwrap(t).(ResultType)
	if !ok {
		return false
	}
	if r.Value == nil || o.Value == nil {
		return r.Value == nil && o.Value == nil
	}
	return gradualEquals(r.Value, o.Value)
}

// Success is the type of the value a result holds when it succeeds: what `?`
// and `catch` make of it. A type that is not a result is its own success, and
// a result with no value on success is a value of no known type.
//
// A list or basket of results is a list or basket of values of no known type:
// the back ends have no type for a result, so what they see of one is erased.
func Success(t Type) Type {
	switch t := t.(type) {
	case ResultType:
		if t.Value == nil {
			return AnyType{}
		}
		return t.Value
	case ListType:
		if _, nested := t.Elem.(ResultType); nested {
			return ListType{Elem: AnyType{}}
		}
	case MapType:
		if _, nested := t.Val.(ResultType); nested {
			return MapType{Val: AnyType{}}
		}
	}
	return t
}

// AnyType is an internal fallback type for built-in operations whose types
// cannot be statically determined (e.g. head, tail). User code must
// provide explicit type annotations; AnyType is not part of the user-facing
// type system.
type AnyType struct{}

func (AnyType) String() string     { return "any" }
func (AnyType) Equals(t Type) bool { _, ok := t.(AnyType); return ok }

// ListType represents a list type with element type.
type ListType struct{ Elem Type }

func (l ListType) String() string { return "list[" + l.Elem.String() + "]" }
func (l ListType) Equals(t Type) bool {
	o, ok := t.(ListType)
	if !ok {
		return false
	}
	// list[any] matches any list type (covariant)
	if IsAny(l.Elem) || IsAny(o.Elem) {
		return true
	}
	return l.Elem.Equals(o.Elem)
}

// MapType represents a basket: a dictionary keyed by strings.
//
// The key type is fixed — a map literal only accepts string keys — so only the
// value type varies.
type MapType struct{ Val Type }

func (m MapType) String() string { return "basket[" + m.Val.String() + "]" }
func (m MapType) Equals(t Type) bool {
	o, ok := t.(MapType)
	if !ok {
		return false
	}
	// basket[any] matches any basket, as list[any] matches any list.
	if IsAny(m.Val) || IsAny(o.Val) {
		return true
	}
	return m.Val.Equals(o.Val)
}

// FuncType represents a function type.
type FuncType struct {
	// TypeParams are the type parameters of a generic function, the variables
	// in Params and Return that a call instantiates. Equals does not look at
	// them. A function type written as a type never has any: only a
	// declaration binds them.
	TypeParams []TypeVar
	Params     []Type
	// Return is the type of the value returned on success. A function that
	// returns no value on success (`fn validate(x int) error`) has an unknown
	// Return and NoValue.
	Return Type
	// MayFail is set for a function declared to fail, `int | error` or `error`:
	// a call of it gives a ResultType. Equals does not look at it, because
	// whether one function may stand for another is not symmetric: see FailFits.
	MayFail bool
	// NoValue is set for a function declared with `error` alone: it returns
	// nothing on success, so a call of it has a result with no value, and what
	// `?` and `catch` make of that is not a value.
	NoValue bool
	// NoResult is set for a function type written with no result at all
	// (`fn(string)`): it declares that the function cannot fail, unlike a type
	// that is simply not known, such as a lambda's.
	NoResult bool
	// Effect is set for a function that may have side effects (meow: pounce
	// paw, whisker: effect fn). Equals does not look at it: whether one
	// function may stand for another is not symmetric, see EffectFits.
	Effect bool
}

// Result is the type a complete call of the function has: its Return type, or,
// for a function that may fail, a ResultType holding it.
func (f FuncType) Result() Type {
	if !f.MayFail {
		return f.Return
	}
	if f.NoValue {
		return ResultType{}
	}
	return ResultType{Value: f.Return}
}

// FailFits reports whether a function of type src, as far as whether it may
// fail goes, may stand where a function of type dst is wanted. A function that
// cannot fail fits anywhere. One that may fail fits a type that says it may,
// and one with no declared result (it is not checked, as a lambda is not), and
// nothing else.
func FailFits(dst, src FuncType) bool {
	if !src.MayFail || dst.MayFail {
		return true
	}
	// A type written with no result says it cannot fail. One that was never
	// written is the unknown one.
	return !dst.NoResult && (dst.Return == nil || IsAny(dst.Return))
}

// EffectFits reports whether a function of type src, as far as its effect goes,
// may stand where a function of type dst is wanted. A pure function fits
// anywhere; one with effects fits only a type that says it has them.
func EffectFits(dst, src FuncType) bool {
	return !src.Effect || dst.Effect
}

// String writes a function type the way a program writes one: paw(int) bool.
// An unknown return type is left out, as it is written.
func (f FuncType) String() string {
	var s strings.Builder
	if f.Effect {
		s.WriteString("pounce ")
	}
	s.WriteString("paw(")
	for i, p := range f.Params {
		if i > 0 {
			s.WriteString(", ")
		}
		s.WriteString(p.String())
	}
	s.WriteString(")")
	writeResult(&s, f.Return, f.MayFail, Type.String, "furball")
	return s.String()
}

// writeResult writes the result of a function type: its return type, then
// `| error` after it when it may fail. A function that may fail and returns no
// value writes the error alone.
func writeResult(s *strings.Builder, ret Type, mayFail bool, spell func(Type) string, errWord string) {
	hasRet := ret != nil && !IsAny(ret)
	if hasRet {
		s.WriteString(" ")
		s.WriteString(spell(ret))
	}
	if mayFail {
		if hasRet {
			s.WriteString(" |")
		}
		s.WriteString(" ")
		s.WriteString(errWord)
	}
}

// Equals reports whether two function types agree. A parameter or return
// type that is unknown on either side agrees with anything, as an unknown list
// element does: `paw(x) { x * 2 }` is a fine `paw(int) int`.
func (f FuncType) Equals(t Type) bool {
	o, ok := Unwrap(t).(FuncType)
	if !ok || len(f.Params) != len(o.Params) {
		return false
	}
	for i := range f.Params {
		if !gradualEquals(f.Params[i], o.Params[i]) {
			return false
		}
	}
	return gradualEquals(f.Return, o.Return)
}

// gradualEquals compares two types inside a function type. A breed is the
// type it names, on either side, so both are unwrapped first: KittyType's own
// Equals does not see through an alias.
func gradualEquals(a, b Type) bool {
	if a == nil || b == nil {
		return true
	}
	a, b = Unwrap(a), Unwrap(b)
	if IsAny(a) || IsAny(b) {
		return true
	}
	return a.Equals(b)
}

// KittyFieldType represents a field in a kitty type.
type KittyFieldType struct {
	Name string
	Type Type
}

// KittyType represents a user-defined struct type.
type KittyType struct {
	Name   string
	Fields []KittyFieldType
	// Params are the type parameters of a generic kitty (or of the sum a
	// variant belongs to); Args instantiate them. See the package comment.
	Params []TypeVar
	Args   []Type
}

func (k KittyType) String() string { return nameWithArgs(k.Name, k.Args) }
func (k KittyType) Equals(t Type) bool {
	o, ok := t.(KittyType)
	return ok && k.Name == o.Name && argsEqual(k.Args, o.Args)
}

// VariantType is one alternative of a sum type: the constructor's name and
// the fields it carries.
type VariantType struct {
	Name   string
	Fields []KittyFieldType
}

// SumType represents a sum kitty: a value that is exactly one of several
// variants (kitty Option { Some(value), None }). It is nominal, like a kitty.
type SumType struct {
	Name     string
	Variants []VariantType
	// Params are the type parameters of a generic sum (`Option[T]`), as the
	// declaration names them; Args instantiate them (`Option[int]`). A sum with
	// Params and no Args is the bare name, whose arguments are unknown.
	Params []TypeVar
	Args   []Type
}

func (s SumType) String() string { return nameWithArgs(s.Name, s.Args) }
func (s SumType) Equals(t Type) bool {
	o, ok := Unwrap(t).(SumType)
	return ok && s.Name == o.Name && argsEqual(s.Args, o.Args)
}

// Variant returns the variant of the given name.
func (s SumType) Variant(name string) (VariantType, bool) {
	for _, v := range s.Variants {
		if v.Name == name {
			return v, true
		}
	}
	return VariantType{}, false
}

// Unwrap resolves AliasType wrappers recursively, returning the underlying type.
// Non-alias types are returned unchanged.
func Unwrap(t Type) Type {
	for {
		a, ok := t.(AliasType)
		if !ok {
			return t
		}
		t = a.Underlying
	}
}

// AliasType represents a type alias (breed). It is transparent: an AliasType
// equals its underlying type.
type AliasType struct {
	Name       string
	Underlying Type
	// Params are the type parameters of a generic alias (`Pred[T]`). Only the
	// declaration, as it is kept in the checker's table, has them: a use of the
	// alias is expanded, so its Underlying already holds the arguments.
	Params []TypeVar
}

func (a AliasType) String() string { return a.Name }
func (a AliasType) Equals(t Type) bool {
	return Unwrap(a).Equals(Unwrap(t))
}

// CollarType represents a newtype (collar). It is nominal: two CollarTypes
// are equal only if they share the same name.
type CollarType struct {
	Name       string
	Underlying Type
}

func (c CollarType) String() string { return c.Name }
func (c CollarType) Equals(t Type) bool {
	o, ok := t.(CollarType)
	return ok && c.Name == o.Name
}

// TrickMethodSig represents a method signature in a trick.
type TrickMethodSig struct {
	Name       string
	ParamTypes []Type
	ReturnType Type
	// MayFail is set for a method declared to fail; see FuncType.MayFail.
	MayFail bool
	// NoValue is set for a method declared with `error` alone.
	NoValue bool
	// Effect is set for a method declared with the effect marker.
	Effect bool
}

// TrickType represents a trick (interface) definition.
type TrickType struct {
	Name    string
	Methods []TrickMethodSig
}

func (t TrickType) String() string { return t.Name }
func (t TrickType) Equals(other Type) bool {
	o, ok := other.(TrickType)
	return ok && t.Name == o.Name
}

// IsAny reports whether t is AnyType.
func IsAny(t Type) bool {
	_, ok := t.(AnyType)
	return ok
}

// IsNumeric reports whether t is IntType or FloatType.
func IsNumeric(t Type) bool {
	switch t.(type) {
	case IntType, FloatType:
		return true
	}
	return false
}

// Spell writes t as String does, except that the words meow spells built-in
// types with — furball, basket[…], paw(…) — go through spell, so another
// dialect can name them its own way. A type the program declared keeps its
// own name, even when that name is one of meow's words.
func Spell(t Type, spell func(string) string) string {
	switch t := t.(type) {
	case FurballType:
		return spell("furball")
	case ResultType:
		if t.Value == nil {
			return spell("furball")
		}
		return Spell(t.Value, spell) + " | " + spell("furball")
	case ListType:
		return "list[" + Spell(t.Elem, spell) + "]"
	case MapType:
		return spell("basket") + "[" + Spell(t.Val, spell) + "]"
	case FuncType:
		var s strings.Builder
		if t.Effect {
			s.WriteString(spell("pounce"))
			s.WriteString(" ")
		}
		s.WriteString(spell("paw"))
		s.WriteString("(")
		for i, p := range t.Params {
			if i > 0 {
				s.WriteString(", ")
			}
			s.WriteString(Spell(p, spell))
		}
		s.WriteString(")")
		writeResult(&s, t.Return, t.MayFail, func(x Type) string { return Spell(x, spell) }, spell("furball"))
		return s.String()
	}
	return t.String()
}
