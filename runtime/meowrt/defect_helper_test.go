package meowrt

import "testing"

// defectAsFurball runs fn and answers with what it gave; a defect it ends in
// is answered as a *Furball with the defect's message, so that a test can ask
// what a misuse said without a recover of its own.
func defectAsFurball(fn func() Value) (result Value) {
	defer func() {
		if r := recover(); r != nil {
			v, ok := AsViolation(r)
			if !ok || v.Kind != KindDefect {
				panic(r)
			}
			result = &Furball{Message: v.Message}
		}
	}()
	return fn()
}

// A contract clause is read as true or false; a failure is neither.
func TestHoldsReadsAClauseAndRefusesAFailure(t *testing.T) {
	if !Holds(NewBool(true)) || Holds(NewBool(false)) {
		t.Error("a plain clause should read as itself")
	}
	if _, ok := defectAsFurball(func() Value { Holds(&Furball{Message: "Hiss! boom, nya~"}); return NewNil() }).(*Furball); !ok {
		t.Error("a failure used as a clause should be a defect")
	}
}
