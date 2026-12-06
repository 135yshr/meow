package meowrt

import (
	"reflect"
	"testing"
)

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
	if _, ok := defectAsFurball(func() Value { Holds(&Furball{Message: "Hiss! boom, nya~"}); return NewUnit() }).(*Furball); !ok {
		t.Error("a failure used as a clause should be a defect")
	}
}

// A Go function that calls back into the program may run an assertion that
// fails or a scram; neither is a failure of the Go function.
func TestCallAndRecoverLetsTheProgramsOwnEndingsThrough(t *testing.T) {
	for name, r := range map[string]any{
		"assertion": AssertionFailure{Message: "Hiss! no, nya~"},
		"scram":     ScramSignal{Code: 2},
	} {
		func() {
			defer func() {
				if got := recover(); got != r {
					t.Errorf("%s: recovered %v, want it passed on", name, got)
				}
			}()
			callAndRecover("f", reflect.ValueOf(func() { panic(r) }), nil, nil)
			t.Errorf("%s: swallowed", name)
		}()
	}
}
