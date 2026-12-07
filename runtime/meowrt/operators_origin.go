package meowrt

import "reflect"

// A number read out of a Go named type keeps the type through the operators
// (#324). time.second * 90 is a time.Duration, as it is in Go, and so a method
// of the type can still be called on it. Meow has no untyped constants, so a
// plain number takes the place one has in Go: it adopts the type of the other
// operand.
//
// The operators below call carry on what they computed. Both operands of a
// type, or only one of them, give the result that type; two different types
// give a plain value. The checker refuses that program when it can see the
// types, so reaching it means it could not, and the arithmetic itself does not
// stop.

// goNamed is the Go type a value was read out of, when that type is a named
// number or text, and nil for anything else: a plain value, a pointer, a type
// with a name of Go's own.
func goNamed(v Value) reflect.Type {
	o, ok := v.(Origin)
	if !ok || o.Origin() == nil {
		return nil
	}
	t := reflect.TypeOf(o.Origin())
	if t.PkgPath() == "" {
		return nil
	}
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.String:
		return t
	}
	return nil
}

// carry gives result the Go type of the operands a and b, when they have one.
// The result is a number or text the operators computed from them. A value that
// does not fit the type is a defect, as a result that does not fit an int is.
func carry(result, a, b Value) Value {
	ta, tb := goNamed(a), goNamed(b)
	t := ta
	switch {
	case ta != nil && tb != nil:
		if ta != tb {
			return result
		}
	case tb != nil:
		t = tb
	case ta == nil:
		return result
	}
	return withType(result, t)
}

// withType is v read out of a Go value of type t, which is the type's own
// value when the number fits it.
func withType(v Value, t reflect.Type) Value {
	out := reflect.New(t).Elem()
	switch n := v.(type) {
	case *Int:
		switch t.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if out.OverflowInt(n.Val) {
				return doesNotFit(n.Val, t)
			}
			out.SetInt(n.Val)
		case reflect.Uint8, reflect.Uint16, reflect.Uint32:
			if n.Val < 0 || out.OverflowUint(uint64(n.Val)) {
				return doesNotFit(n.Val, t)
			}
			out.SetUint(uint64(n.Val))
		default:
			return v
		}
		n.from = out.Interface()
	case *UInt:
		switch t.Kind() {
		case reflect.Uint, reflect.Uint64, reflect.Uintptr:
			out.SetUint(n.Val)
		default:
			return v
		}
		n.from = out.Interface()
	case *Float:
		switch t.Kind() {
		case reflect.Float32, reflect.Float64:
			if out.OverflowFloat(n.Val) {
				return doesNotFit(n.Val, t)
			}
			out.SetFloat(n.Val)
		default:
			return v
		}
		n.from = out.Interface()
	case *String:
		if t.Kind() != reflect.String {
			return v
		}
		out.SetString(n.Val)
		n.from = out.Interface()
	}
	return v
}

func doesNotFit(n any, t reflect.Type) Value {
	return Defect("Hiss! %v does not fit in a %s, nya~", n, t)
}
