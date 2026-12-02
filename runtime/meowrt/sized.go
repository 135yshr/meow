package meowrt

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// NumKind names a sized numeric type: an integer of a given width and
// signedness, or float32. Whisker has them; meow's numbers are Int and Float,
// and a meow program never makes a Sized value.
type NumKind uint8

// The sized kinds, numbered as pkg/types numbers them. uint is 64 bits wide.
const (
	KInt8 NumKind = iota + 1
	KInt16
	KInt32
	KInt64
	KUint
	KUint8
	KUint16
	KUint32
	KUint64
	KFloat32
)

var kindNames = [...]string{
	KInt8: "int8", KInt16: "int16", KInt32: "int32", KInt64: "int64",
	KUint: "uint", KUint8: "uint8", KUint16: "uint16", KUint32: "uint32", KUint64: "uint64",
	KFloat32: "float32",
}

func (k NumKind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return "number"
}

func (k NumKind) bits() uint {
	switch k {
	case KInt8, KUint8:
		return 8
	case KInt16, KUint16:
		return 16
	case KInt32, KUint32, KFloat32:
		return 32
	}
	return 64
}

func (k NumKind) signed() bool { return k >= KInt8 && k <= KInt64 }

// Sized is a value of a sized numeric kind. An integer is held as its bits,
// truncated to the kind's width — which is what makes arithmetic on it wrap
// around as Go's does. A float32 is held as math.Float32bits of its value.
type Sized struct {
	Kind NumKind
	Bits uint64
}

// Number is every Go type a Sized value can be made from or read as.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// NewSized makes a value of kind k. An integer kind keeps the low bits of v,
// as a Go conversion does; float32 rounds v to float32.
func NewSized[T Number](k NumKind, v T) *Sized {
	if k == KFloat32 {
		return &Sized{Kind: k, Bits: uint64(math.Float32bits(float32(v)))}
	}
	return sizedFromBits(k, uint64(v))
}

// sizedFromBits truncates bits to the kind's width.
func sizedFromBits(k NumKind, bits uint64) *Sized {
	if w := k.bits(); w < 64 {
		bits &= uint64(1)<<w - 1
	}
	return &Sized{Kind: k, Bits: bits}
}

// int64Val reads an integer kind as a signed 64-bit value: sign-extended for a
// signed kind, as is for an unsigned one.
func (s *Sized) int64Val() int64 {
	if s.Kind.signed() {
		w := s.Kind.bits()
		return int64(s.Bits<<(64-w)) >> (64 - w)
	}
	return int64(s.Bits)
}

func (s *Sized) float() float64 {
	switch {
	case s.Kind == KFloat32:
		return float64(math.Float32frombits(uint32(s.Bits)))
	case s.Kind.signed():
		return float64(s.int64Val())
	}
	return float64(s.Bits)
}

// Type names the value's kind.
func (s *Sized) Type() string { return s.Kind.String() }

// String writes the value in full: an unsigned value as large as uint64 allows
// is written as it is, not as the negative number its bits would be.
func (s *Sized) String() string {
	switch {
	case s.Kind == KFloat32:
		return fmt.Sprintf("%g", math.Float32frombits(uint32(s.Bits)))
	case s.Kind.signed():
		return strconv.FormatInt(s.int64Val(), 10)
	}
	return strconv.FormatUint(s.Bits, 10)
}

// IsTruthy reports whether the value is not zero.
func (s *Sized) IsTruthy() bool {
	if s.Kind == KFloat32 {
		return math.Float32frombits(uint32(s.Bits)) != 0
	}
	return s.Bits != 0
}

// AsSized reads a value as the Go type T. A Sized value is converted to T; an
// Int or a Float — an untyped number met at run time — likewise. Anything
// else fails, as AsInt does.
func AsSized[T Number](v Value) T {
	switch v := v.(type) {
	case *Sized:
		switch {
		case v.Kind == KFloat32:
			return T(math.Float32frombits(uint32(v.Bits)))
		case v.Kind.signed():
			return T(v.int64Val())
		}
		return T(v.Bits)
	case *Int:
		return T(v.Val)
	case *Byte:
		return T(v.Val)
	case *Float:
		return T(v.Val)
	case *Furball:
		panic(v.Message)
	case nil:
		panic("Hiss! expected a number but got nil, nya~")
	}
	panic(fmt.Sprintf("Hiss! expected a number but got %s, nya~", v.Type()))
}

// Convert converts a number to kind k, as a Go conversion would: an integer
// keeps its low bits, a float is truncated toward zero.
func Convert(v Value, k NumKind) Value {
	// A Furball on its way up passes through; one a program caught and holds
	// as a value is an error value, which is not a number.
	if f, ok := AsFurball(v); ok {
		return f
	}
	switch v := v.(type) {
	case *Sized:
		if v.Kind == KFloat32 {
			return floatTo(k, v.float())
		}
		if k == KFloat32 {
			return NewSized(k, v.float())
		}
		return sizedFromBits(k, uint64(v.int64Val()))
	case *Int:
		return NewSized(k, v.Val)
	case *Byte:
		return NewSized(k, v.Val)
	case *Float:
		return floatTo(k, v.Val)
	case *String:
		return parseSized(k, v.Val)
	}
	return &Furball{Message: fmt.Sprintf("Hiss! Cannot convert %s to %s, nya~", v.Type(), k)}
}

// parseSized reads text as a number of kind k. Text that is not a number, or
// one outside the kind's range, is a Furball: unlike a number, text has no
// low bits to keep.
func parseSized(k NumKind, text string) Value {
	t := strings.TrimSpace(text)
	switch {
	case k == KFloat32:
		if f, err := strconv.ParseFloat(t, 32); err == nil {
			return NewSized(k, f)
		}
	case k.signed():
		if n, err := strconv.ParseInt(t, 10, int(k.bits())); err == nil {
			return NewSized(k, n)
		}
	default:
		if n, err := strconv.ParseUint(t, 10, int(k.bits())); err == nil {
			return NewSized(k, n)
		}
	}
	return &Furball{Message: fmt.Sprintf("Hiss! Cannot read %q as %s, nya~", text, k)}
}

func floatTo(k NumKind, f float64) Value {
	if k == KFloat32 {
		return NewSized(k, f)
	}
	if k.signed() {
		return NewSized(k, int64(f))
	}
	return NewSized(k, uint64(f))
}

// ConvertInt converts a number to int.
func ConvertInt(v Value) Value {
	if f, ok := AsFurball(v); ok {
		return f
	}
	switch v := v.(type) {
	case *Int:
		return v
	case *Sized:
		if v.Kind == KFloat32 {
			return NewInt(int64(v.float()))
		}
		return NewInt(v.int64Val())
	case *Byte:
		return NewInt(int64(v.Val))
	case *Float:
		return NewInt(int64(v.Val))
	case *String:
		return ToInt(v)
	}
	return &Furball{Message: fmt.Sprintf("Hiss! Cannot convert %s to int, nya~", v.Type())}
}

// ConvertFloat converts a number to float.
func ConvertFloat(v Value) Value {
	if f, ok := AsFurball(v); ok {
		return f
	}
	switch v := v.(type) {
	case *Float:
		return v
	case *Sized:
		return NewFloat(v.float())
	case *Int:
		return NewFloat(float64(v.Val))
	case *Byte:
		return NewFloat(float64(v.Val))
	case *String:
		return ToFloat(v)
	}
	return &Furball{Message: fmt.Sprintf("Hiss! Cannot convert %s to float, nya~", v.Type())}
}

// sizedOperands reads two operands as Sized values of one kind. A plain
// number on one side takes the kind of the Sized value on the other — it is an
// untyped constant met at run time, as `x + 1` writes one. ok is false when
// neither side is Sized, which leaves the operands to the other operators;
// fb is set when the two kinds cannot meet.
func sizedOperands(verb string, a, b Value) (x, y *Sized, fb *Furball, ok bool) {
	sa, aok := a.(*Sized)
	sb, bok := b.(*Sized)
	if !aok && !bok {
		return nil, nil, nil, false
	}
	if !aok {
		sa, aok = adoptKind(a, sb.Kind)
	}
	if !bok {
		sb, bok = adoptKind(b, sa.Kind)
	}
	if !aok || !bok || sa.Kind != sb.Kind {
		return nil, nil, &Furball{Message: fmt.Sprintf("Hiss! Cannot %s %s and %s, nya~", verb, a.Type(), b.Type())}, true
	}
	return sa, sb, nil, true
}

// adoptKind reads a plain number as kind k.
func adoptKind(v Value, k NumKind) (*Sized, bool) {
	switch v := v.(type) {
	case *Int:
		return NewSized(k, v.Val), true
	case *Float:
		if k == KFloat32 {
			return NewSized(k, v.Val), true
		}
	}
	return nil, false
}

var divisionByZero = &Furball{Message: "Hiss! Division by zero, nya~"}

// sizedArith applies an arithmetic operator to two Sized operands of one kind,
// wrapping the result to the kind's width.
func sizedArith(op byte, x, y *Sized) Value {
	k := x.Kind
	if k == KFloat32 {
		a, b := math.Float32frombits(uint32(x.Bits)), math.Float32frombits(uint32(y.Bits))
		var r float32
		switch op {
		case '+':
			r = a + b
		case '-':
			r = a - b
		case '*':
			r = a * b
		case '/':
			if b == 0 {
				return &Furball{Message: divisionByZero.Message}
			}
			r = a / b
		default:
			return &Furball{Message: fmt.Sprintf("Hiss! Cannot modulo %s and %s, nya~", k, k)}
		}
		return NewSized(k, r)
	}
	if (op == '/' || op == '%') && y.Bits == 0 {
		return &Furball{Message: divisionByZero.Message}
	}
	if k.signed() {
		a, b := x.int64Val(), y.int64Val()
		var r int64
		switch op {
		case '+':
			r = a + b
		case '-':
			r = a - b
		case '*':
			r = a * b
		case '/':
			r = a / b
		case '%':
			r = a % b
		}
		return sizedFromBits(k, uint64(r))
	}
	a, b := x.Bits, y.Bits
	var r uint64
	switch op {
	case '+':
		r = a + b
	case '-':
		r = a - b
	case '*':
		r = a * b
	case '/':
		r = a / b
	case '%':
		r = a % b
	}
	return sizedFromBits(k, r)
}

// sizedCompare answers -1, 0 or 1 as x is less than, equal to or greater than
// y, both of one kind. A NaN is unordered: it is neither less than, equal to
// nor greater than anything, and ordered is false.
func sizedCompare(x, y *Sized) (c int, ordered bool) {
	switch {
	case x.Kind == KFloat32:
		a, b := x.float(), y.float()
		switch {
		case a < b:
			return -1, true
		case a > b:
			return 1, true
		case a == b:
			return 0, true
		}
		return 0, false
	case x.Kind.signed():
		a, b := x.int64Val(), y.int64Val()
		switch {
		case a < b:
			return -1, true
		case a > b:
			return 1, true
		}
		return 0, true
	}
	switch {
	case x.Bits < y.Bits:
		return -1, true
	case x.Bits > y.Bits:
		return 1, true
	}
	return 0, true
}

// sizedBinary applies a binary operator when either operand is Sized. ok is
// false when neither is, leaving the operands to the operator's own cases.
func sizedBinary(op string, a, b Value) (result Value, ok bool) {
	verb, arith := "compare", true
	switch op {
	case "+":
		verb = "add"
	case "-":
		verb = "subtract"
	case "*":
		verb = "multiply"
	case "/":
		verb = "divide"
	case "%":
		verb = "modulo"
	default:
		arith = false
	}
	x, y, fb, ok := sizedOperands(verb, a, b)
	if !ok {
		return nil, false
	}
	if fb != nil {
		return fb, true
	}
	if arith {
		return sizedArith(op[0], x, y), true
	}
	c, ordered := sizedCompare(x, y)
	if !ordered {
		return NewBool(false), true
	}
	switch op {
	case "==":
		return NewBool(c == 0), true
	case "<":
		return NewBool(c < 0), true
	case ">":
		return NewBool(c > 0), true
	case "<=":
		return NewBool(c <= 0), true
	case ">=":
		return NewBool(c >= 0), true
	}
	return nil, false
}

// negateSized negates a Sized value, wrapping as Go does.
func negateSized(s *Sized) Value {
	if s.Kind == KFloat32 {
		return NewSized(s.Kind, -s.float())
	}
	return sizedFromBits(s.Kind, -s.Bits)
}
