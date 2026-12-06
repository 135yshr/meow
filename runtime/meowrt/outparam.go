package meowrt

import "reflect"

// outParam is what `_` stands for in a call to Go: the place where the Go
// function writes its result.
//
// The program has nothing to put there. The bridge makes the target from the
// type of the parameter it lands on, hands the function a pointer to it, and
// gives back what the function wrote.
type outParam struct{}

// Out is the argument written `_` in a call to a Go function or a member of a
// Go value.
func Out() Value { return outParam{} }

func (outParam) Type() string   { return "OutParam" }
func (outParam) String() string { return "_" }
func (outParam) IsTruthy() bool { return false }

// isOut reports whether an argument is the one written `_`.
func isOut(v Value) bool {
	_, ok := v.(outParam)
	return ok
}

// hasOut reports whether any argument is written `_`.
func hasOut(args []Value) bool {
	for _, a := range args {
		if isOut(a) {
			return true
		}
	}
	return false
}

// outTarget makes what a call writes into, for a parameter of type t, and the
// argument that goes to the function. It is a pointer already when the
// parameter is one; an `any` is given a pointer to an `any`, which is what
// json.Unmarshal and the decoders like it want.
//
// The target is read back with its pointer taken off, so what comes back is the
// value that was written and not the way to it.
func outTarget(t reflect.Type) (arg, target reflect.Value, ok bool) {
	switch {
	case t.Kind() == reflect.Pointer:
		p := reflect.New(t.Elem())
		return p, p.Elem(), true
	case t.Kind() == reflect.Interface && t.NumMethod() == 0:
		p := reflect.New(t)
		return p, p.Elem(), true
	}
	return reflect.Value{}, reflect.Value{}, false
}

// withOuts is what a call answers once the targets it was given have been
// written: the out-values, in the order the `_`s were written, ahead of the
// function's own results. One value is itself, and more than one are a tuple.
// A trailing error is the failure rather than a value, so a call that can fail
// answers a Result of the same.
func withOuts(what string, t reflect.Type, out, targets []reflect.Value) Value {
	own := out
	if returnsError(t) {
		last := out[len(out)-1]
		if !isNothing(last) {
			return ErrOf("%s", last.Interface().(error).Error())
		}
		own = out[:len(out)-1]
	}
	items := make([]Value, 0, len(targets)+len(own))
	for _, tg := range targets {
		items = append(items, fromGo(tg))
	}
	for _, o := range own {
		items = append(items, fromGo(o))
	}
	var v Value
	if len(items) == 1 {
		v = items[0]
	} else {
		v = NewTuple(items...)
	}
	if returnsError(t) {
		return Ok(v)
	}
	return v
}
