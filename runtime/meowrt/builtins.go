package meowrt

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Seed states one entry of a fuzz corpus, and answers with catnap.
//
// Only `meow test -fuzz` has anything to do with a seed call: it reads the
// calls out of a fuzz target's body before that body is generated. Everywhere
// else the call is this, which exists so that the arguments are arguments —
// evaluated where they are written, the way Meow evaluates every other call's.
// Codegen used to answer a seed call with the catnap alone and splice the
// argument expressions into nothing, so a side effect written in one never
// happened, while the playground's interpreter ran it (#151).
func Seed(args ...Value) Value {
	return NewNil()
}

// Nya prints its arguments (the Meow print function). An error value prints as
// its message, like any other value.
func Nya(args ...Value) Value {
	parts := make([]string, len(args))
	for i, v := range args {
		parts[i] = v.String()
	}
	for i, p := range parts {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(p)
	}
	fmt.Println()
	return NewNil()
}

// Hiss raises an error with the given message, returning a Furball value
// that propagates through the runtime as a value (no panic).
//
// A single argument that is a user-defined value (a variant, a struct or a
// collar) makes a structured error: the error carries that value, and a
// constructor pattern in match is tried against it. Failing with an error that
// carries a value fails again with the same value. Every other call joins its
// arguments into a message.
func Hiss(args ...Value) Value {
	if len(args) == 1 {
		switch v := args[0].(type) {
		case *Kitty:
			return &Furball{Raised: true, Payload: v}
		case *Furball:
			// Failing with an error fails again with the same error.
			return &Furball{Message: v.Message, Raised: true, Payload: v.Payload}
		}
	}
	parts := make([]string, len(args))
	for i, v := range args {
		parts[i] = v.String()
	}
	if len(parts) == 0 {
		return &Furball{Message: "Hiss!", Raised: true}
	}
	return &Furball{Message: "Hiss! " + strings.Join(parts, " "), Raised: true}
}

// Call invokes a function value with the given arguments.
// If the function has a fixed arity and fewer arguments are supplied,
// it returns a partially applied function. Calling a failure is a defect.
func Call(fn Value, args ...Value) Value {
	if e, ok := fn.(*Furball); ok {
		return Defect("Hiss! a failure is not callable (it said: %s); handle it with ? or ~> first, nya~", e.Msg())
	}
	f, ok := fn.(*Func)
	if !ok {
		return Defect("Hiss! %s is not callable, nya~", fn.Type())
	}
	if f.Arity > 0 {
		if len(args) < f.Arity {
			return PartialApply(f, args...)
		}
		if len(args) > f.Arity {
			return Defect("Hiss! %s expects %d arguments but got %d, nya~", f.Name, f.Arity, len(args))
		}
	}
	// A call that comes back leaves the program where the call was made, not
	// inside the function it returned from. A call that fails never reaches
	// this, so the position of the failure itself is what survives.
	caller := Where()
	result := f.Call(args...)
	// Only a call that succeeded goes back to where it was called from. One that
	// answers with a Furball has failed, and the line it failed on is the one
	// worth reporting.
	if _, failed := AsFurball(result); !failed {
		Here(caller)
	}
	return result
}

// Len returns the length of a string or list.
func Len(v Value) Value {
	switch v := v.(type) {
	case *String:
		return NewInt(int64(len(v.Val)))
	case *List:
		return NewInt(int64(v.Len()))
	case *Map:
		return NewInt(int64(len(v.Items)))
	default:
		return Defect("Hiss! Cannot get length of %s, nya~", v.Type())
	}
}

// ToInt converts a value to an integer. Text that is not a whole number is a
// failure the caller can handle: it came from outside the program. A value of
// any other kind that has no integer to give is a defect.
func ToInt(v Value) Value {
	refuseFailure(v)
	switch v := v.(type) {
	case *Int:
		return v
	case *Sized, *Byte:
		return ConvertInt(v)
	case *Float:
		// Converting NaN, an infinity or an out-of-range float to int64 is
		// implementation-defined in Go; refuse instead of returning garbage.
		if math.IsNaN(v.Val) || math.IsInf(v.Val, 0) || v.Val >= 9223372036854775808.0 || v.Val < -9223372036854775808.0 {
			return Defect("Hiss! Cannot convert %s to Int, nya~", v.String())
		}
		return NewInt(int64(v.Val))
	case *Bool:
		if v.Val {
			return NewInt(1)
		}
		return NewInt(0)
	case *String:
		// Everything a program reads from outside itself — the environment, a
		// file, an HTTP body — arrives as text, so without this there is no way
		// to get a number into a program at all.
		n, err := strconv.ParseInt(strings.TrimSpace(v.Val), 10, 64)
		if err != nil {
			return &Furball{Message: fmt.Sprintf("Hiss! Cannot read %q as an Int, nya~", v.Val)}
		}
		return NewInt(n)
	default:
		return Defect("Hiss! Cannot convert %s to Int, nya~", v.Type())
	}
}

// ToFloat converts a value to a float.
func ToFloat(v Value) Value {
	refuseFailure(v)
	switch v := v.(type) {
	case *Float:
		return v
	case *Sized, *Byte:
		return ConvertFloat(v)
	case *Int:
		return NewFloat(float64(v.Val))
	case *String:
		text := strings.TrimSpace(v.Val)
		f, err := strconv.ParseFloat(text, 64)
		// Text spells a number in plain decimal: not nan or an infinity, not a
		// hexadecimal float, not digits separated by underscores. A program
		// that reads such text should hear that it is not a number, rather
		// than be handed one it cannot convert later.
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || strings.ContainsAny(text, "_xXpP") {
			return &Furball{Message: fmt.Sprintf("Hiss! Cannot read %q as a Float, nya~", v.Val)}
		}
		return NewFloat(f)
	default:
		return Defect("Hiss! Cannot convert %s to Float, nya~", v.Type())
	}
}

// ToString converts a value to a string.
func ToString(v Value) Value {
	// A list of Byte values is what to_bytes produces, and Byte is not produced
	// by anything else, so reassembling it here is unambiguous and makes
	// to_string the inverse of to_bytes. Any other list keeps its display form.
	if l, ok := v.(*List); ok {
		if s, ok := bytesToString(l); ok {
			return NewString(s)
		}
	}
	return NewString(v.String())
}

// bytesToString reassembles a list of Byte values into a string. It reports
// false for an empty list, or one holding anything other than Bytes.
func bytesToString(l *List) (string, bool) {
	if l.Len() == 0 {
		return "", false
	}
	bytes := make([]byte, 0, l.Len())
	for v := range l.Iter() {
		b, ok := v.(*Byte)
		if !ok {
			return "", false
		}
		bytes = append(bytes, b.Val)
	}
	return string(bytes), true
}

// ToBytes converts a string value to a list of Byte values.
func ToBytes(v Value) Value {
	refuseFailure(v)
	s, ok := v.(*String)
	if !ok {
		return Defect("Hiss! Cannot convert %s to bytes, nya~", v.Type())
	}
	bytes := []byte(s.Val)
	elems := make([]Value, len(bytes))
	for i, b := range bytes {
		elems[i] = NewByte(b)
	}
	return NewList(elems...)
}

// ToRunes converts a string value to a list of single-character strings.
func ToRunes(v Value) Value {
	refuseFailure(v)
	s, ok := v.(*String)
	if !ok {
		return Defect("Hiss! Cannot convert %s to runes, nya~", v.Type())
	}
	runes := []rune(s.Val)
	elems := make([]Value, len(runes))
	for i, r := range runes {
		elems[i] = NewString(string(r))
	}
	return NewList(elems...)
}

// refuseFailure ends the program when a builtin is handed a failure: the
// failure was not handled where it arose, and a builtin cannot answer for it.
func refuseFailure(v Value) {
	if e, ok := v.(*Furball); ok {
		Defect("Hiss! a failure was handed to a builtin (it said: %s); handle it with ? or ~> first, nya~", e.Msg())
	}
}
