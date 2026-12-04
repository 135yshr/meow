package meowrt

import (
	"fmt"
	"os"
)

// NewFurball constructs a Furball value with the "Hiss! ... nya~" wrapping.
// If the message already starts with "Hiss!", it is left as-is to allow
// nested wrapping without redundancy.
func NewFurball(format string, args ...any) *Furball {
	msg := fmt.Sprintf(format, args...)
	return &Furball{Message: msg}
}

// AsFurball returns the value as *Furball if it is an UNHANDLED Furball,
// along with true. This is the propagation gate: handled Furballs (those
// already surfaced to user code via gag/~>) return false so they don't
// re-propagate. Use rawAsFurball or a direct type assertion to inspect any
// Furball regardless of handled state.
func AsFurball(v Value) (*Furball, bool) {
	f, ok := v.(*Furball)
	if !ok || f.Handled {
		return nil, false
	}
	return f, true
}

// Recover implements `x ~> value` (Whisker: `x catch value`) without
// panic/recover. If left is a Furball it returns fallback exactly as given: a
// function is a value like any other and is never called. Otherwise left is
// returned.
func Recover(left, fallback Value) Value {
	if _, ok := left.(*Furball); ok {
		return fallback
	}
	return left
}

// RecoverWith implements `x ~> err { ... }` (Whisker: `x catch err { ... }`).
// If left is a Furball, handler (a one-parameter Func) is called with it and
// its result is the result. Otherwise left is returned and handler is not run.
func RecoverWith(left, handler Value) Value {
	f, ok := left.(*Furball)
	if !ok {
		return left
	}
	fn, ok := handler.(*Func)
	if !ok {
		return &Furball{Message: fmt.Sprintf("Hiss! ~> expects a handler, got %s, nya~", handler.Type())}
	}
	return callWithArity("~>", fn, f)
}

// ExitOnFurball prints v's message to stderr and exits with code 1 if v is
// a Furball. Used by generated main() to surface unhandled top-level errors,
// replacing the previous panic-based termination.
func ExitOnFurball(v Value) {
	if f, ok := v.(*Furball); ok {
		fmt.Fprintln(os.Stderr, f.said(Located(f.Msg())))
		exit(1)
	}
}

// RunMain invokes fn (the generated __meow_main) and surfaces any failure
// — a returned Furball OR an internal panic from typed As*/hiss paths — as
// a clean stderr message + exit 1, without exposing Go's runtime traceback.
// A broken contract is not a failure of that kind: its report is printed and
// the status is 3 (see Violation).
func RunMain(fn func() Value) {
	defer func() {
		if r := recover(); r != nil {
			if v, ok := r.(*Violation); ok {
				reportAndExit(v)
				return
			}
			if raised, ok := r.(Raised); ok {
				r = Raised{Message: Located(raised.Msg()), Payload: raised.Payload}
			} else {
				r = Located(fmt.Sprint(r))
			}
			fmt.Fprintln(os.Stderr, SayPanic(r))
			exit(1)
		}
	}()
	ExitOnFurball(fn())
}
