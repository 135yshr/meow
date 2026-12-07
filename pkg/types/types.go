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
func (IntType) Equals(t Type) bool { _, ok := Peel(t).(IntType); return ok }

// FloatType represents the float type.
type FloatType struct{}

func (FloatType) String() string     { return "float" }
func (FloatType) Equals(t Type) bool { _, ok := Peel(t).(FloatType); return ok }

// UIntType represents the uint type: an unsigned 64-bit integer, 0 up to
// 2^64-1. It never mixes with int.
type UIntType struct{}

func (UIntType) String() string     { return "uint" }
func (UIntType) Equals(t Type) bool { _, ok := Peel(t).(UIntType); return ok }

// StringType represents the string type.
type StringType struct{}

func (StringType) String() string     { return "string" }
func (StringType) Equals(t Type) bool { _, ok := Peel(t).(StringType); return ok }

// BoolType represents the bool type.
type BoolType struct{}

func (BoolType) String() string     { return "bool" }
func (BoolType) Equals(t Type) bool { _, ok := Peel(t).(BoolType); return ok }

// UnitType is the type of what has no value: an if without an else, a call of
// print, a function declared to return unit. It is a type of its own, so it is
// not a number nor a string, and a branch that has a value cannot stand where
// there is none. It is written `unit` (meow: unit).
type UnitType struct{}

func (UnitType) String() string     { return "unit" }
func (UnitType) Equals(t Type) bool { _, ok := Peel(t).(UnitType); return ok }

// AnyType is the type of a value whose type is not known until it runs: what
// a built-in operation answers when it cannot say (e.g. head of an unknown
// list), and what Go gives back for an `any`. A program writes it `mystery`
// (Whisker: `Dynamic`); the checker treats it gradually, as it always has.
type AnyType struct{}

func (AnyType) String() string     { return "any" }
func (AnyType) Equals(t Type) bool { _, ok := t.(AnyType); return ok }

// ListType represents a list type with element type.
type ListType struct{ Elem Type }

func (l ListType) String() string { return "list[" + l.Elem.String() + "]" }
func (l ListType) Equals(t Type) bool {
	o, ok := Peel(t).(ListType)
	if !ok {
		return false
	}
	// list[any] matches any list type (covariant)
	if IsAny(l.Elem) || IsAny(o.Elem) {
		return true
	}
	return l.Elem.Equals(o.Elem)
}

// DecoderType is the type of a decoder: a value that reads a value of unknown
// type as an Elem. It is written `Decoder[T]` (meow: `palate[T]`), and bare it
// is a decoder of what is not known.
type DecoderType struct{ Elem Type }

func (d DecoderType) String() string { return "palate[" + d.Elem.String() + "]" }
func (d DecoderType) Equals(t Type) bool {
	o, ok := Unwrap(t).(DecoderType)
	return ok && gradualEquals(d.Elem, o.Elem)
}

// TupleType represents a tuple: a fixed number, two or more, of values each
// with a type of its own, written (int, string). Unit is the tuple of none and
// stays UnitType, so Elems always holds at least two.
type TupleType struct{ Elems []Type }

func (t TupleType) String() string {
	parts := make([]string, len(t.Elems))
	for i, e := range t.Elems {
		parts[i] = e.String()
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

// Equals compares element by element. An element of unknown type agrees with
// anything on the other side, as an unknown list element does.
func (t TupleType) Equals(o Type) bool {
	u, ok := Peel(o).(TupleType)
	if !ok || len(t.Elems) != len(u.Elems) {
		return false
	}
	for i := range t.Elems {
		if !gradualEquals(t.Elems[i], u.Elems[i]) {
			return false
		}
	}
	return true
}

// MapType represents a basket: a dictionary keyed by strings.
//
// The key type is fixed — a map literal only accepts string keys — so only the
// value type varies.
type MapType struct{ Val Type }

func (m MapType) String() string { return "basket[" + m.Val.String() + "]" }
func (m MapType) Equals(t Type) bool {
	o, ok := Peel(t).(MapType)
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
	// Return is the type the function returns; unknown for a lambda that does
	// not say.
	Return Type
	// Effect is set for a function that may have side effects (meow: pounce
	// paw, whisker: effect fn). Equals does not look at it: whether one
	// function may stand for another is not symmetric, see EffectFits.
	Effect bool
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
	if f.Return != nil && !IsAny(f.Return) {
		s.WriteString(" ")
		s.WriteString(f.Return.String())
	}
	return s.String()
}

// Equals reports whether two function types agree. A parameter or return
// type that is unknown on either side agrees with anything, as an unknown list
// element does: `paw(x) { x * 2 }` is a fine `paw(int) int`.
func (f FuncType) Equals(t Type) bool {
	o, ok := Peel(t).(FuncType)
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
	a, b = Peel(a), Peel(b)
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

func (s SumType) String() string {
	return nameWithArgs(strings.TrimPrefix(s.Name, "__"), s.Args)
}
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

// IsAny reports whether t is AnyType.
func IsAny(t Type) bool {
	_, ok := t.(AnyType)
	return ok
}

// IsNumeric reports whether t is IntType, UIntType or FloatType.
func IsNumeric(t Type) bool {
	switch t.(type) {
	case IntType, UIntType, FloatType:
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
	case IntType:
		return spell("int")
	case FloatType:
		return spell("float")
	case UIntType:
		return spell("uint")
	case StringType:
		return spell("string")
	case BoolType:
		return spell("bool")
	case UnitType:
		return spell("unit")
	case AnyType:
		return spell("mystery")
	case ListType:
		return spell("list") + "[" + Spell(t.Elem, spell) + "]"
	case MapType:
		return spell("basket") + "[" + Spell(t.Val, spell) + "]"
	case DecoderType:
		return spell("palate") + "[" + Spell(t.Elem, spell) + "]"
	case TupleType:
		parts := make([]string, len(t.Elems))
		for i, e := range t.Elems {
			parts[i] = Spell(e, spell)
		}
		return "(" + strings.Join(parts, ", ") + ")"
	case SumType:
		name := t.Name
		if word, ok := strings.CutPrefix(name, "__"); ok {
			// The predeclared sums are the dialect's own words (meow: hunt,
			// landing); the spell function leaves a declared one as it is.
			name = spell(word)
		}
		return spellWithArgs(name, t.Args, spell)
	case KittyType:
		return spellWithArgs(t.Name, t.Args, spell)
	case GoType:
		if t.Pointee != nil {
			return "*" + Spell(t.Pointee, spell)
		}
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
		if t.Return != nil && !IsAny(t.Return) {
			s.WriteString(" ")
			s.WriteString(Spell(t.Return, spell))
		}
		return s.String()
	}
	return t.String()
}

func spellWithArgs(name string, args []Type, spell func(string) string) string {
	if len(args) == 0 {
		return name
	}
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = Spell(a, spell)
	}
	return name + "[" + strings.Join(parts, ", ") + "]"
}
