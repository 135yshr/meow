package types

// NumKind names one of the sized numeric types: the integers of a given width
// and signedness, and float32. They exist in Whisker only; meow's numbers are
// int and float.
type NumKind int

// The sized numeric kinds. uint is 64 bits wide, as int is.
const (
	Int8 NumKind = iota + 1
	Int16
	Int32
	Int64
	Uint
	Uint8
	Uint16
	Uint32
	Uint64
	Float32
)

var numKindNames = map[NumKind]string{
	Int8: "int8", Int16: "int16", Int32: "int32", Int64: "int64",
	Uint: "uint", Uint8: "uint8", Uint16: "uint16", Uint32: "uint32", Uint64: "uint64",
	Float32: "float32",
}

func (k NumKind) String() string { return numKindNames[k] }

// Bits is how many bits wide a value of the kind is.
func (k NumKind) Bits() int {
	switch k {
	case Int8, Uint8:
		return 8
	case Int16, Uint16:
		return 16
	case Int32, Uint32, Float32:
		return 32
	}
	return 64
}

// Signed reports whether the kind is a signed integer.
func (k NumKind) Signed() bool {
	switch k {
	case Int8, Int16, Int32, Int64:
		return true
	}
	return false
}

// IsFloat reports whether the kind is a floating-point kind.
func (k NumKind) IsFloat() bool { return k == Float32 }

// GoType is the Go type a value of the kind is generated as. int64 and uint
// share Go types with meow's int and with uint64: the checker keeps them
// apart, and Go need not.
func (k NumKind) GoType() string {
	if k == Uint {
		return "uint64"
	}
	return k.String()
}

// Fits reports whether an integer constant fits the kind. A constant is given
// by its magnitude and sign so that the whole range of uint64 can be asked
// about.
func (k NumKind) Fits(magnitude uint64, negative bool) bool {
	if k.IsFloat() {
		return true
	}
	bits := uint(k.Bits())
	if k.Signed() {
		limit := uint64(1) << (bits - 1)
		if negative {
			return magnitude <= limit
		}
		return magnitude < limit
	}
	if negative {
		return magnitude == 0
	}
	return bits == 64 || magnitude < uint64(1)<<bits
}

// NumType is a sized numeric type.
type NumType struct {
	Kind NumKind
}

func (n NumType) String() string { return n.Kind.String() }
func (n NumType) Equals(t Type) bool {
	o, ok := Unwrap(t).(NumType)
	return ok && o.Kind == n.Kind
}

// numericNames are the predeclared numeric type names a conversion or an
// annotation can use, by the type each names. byte and rune are aliases of
// uint8 and int32; float64 is float.
var numericNames = map[string]Type{
	"int":     IntType{},
	"float":   FloatType{},
	"float64": FloatType{},
	"int8":    NumType{Int8},
	"int16":   NumType{Int16},
	"int32":   NumType{Int32},
	"rune":    NumType{Int32},
	"int64":   NumType{Int64},
	"uint":    NumType{Uint},
	"uint8":   NumType{Uint8},
	"byte":    NumType{Uint8},
	"uint16":  NumType{Uint16},
	"uint32":  NumType{Uint32},
	"uint64":  NumType{Uint64},
	"float32": NumType{Float32},
}

// NumericByName answers the numeric type a predeclared name stands for.
func NumericByName(name string) (Type, bool) {
	t, ok := numericNames[name]
	return t, ok
}
