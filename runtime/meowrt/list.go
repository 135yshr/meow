package meowrt

import (
	"iter"
)

// Iter returns an iterator over the list items.
func (l *List) Iter() iter.Seq[Value] {
	return func(yield func(Value) bool) {
		for _, item := range l.Items {
			if !yield(item) {
				return
			}
		}
	}
}

// requireList returns the value as *List, or a defect if it's not a list. A
// failure is not a list: it has to be handled before it is used as one.
func requireList(name string, v Value) (*List, *Furball) {
	l, ok := v.(*List)
	if !ok {
		return nil, defectF("Hiss! %s requires a List, got %s, nya~", Word(name), v.Type())
	}
	return l, nil
}

// requireFunc returns the value as *Func, or a Furball if it's not callable.
func requireFunc(name string, v Value) (*Func, *Furball) {
	fn, ok := v.(*Func)
	if !ok {
		return nil, defectF("Hiss! %s requires a Func, got %s, nya~", Word(name), v.Type())
	}
	return fn, nil
}

// Lick maps a function over a list (like map).
func Lick(lst, fn Value) Value {
	l, fb := requireList("lick", lst)
	if fb != nil {
		return fb
	}
	f, fb := requireFunc("lick", fn)
	if fb != nil {
		return fb
	}
	result := make([]Value, 0, l.Len())
	for v := range l.Iter() {
		// A failure the function answers with is an element like any other:
		// each is a result of its own, to be handled where it is used.
		result = append(result, callWithArity("lick", f, v))
	}
	return NewList(result...)
}

// Picky filters a list (like filter).
func Picky(lst, fn Value) Value {
	l, fb := requireList("picky", lst)
	if fb != nil {
		return fb
	}
	f, fb := requireFunc("picky", fn)
	if fb != nil {
		return fb
	}
	result := make([]Value, 0)
	for v := range l.Iter() {
		r := callWithArity("picky", f, v)
		if rf, ok := r.(*Furball); ok {
			return Defect("Hiss! %s needs the function to answer true or false, but it failed with: %s", Word("picky"), rf.Msg())
		}
		if r.IsTruthy() {
			result = append(result, v)
		}
	}
	return NewList(result...)
}

// Curl reduces a list (like fold/reduce).
func Curl(lst, init, fn Value) Value {
	l, fb := requireList("curl", lst)
	if fb != nil {
		return fb
	}
	f, fb := requireFunc("curl", fn)
	if fb != nil {
		return fb
	}
	acc := init
	for v := range l.Iter() {
		acc = callWithArity("curl", f, acc, v)
	}
	return acc
}

// Append appends a value to a list, returning a new list.
func Append(lst, v Value) Value {
	l, fb := requireList("append", lst)
	if fb != nil {
		return fb
	}
	items := make([]Value, len(l.Items)+1)
	copy(items, l.Items)
	items[len(l.Items)] = v
	return NewList(items...)
}

// Head returns the first element of a list.
func Head(lst Value) Value {
	l, fb := requireList("head", lst)
	if fb != nil {
		return fb
	}
	if l.Len() == 0 {
		return NewNil()
	}
	return l.Items[0]
}

// Tail returns all elements except the first.
func Tail(lst Value) Value {
	l, fb := requireList("tail", lst)
	if fb != nil {
		return fb
	}
	if l.Len() <= 1 {
		return NewList()
	}
	return NewList(l.Items[1:]...)
}

// callWithArity calls f from a higher-order builtin. A function whose arity is
// known must take exactly as many arguments as the builtin supplies: a lambda
// reads its parameters straight out of the argument slice, so a mismatch would
// otherwise surface as a Go runtime panic or be silently ignored.
func callWithArity(what string, f *Func, args ...Value) Value {
	if f.Arity >= 0 && f.Arity != len(args) {
		return Defect("Hiss! %s expects a function taking %d %s, but this one takes %d, nya~",
			Word(what), len(args), plural(len(args), "argument"), f.Arity)
	}
	return f.Call(args...)
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}
