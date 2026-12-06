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
func MatchValue(v, pattern Value) bool {
	return Equal(v, pattern).IsTruthy()
}

// MatchConstructor reports whether v was built by the named constructor with
// the given number of fields — a variant, a kitty or a collar. It is the test a
// constructor pattern such as Some(x) makes before its fields are looked at.
func MatchConstructor(v Value, name string, arity int) bool {
	k, ok := v.(*Kitty)
	return ok && k.TypeName == name && len(k.FieldNames) == arity
}

// ConstructorField returns the i-th field of a value MatchConstructor has
// accepted, in declaration order.
func ConstructorField(v Value, i int) Value {
	k, ok := v.(*Kitty)
	if !ok || i < 0 || i >= len(k.FieldNames) {
		return Defect("Hiss! no field %d to match, nya~", i)
	}
	return k.Fields[k.FieldNames[i]]
}

// MatchList reports whether v is a list of n elements, or of at least n when
// rest is set. It is the test a list pattern such as [a, b] or [a, ..rest]
// makes before its elements are looked at.
func MatchList(v Value, n int, rest bool) bool {
	l, ok := v.(*List)
	if !ok {
		return false
	}
	return len(l.Items) == n || (rest && len(l.Items) > n)
}

// ListElem returns the i-th element of a list MatchList has accepted.
func ListElem(v Value, i int) Value {
	l, ok := v.(*List)
	if !ok || i < 0 || i >= len(l.Items) {
		return Defect("Hiss! no element %d to match, nya~", i)
	}
	return l.Items[i]
}

// ListRest returns the elements of a list MatchList has accepted from the n-th
// on, as a list. It shares the backing array of the list, so it costs the same
// however long the list is. Its capacity ends where its length does, so
// nothing appended to it can write into the list it was taken from.
func ListRest(v Value, n int) Value {
	l, ok := v.(*List)
	if !ok || n < 0 || n > len(l.Items) {
		return Defect("Hiss! no rest from element %d to match, nya~", n)
	}
	return &List{Items: l.Items[n:len(l.Items):len(l.Items)]}
}

// formatting is how many structuredMessage calls are running at once. The
// program's own mew() runs inside one, and may fail with an error that is shown
// by that same mew(): without a bound that ends in Go's stack overflow, which
// nothing can report.
var formatting atomic.Int64

const maxFormatting = 64

// structuredMessage is the message of an error that carries v.
func structuredMessage(v Value) string {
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
	case *Tuple:
		parts := make([]string, len(v.Elems))
		for i, e := range v.Elems {
			parts[i] = showValue(e)
		}
		return "(" + strings.Join(parts, ", ") + ")"
	case *Kitty:
		if v.isCollar() {
			return displayName(v.TypeName) + "(" + showValue(v.Fields["value"]) + ")"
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
				return displayName(v.TypeName)
			}
			return displayName(v.TypeName) + "(" + strings.Join(parts, ", ") + ")"
		}
		return displayName(v.TypeName) + "{" + strings.Join(parts, ", ") + "}"
	}
	return v.String()
}

// NoArm is what a peek does when no arm matched. The checker makes every peek
// cover what it can be given, so this is reached only when a value is not of
// the type the program said it was; it is a defect, as that is.
func NoArm() Value {
	return Defect("Hiss! no arm of the %s matched, nya~", Word("peek"))
}
