package meowrt

import (
	"fmt"
	"strconv"
	"strings"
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

// MatchValue reports whether v is equal to the literal a pattern names. A
// literal of another kind than v — a number against a constructor, say — is
// not an error here as it is for ==: the arm simply does not match, and
// matching goes on to the next one.
func MatchValue(v, pattern Value) bool {
	switch a := v.(type) {
	case *List:
		b, ok := pattern.(*List)
		if !ok || len(a.Items) != len(b.Items) {
			return false
		}
		for i := range a.Items {
			if !MatchValue(a.Items[i], b.Items[i]) {
				return false
			}
		}
		return true
	case *Tuple:
		b, ok := pattern.(*Tuple)
		if !ok || len(a.Elems) != len(b.Elems) {
			return false
		}
		for i := range a.Elems {
			if !MatchValue(a.Elems[i], b.Elems[i]) {
				return false
			}
		}
		return true
	case *Kitty:
		b, ok := pattern.(*Kitty)
		if !ok || a.TypeName != b.TypeName || len(a.FieldNames) != len(b.FieldNames) {
			return false
		}
		for _, name := range a.FieldNames {
			if !MatchValue(a.Fields[name], b.Fields[name]) {
				return false
			}
		}
		return true
	}
	if _, ok := v.(*UnitValue); !ok && fmt.Sprintf("%T", v) != fmt.Sprintf("%T", pattern) {
		return false
	}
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

// structuredMessage is the message of an error that carries v.
func structuredMessage(v Value) string {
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
