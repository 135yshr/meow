package meowrt

import (
	"strconv"
	"strings"
	"sync/atomic"
)

// MatchRange checks if a value is within an integer range [low, high].
func MatchRange(v Value, low, high int64) bool {
	switch v := v.(type) {
	case *Int:
		return v.Val >= low && v.Val <= high
	case *Float:
		return v.Val >= float64(low) && v.Val <= float64(high)
	default:
		return false
	}
}

// MatchValue checks if two values are equal.
//
// An error that carries a value is compared by that value, so a variant with no
// fields (Empty) written as a pattern matches fail(Empty).
func MatchValue(v, pattern Value) bool {
	if f, ok := v.(*Furball); ok {
		if f.Payload == nil {
			// An error that is only a message is equal to another error with
			// that message, and to nothing else.
			g, isErr := pattern.(*Furball)
			return isErr && f.Msg() == g.Msg()
		}
		v = f.Payload
	}
	return Equal(v, pattern).IsTruthy()
}

// MatchConstructor reports whether v was built by the named constructor with
// the given number of fields — a variant, a kitty or a collar. It is the test a
// constructor pattern such as Some(x) makes before its fields are looked at.
//
// An error that carries a value (fail(BadDigit("x"))) is matched by that value;
// an error with only a message, and so any error the runtime raises, matches no
// constructor.
func MatchConstructor(v Value, name string, arity int) bool {
	k, ok := constructed(v).(*Kitty)
	return ok && k.TypeName == name && len(k.FieldNames) == arity
}

// MatchOk is the test of Ok(x) over a `T | error`: the value is not a failure,
// and is x itself.
func MatchOk(v Value) bool {
	_, failed := v.(*Furball)
	return !failed
}

// MatchErr is the test of Err(e) over a `T | error`: the value is a failure,
// and is e itself.
func MatchErr(v Value) bool {
	_, failed := v.(*Furball)
	return failed
}

// ConstructorField returns the i-th field of a value MatchConstructor has
// accepted, in declaration order.
func ConstructorField(v Value, i int) Value {
	k, ok := constructed(v).(*Kitty)
	if !ok || i < 0 || i >= len(k.FieldNames) {
		return Defect("Hiss! no field %d to match, nya~", i)
	}
	return k.Fields[k.FieldNames[i]]
}

// constructed is the value a constructor pattern looks at: v itself, or the
// value an error carries when v is an error.
func constructed(v Value) Value {
	if f, ok := v.(*Furball); ok {
		return f.Payload
	}
	return v
}

// payloadFormats counts the payloads structuredMessage has written out, for a
// test to see that a caught error never has its value formatted.
var payloadFormats atomic.Int64

// formatting is how many structuredMessage calls are running at once. The
// program's own mew() runs inside one, and may fail with an error that is shown
// by that same mew(): without a bound that ends in Go's stack overflow, which
// nothing can report.
var formatting atomic.Int64

const maxFormatting = 64

// structuredMessage is the message of an error that carries v.
func structuredMessage(v Value) string {
	payloadFormats.Add(1)
	if formatting.Add(1) > maxFormatting {
		formatting.Add(-1)
		Defect("Hiss! an error's own mew() keeps raising errors shown by itself, nya~")
	}
	defer formatting.Add(-1)
	// A type that says how its values read as an error (mew() in meow,
	// message() in whisker) is shown by what that says, as an error whose text
	// the type chose; any other is shown as it is written.
	if k, ok := v.(*Kitty); ok {
		method := Word("mew")
		if HasMethod(k, method) {
			if s, ok := DispatchMethod(k, method).(*String); ok {
				return "Hiss! " + s.Val
			}
		}
	}
	return "Hiss! " + showValue(v)
}

// showValue is v as it is written in a program: a string in quotes, a variant
// or struct with its fields shown the same way. It is how a structured error
// reads when it is printed.
func showValue(v Value) string {
	switch v := v.(type) {
	case *String:
		return strconv.Quote(v.Val)
	case *Kitty:
		if v.isCollar() {
			return v.TypeName + "(" + showValue(v.Fields["value"]) + ")"
		}
		parts := make([]string, len(v.FieldNames))
		for i, name := range v.FieldNames {
			if v.Sum != "" {
				parts[i] = showValue(v.Fields[name])
			} else {
				parts[i] = name + ": " + showValue(v.Fields[name])
			}
		}
		if v.Sum != "" {
			if len(parts) == 0 {
				return v.TypeName
			}
			return v.TypeName + "(" + strings.Join(parts, ", ") + ")"
		}
		return v.TypeName + "{" + strings.Join(parts, ", ") + "}"
	}
	return v.String()
}

// NoArm is what a peek does when no arm matched. The checker makes every peek
// cover what it can be given, so this is reached only when a value is not of
// the type the program said it was; it is a defect, as that is.
func NoArm() Value {
	return Defect("Hiss! no arm of the %s matched, nya~", Word("peek"))
}
