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

// AsFurball returns the value as *Furball, along with true, when it is an error
// value.
func AsFurball(v Value) (*Furball, bool) {
	f, ok := v.(*Furball)
	return f, ok
}

// exitWith prints message to stderr, in the program's voice and with the
// position the program was at, and exits with code 1.
func exitWith(message string) {
	fmt.Fprintln(os.Stderr, Say(Located(message)))
	exit(1)
}

// RunMain invokes fn (the generated __meow_main) and surfaces anything that
// ends the program early (a failed assertion, a `?` that met an Err at the top
// level, an internal panic) as a clean stderr message + exit 1, without
// exposing Go's runtime traceback. A broken contract is not a failure of that
// kind: its report is printed and the status is 3 (see Violation).
func RunMain(fn func() Value) {
	defer func() {
		if r := recover(); r != nil {
			if v, ok := r.(*Violation); ok {
				reportAndExit(v)
				return
			}
			if a, ok := r.(AssertionFailure); ok {
				exitWith(a.Message)
				return
			}
			fmt.Fprintln(os.Stderr, SayPanic(Located(fmt.Sprint(r))))
			exit(1)
		}
	}()
	fn()
}
