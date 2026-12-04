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
//
// An unhandled Furball among them is passed on rather than swallowed, as Nya
// does, so a seed whose argument failed says so.
func Seed(args ...Value) Value {
	for _, a := range args {
		if f, ok := a.(*Furball); ok && !f.Handled {
			return f
		}
	}
	return NewNil()
}

// Nya prints a value (the Meow print function). If any argument is an
// unhandled Furball, Nya returns it without printing so the error
// propagates instead of being stringified and silently swallowed.
func Nya(args ...Value) Value {
	for _, a := range args {
		if f, ok := a.(*Furball); ok && !f.Handled {
			return f
		}
	}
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
			if v.Payload != nil {
				return &Furball{Message: v.Message, Raised: true, Payload: v.Payload}
			}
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
// it returns a partially applied function. Errors propagate as Furball.
func Call(fn Value, args ...Value) Value {
	if f, ok := fn.(*Furball); ok {
		return f
	}
	for _, a := range args {
		if f, ok := a.(*Furball); ok {
			return f
		}
	}
	f, ok := fn.(*Func)
	if !ok {
		return &Furball{Message: fmt.Sprintf("Hiss! %s is not callable, nya~", fn.Type())}
	}
	if f.Arity > 0 {
		if len(args) < f.Arity {
			return PartialApply(f, args...)
		}
		if len(args) > f.Arity {
			return &Furball{Message: fmt.Sprintf("Hiss! %s expects %d arguments but got %d, nya~", f.Name, f.Arity, len(args))}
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
	if f, ok := AsFurball(v); ok {
		return f
	}
	switch v := v.(type) {
	case *String:
		return NewInt(int64(len(v.Val)))
	case *List:
		return NewInt(int64(v.Len()))
	case *Map:
		return NewInt(int64(len(v.Items)))
	default:
		return &Furball{Message: fmt.Sprintf("Hiss! Cannot get length of %s, nya~", v.Type())}
	}
}

// ToInt converts a value to an integer.
func ToInt(v Value) Value {
	if f, ok := AsFurball(v); ok {
		return f
	}
	switch v := v.(type) {
	case *Int:
		return v
	case *Sized, *Byte:
		return ConvertInt(v)
	case *Float:
		// Converting NaN, an infinity or an out-of-range float to int64 is
		// implementation-defined in Go; refuse instead of returning garbage.
		if math.IsNaN(v.Val) || math.IsInf(v.Val, 0) || v.Val >= 9223372036854775808.0 || v.Val < -9223372036854775808.0 {
			return &Furball{Message: fmt.Sprintf("Hiss! Cannot convert %s to Int, nya~", v.String())}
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
		return &Furball{Message: fmt.Sprintf("Hiss! Cannot convert %s to Int, nya~", v.Type())}
	}
}

// ToFloat converts a value to a float.
func ToFloat(v Value) Value {
	if f, ok := AsFurball(v); ok {
		return f
	}
	switch v := v.(type) {
	case *Float:
		return v
	case *Sized, *Byte:
		return ConvertFloat(v)
	case *Int:
		return NewFloat(float64(v.Val))
	case *String:
		f, err := strconv.ParseFloat(strings.TrimSpace(v.Val), 64)
		if err != nil {
			return &Furball{Message: fmt.Sprintf("Hiss! Cannot read %q as a Float, nya~", v.Val)}
		}
		return NewFloat(f)
	default:
		return &Furball{Message: fmt.Sprintf("Hiss! Cannot convert %s to Float, nya~", v.Type())}
	}
}

// ToString converts a value to a string.
func ToString(v Value) Value {
	if f, ok := AsFurball(v); ok {
		return f
	}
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
	if f, ok := AsFurball(v); ok {
		return f
	}
	s, ok := v.(*String)
	if !ok {
		return &Furball{Message: fmt.Sprintf("Hiss! Cannot convert %s to bytes, nya~", v.Type())}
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
	if f, ok := AsFurball(v); ok {
		return f
	}
	s, ok := v.(*String)
	if !ok {
		return &Furball{Message: fmt.Sprintf("Hiss! Cannot convert %s to runes, nya~", v.Type())}
	}
	runes := []rune(s.Val)
	elems := make([]Value, len(runes))
	for i, r := range runes {
		elems[i] = NewString(string(r))
	}
	return NewList(elems...)
}

// Gag calls fn (a zero-argument Func) and returns its result.
// Errors are converted into a Handled Furball — handled marks the value as
// already surfaced, so generated code's automatic short-circuit does not
// re-propagate it. This lets user code branch on `is_furball(result)`.
//
// Two error sources are unified: untyped runtime helpers return raw Furball
// values (which Gag re-flags as handled), and typed function bodies may
// panic internally — a deferred recover catches those and wraps them.
func Gag(fn Value) (result Value) {
	if f, ok := fn.(*Furball); ok {
		return markHandled(f)
	}
	f, ok := fn.(*Func)
	if !ok {
		return &Furball{Message: fmt.Sprintf("Hiss! %s expects a function, got %s, nya~", Word("gag"), fn.Type()), Handled: true}
	}
	defer func() {
		if r := recover(); r != nil {
			// A program asking to end is not a failure to be caught. Letting
			// this past keeps the playground in step with a compiled program,
			// where gag cannot catch os.Exit either.
			if sig, ok := r.(ScramSignal); ok {
				panic(sig)
			}
			// A broken contract is a defect, not an error: nothing here
			// catches it.
			if v, ok := r.(*Violation); ok {
				panic(v)
			}
			raised, isRaised := r.(Raised)
			if isRaised {
				result = &Furball{Message: raised.Message, Handled: true, Raised: true, Payload: raised.Payload}
			} else {
				result = &Furball{Message: fmt.Sprintf("%v", r), Handled: true}
			}
		}
		if fb, ok := result.(*Furball); ok {
			result = markHandled(fb)
		}
	}()
	return f.Call()
}

// Propagate returns v, raising it instead if it is a Furball.
//
// It is what a call written as a statement inside a fully typed function goes
// through. Such a function returns a native Go type and cannot pass a Furball
// on, and a statement's value is discarded — so without this a failing call
// would leave no trace at all and the function would report success. Raising it
// is the same bridge hiss uses there: gag's deferred recover turns it back into
// a Furball at the boundary.
func Propagate(v Value) Value {
	if f, ok := v.(*Furball); ok && !f.Handled {
		if f.Raised {
			panic(f.AsRaised())
		}
		panic(f.Message)
	}
	return v
}

// Reraise returns v, as an error that fails again if it is an error value.
//
// A function that declares it may fail (`int | error`, or `error`) fails with
// an error it returns, as a Go function does: an error got from a handler or
// from try is a value to the code that holds it, and returning it is what
// makes it a failure again. Any other value is returned as it is.
func Reraise(v Value) Value {
	if f, ok := v.(*Furball); ok && f.Handled {
		return &Furball{Message: f.Message, Raised: f.Raised, Payload: f.Payload}
	}
	return v
}

// markHandled returns a new Furball with the same message marked as handled,
// preserving the original for any code path that still references it.
func markHandled(f *Furball) *Furball {
	if f.Handled {
		return f
	}
	return &Furball{Message: f.Message, Handled: true, Raised: f.Raised, Payload: f.Payload}
}

// GagOr calls fn (a zero-argument Func) and returns its result.
// If the result is a Furball, the fallback is returned as it is, even when it
// is a Func: it is a default value, never a handler.
func GagOr(fn, fallback Value) Value {
	return Recover(Gag(fn), fallback)
}

// GagWith calls fn (a zero-argument Func) and returns its result. If the
// result is a Furball, handler (a one-parameter Func) is called with it and
// its result is returned instead.
func GagWith(fn, handler Value) Value {
	return RecoverWith(Gag(fn), handler)
}

// IsFurball returns NewBool(true) if v is a Furball, NewBool(false) otherwise.
// Note: this intentionally does NOT propagate the Furball — it is the only
// builtin that can inspect a Furball without being short-circuited.
func IsFurball(v Value) Value {
	_, ok := v.(*Furball)
	return NewBool(ok)
}
