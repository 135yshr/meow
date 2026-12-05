package meowrt

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Seed states one entry of a fuzz corpus, and answers with ().
//
// Only `meow test -fuzz` has anything to do with a seed call: it reads the
// calls out of a fuzz target's body before that body is generated. Everywhere
// else the call is this, which exists so that the arguments are arguments —
// evaluated where they are written, the way Meow evaluates every other call's.
// Codegen used to answer a seed call with the () alone and splice the
// argument expressions into nothing, so a side effect written in one never
// happened, while the playground's interpreter ran it (#151).
func Seed(args ...Value) Value {
	return NewUnit()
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
	return NewUnit()
}

// Call invokes a function value with the given arguments.
// If the function has a fixed arity and fewer arguments are supplied,
// it returns a partially applied function. Calling a failure is a defect.
func Call(fn Value, args ...Value) Value {
	if e, ok := fn.(*Furball); ok {
		return Defect("Hiss! an error is not callable (it said: %s), nya~", e.Msg())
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
			return ErrOf("Hiss! Cannot read %q as an Int, nya~", v.Val)
		}
		return Ok(NewInt(n))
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
			return ErrOf("Hiss! Cannot read %q as a Float, nya~", v.Val)
		}
		return Ok(NewFloat(f))
	default:
		return Defect("Hiss! Cannot convert %s to Float, nya~", v.Type())
	}
}

// ParseInt reads text as an integer: Ok(n), or an error that says what was not
// a number. Text is the one thing it takes, since text is what arrives from
// outside the program; handing it anything else is a defect.
func ParseInt(v Value) Value {
	refuseFailure(v)
	s, ok := v.(*String)
	if !ok {
		return Defect("Hiss! Cannot parse %s as an Int, nya~", v.Type())
	}
	return ToInt(s)
}

// ParseFloat reads text as a float: Ok(x), or an error that says what was not
// a number. It takes text and nothing else.
func ParseFloat(v Value) Value {
	refuseFailure(v)
	s, ok := v.(*String)
	if !ok {
		return Defect("Hiss! Cannot parse %s as a Float, nya~", v.Type())
	}
	return ToFloat(s)
}

// Truncate drops the fraction of a float: the integer nearest zero. A float
// with no integer to give (NaN, an infinity, or one that does not fit) is a
// defect.
func Truncate(v Value) Value {
	refuseFailure(v)
	f, ok := v.(*Float)
	if !ok {
		return Defect("Hiss! Cannot truncate %s, only a Float, nya~", v.Type())
	}
	return ToInt(f)
}

// ToString converts a value to a string.
func ToString(v Value) Value {
	// A list made by to_bytes, or read from a Go []byte, is the bytes of some
	// text: string is the inverse of to_bytes. Any other list keeps its
	// display form.
	if l, ok := v.(*List); ok {
		if b, ok := l.asBytes(); ok {
			return NewString(string(b))
		}
	}
	return NewString(v.String())
}

// ToBytes converts a string value to a list of ints (0 to 255).
func ToBytes(v Value) Value {
	refuseFailure(v)
	s, ok := v.(*String)
	if !ok {
		return Defect("Hiss! Cannot convert %s to bytes, nya~", v.Type())
	}
	return NewBytes([]byte(s.Val))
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
		Defect("Hiss! an error was handed to a builtin (it said: %s), nya~", e.Msg())
	}
}
