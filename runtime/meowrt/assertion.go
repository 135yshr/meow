package meowrt

// AssertionFailure is what a failed assertion (judge, expect, refuse, betray)
// ends the running test or program with. An assertion is a check the program
// makes on itself, not an error it can pass on or catch: it fails the test it
// is in, or ends a program that is not under test with status 1. It travels as
// a panic, for the same reason a broken contract does.
type AssertionFailure struct {
	Message string
}

func (a AssertionFailure) Error() string { return a.Message }

// AssertionFailed panics with the failure of an assertion.
func AssertionFailed(msg string) Value {
	panic(AssertionFailure{Message: msg})
}
