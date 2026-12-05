package meowrt

// Unbound is what a name holds before the line that binds it has run. Using it
// in any way — printing it, calling it, comparing it, asking its type — is a
// defect that says so: a program that reaches a name before its binding has a
// mistake in the order of its lines, and no value it could carry on with.
//
// A top-level binding is declared above the program so that a function can read
// it, which is what makes it reachable early; the playground interpreter reads
// the same mistake as the same defect.
type Unbound struct {
	message string
}

// NewUnbound is the placeholder for a name whose binding has not run yet.
func NewUnbound(message string) *Unbound { return &Unbound{message: message} }

func (u *Unbound) fail() { Defect("%s", u.message) }

// Type is a defect: nothing about an unbound name can be said.
func (u *Unbound) Type() string { u.fail(); return "" }

// String is a defect: an unbound name cannot be printed.
func (u *Unbound) String() string { u.fail(); return "" }

// IsTruthy is a defect: an unbound name cannot be tested.
func (u *Unbound) IsTruthy() bool { u.fail(); return false }
