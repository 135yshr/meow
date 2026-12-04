package meowrt

import "fmt"

// RequiresViolated is the Furball a function answers with when a precondition
// does not hold on entry. expr is the condition as the program wrote it, in
// the one spelling ast.ExprString gives.
func RequiresViolated(fn, expr string) *Furball {
	return &Furball{Message: fmt.Sprintf("Hiss! %s: requires %s was violated, nya~", fn, expr)}
}

// EnsuresViolated is the Furball for a postcondition that does not hold of the
// value the function was about to return.
func EnsuresViolated(fn, expr string, result Value) *Furball {
	return &Furball{Message: fmt.Sprintf("Hiss! %s: ensures %s was violated (result = %s), nya~", fn, expr, result.String())}
}
