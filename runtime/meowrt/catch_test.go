package meowrt

import "testing"

// A default value is the result as it stands, even a function (#238).
func TestRecoverReturnsAFunctionWithoutCallingIt(t *testing.T) {
	called := false
	fn := NewFunc("default_fn", func(args ...Value) Value {
		called = true
		return NewInt(1)
	})
	got := Recover(&Furball{Message: "Hiss! x"}, fn)
	if got != Value(fn) {
		t.Errorf("got %v, want the function itself", got)
	}
	if called {
		t.Error("the default function was called")
	}
	if v := Recover(NewInt(5), NewInt(0)); v.String() != "5" {
		t.Errorf("a success is kept, got %v", v)
	}
}

func TestRecoverWithRunsTheHandlerOnlyOnFailure(t *testing.T) {
	ran := 0
	handler := NewFuncWithArity("handler", 1, func(args ...Value) Value {
		ran++
		if _, ok := args[0].(*Furball); !ok {
			t.Errorf("handler got %T, want the error", args[0])
		}
		return NewInt(42)
	})
	if v := RecoverWith(&Furball{Message: "Hiss! x"}, handler); v.String() != "42" || ran != 1 {
		t.Errorf("failure: got %v after %d runs", v, ran)
	}
	if v := RecoverWith(NewInt(7), handler); v.String() != "7" || ran != 1 {
		t.Errorf("success: got %v after %d runs", v, ran)
	}
}

func TestGagWithCatchesAPanicAndHandsItToTheHandler(t *testing.T) {
	thunk := NewFunc("~>", func(args ...Value) Value { panic("boom") })
	handler := NewFuncWithArity("handler", 1, func(args ...Value) Value { return NewString("caught") })
	if v := GagWith(thunk, handler); v.String() != "caught" {
		t.Errorf("got %v", v)
	}
}
