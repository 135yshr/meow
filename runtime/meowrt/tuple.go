package meowrt

import "strings"

// Tuple is a tuple value: a fixed number, two or more, of values each of its
// own type, written (a, b). Unit is the tuple of none and is a UnitValue, so a
// Tuple always holds at least two elements. It is immutable, it is compared
// element by element, and it is taken apart by a pattern, never by index.
type Tuple struct {
	// Elems are the elements, in order. Nothing writes to them once the tuple
	// is made.
	Elems []Value
}

// NewTuple makes the tuple of the given elements.
func NewTuple(elems ...Value) *Tuple { return &Tuple{Elems: elems} }

func (t *Tuple) Type() string   { return "Tuple" }
func (t *Tuple) IsTruthy() bool { return true }

// String writes a tuple as a list is written, element by element, in
// parentheses: (1, a). A string is not quoted, as in a list.
func (t *Tuple) String() string {
	parts := make([]string, len(t.Elems))
	for i, v := range t.Elems {
		parts[i] = v.String()
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

func tupleEqual(a, b *Tuple) (bool, *Furball) {
	if len(a.Elems) != len(b.Elems) {
		return false, nil
	}
	for i := range a.Elems {
		r := Equal(a.Elems[i], b.Elems[i])
		if f, ok := r.(*Furball); ok {
			return false, f
		}
		if !r.(*Bool).Val {
			return false, nil
		}
	}
	return true, nil
}

// MatchTuple reports whether v is a tuple of n elements. It is the test a
// tuple pattern such as (a, b) makes before its elements are looked at.
func MatchTuple(v Value, n int) bool {
	t, ok := v.(*Tuple)
	return ok && len(t.Elems) == n
}

// TupleElem returns the i-th element of a tuple MatchTuple has accepted.
func TupleElem(v Value, i int) Value {
	t, ok := v.(*Tuple)
	if !ok || i < 0 || i >= len(t.Elems) {
		return Defect("Hiss! no element %d to match, nya~", i)
	}
	return t.Elems[i]
}

// TupleOf is the value a binding such as `nyan (a, b) = f()` takes apart: v
// itself when it is a tuple of n elements, and a defect when it is not, which
// the checker rules out wherever it knows the type.
func TupleOf(v Value, n int) Value {
	if !MatchTuple(v, n) {
		return Defect("Hiss! cannot take %s apart as a tuple of %d, nya~", v.Type(), n)
	}
	return v
}

// Sift splits a list of Results into the values of its Oks and the errors of
// its Errs, each in the order they came: sift(xs) is (oks, errs). It looks at
// a whole list of results; `?` stops at the first failure and a match on a
// tuple looks at a fixed number of them.
func Sift(lst Value) Value {
	l, fb := requireList("sift", lst)
	if fb != nil {
		return fb
	}
	oks := make([]Value, 0, l.Len())
	errs := make([]Value, 0)
	for _, v := range l.Items {
		k, ok := v.(*Kitty)
		switch {
		case ok && k.Sum == SumResult && k.TypeName == VariantOk && len(k.FieldNames) == 1:
			oks = append(oks, k.Fields[k.FieldNames[0]])
		case ok && k.Sum == SumResult && k.TypeName == VariantErr && len(k.FieldNames) == 1:
			errs = append(errs, k.Fields[k.FieldNames[0]])
		default:
			return Defect("Hiss! %s needs a list of %s (%s or %s), but one element is %s, nya~", Word("sift"),
				Word("Result"), Word("Ok"), Word("Err"), v.Type())
		}
	}
	return NewTuple(NewList(oks...), NewList(errs...))
}
