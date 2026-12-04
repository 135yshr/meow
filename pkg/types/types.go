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

// ByteType represents the byte type. At runtime, bytes are stored as Int (int64)
// but the type system distinguishes them for type safety.
type ByteType struct{}

func (ByteType) String() string     { return "byte" }
func (ByteType) Equals(t Type) bool { _, ok := Unwrap(t).(ByteType); return ok }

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

// FurballType represents an error (Furball) type.
//
// Carries, when set, is the type of the value the error is known to carry: the
// error a handler is given for a call to a function that fails with only a
// ParseError carries a ParseError. It is nil for an error nothing is known
// about, which is every other error — a message, or a runtime fault.
type FurballType struct{ Carries Type }

func (FurballType) String() string     { return "furball" }
func (FurballType) Equals(t Type) bool { _, ok := Unwrap(t).(FurballType); return ok }

// AnyType is an internal fallback type for built-in operations whose types
// cannot be statically determined (e.g. head, tail, gag). User code must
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
	Params []Type
	// Return is the type of the value returned on success. A function that
	// fails and returns no value on success (`fn validate(x int) error`) has an
	// unknown Return and a Fail.
	Return Type
	// Fail is what the function declares it may fail with: nil when it declares
	// nothing, a FurballType (with no Carries) for `| error`, and the type
	// itself for `| ParseError`. Equals does not look at it, because whether
	// one function may stand for another is not symmetric: see FailFits. The
	// check on what a call may do with a failure is made where the call is
	// written.
	Fail Type
	// NoValue is set for a function declared with `error` alone: it returns
	// nothing on success, so a call of it is a statement and not a value.
	NoValue bool
	// NoResult is set for a function type written with no result at all
	// (`fn(string)`): it declares that the function cannot fail, unlike a type
	// that is simply not known, such as a lambda's.
	NoResult bool
}

// Fails reports whether the function declares that it may fail.
func (f FuncType) Fails() bool { return f.Fail != nil }

// FailFits reports whether a function of type src, as far as what it declares
// it may fail with goes, may stand where a function of type dst is wanted. A
// function that cannot fail fits anywhere, and so does one with no declared
// result (it is not checked, as a lambda is not). A function that may fail
// fits only a type that says it may, and with a kind of error it covers:
// `| ParseError` fits `| error` and `| ParseError`, `| error` fits only
// `| error`.
func FailFits(dst, src FuncType) bool {
	if src.Fail == nil {
		return true
	}
	if dst.Fail == nil {
		// A type written with no result says it cannot fail. One that was
		// never written is the unknown one.
		return !dst.NoResult && (dst.Return == nil || IsAny(dst.Return))
	}
	if _, anyKind := dst.Fail.(FurballType); anyKind {
		return true
	}
	if _, anyKind := src.Fail.(FurballType); anyKind {
		return false
	}
	return Unwrap(dst.Fail).Equals(Unwrap(src.Fail))
}

// String writes a function type the way a program writes one: paw(int) bool.
// An unknown return type is left out, as it is written.
func (f FuncType) String() string {
	var s strings.Builder
	s.WriteString("paw(")
	for i, p := range f.Params {
		if i > 0 {
			s.WriteString(", ")
		}
		s.WriteString(p.String())
	}
	s.WriteString(")")
	writeResult(&s, f.Return, f.Fail, Type.String)
	return s.String()
}

// writeResult writes the result of a function type: its return type, then
// `| error` (or the type it fails with) when it may fail. A function that
// fails and returns no value writes the error alone.
func writeResult(s *strings.Builder, ret, fail Type, spell func(Type) string) {
	hasRet := ret != nil && !IsAny(ret)
	if hasRet {
		s.WriteString(" ")
		s.WriteString(spell(ret))
	}
	if fail != nil {
		if hasRet {
			s.WriteString(" |")
		}
		s.WriteString(" ")
		s.WriteString(spell(fail))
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
}

func (k KittyType) String() string { return k.Name }
func (k KittyType) Equals(t Type) bool {
	o, ok := t.(KittyType)
	return ok && k.Name == o.Name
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
}

func (s SumType) String() string { return s.Name }
func (s SumType) Equals(t Type) bool {
	o, ok := Unwrap(t).(SumType)
	return ok && s.Name == o.Name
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
	// Fail is what the method declares it may fail with; see FuncType.Fail.
	Fail Type
	// NoValue is set for a method declared with `error` alone.
	NoValue bool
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

// IsNumeric reports whether t is IntType, ByteType, FloatType or a sized
// NumType.
func IsNumeric(t Type) bool {
	switch t.(type) {
	case IntType, ByteType, FloatType, NumType:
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
	case ListType:
		return "list[" + Spell(t.Elem, spell) + "]"
	case MapType:
		return spell("basket") + "[" + Spell(t.Val, spell) + "]"
	case FuncType:
		var s strings.Builder
		s.WriteString(spell("paw"))
		s.WriteString("(")
		for i, p := range t.Params {
			if i > 0 {
				s.WriteString(", ")
			}
			s.WriteString(Spell(p, spell))
		}
		s.WriteString(")")
		writeResult(&s, t.Return, t.Fail, func(x Type) string { return Spell(x, spell) })
		return s.String()
	}
	return t.String()
}
