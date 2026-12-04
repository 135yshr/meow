package meowrt

import (
	"math"
	"testing"
)

func handledFurball(msg string) *Furball { return &Furball{Message: msg, Handled: true} }

func TestHandledFurballIsOrdinaryValue(t *testing.T) {
	e := handledFurball("Hiss! x")
	if s, ok := ToString(e).(*String); !ok || s.Val != "Hiss! x" {
		t.Errorf("ToString = %v", ToString(e))
	}
	if s, ok := Add(NewString("a: "), ToString(e)).(*String); !ok || s.Val != "a: Hiss! x" {
		t.Errorf("Add = %v", Add(NewString("a: "), ToString(e)))
	}
	if n, ok := Len(ToString(e)).(*Int); !ok || n.Val != 7 {
		t.Errorf("Len = %v", Len(ToString(e)))
	}
	if b, ok := Not(e).(*Bool); !ok || !b.Val {
		t.Errorf("Not = %v", Not(e))
	}
	if s, ok := Or(e, NewString("alt")).(*String); !ok || s.Val != "alt" {
		t.Errorf("Or = %v", Or(e, NewString("alt")))
	}
	if b, ok := Equal(e, handledFurball("Hiss! x")).(*Bool); !ok || !b.Val {
		t.Errorf("Equal = %v", Equal(e, handledFurball("Hiss! x")))
	}
	// An unhandled Furball still propagates.
	raw := &Furball{Message: "Hiss! y"}
	if Add(raw, NewInt(1)) != Value(raw) || ToString(raw) != Value(raw) {
		t.Error("unhandled furball must propagate")
	}
}

func TestKittyEqualDifferentTypes(t *testing.T) {
	a := NewKitty("A", []string{"x"}, NewInt(1))
	b := NewKitty("B", []string{"x"}, NewInt(1))
	if _, ok := Equal(a, b).(*Furball); !ok {
		t.Error("different kitties must not compare")
	}
	c1 := NewKitty("T", []string{"value"}, NewInt(1))
	c2 := NewKitty("H", []string{"value"}, NewInt(1))
	if r, ok := Equal(c1, c2).(*Bool); !ok || r.Val {
		t.Error("different collars compare false")
	}
	if _, ok := Equal(c1, a).(*Furball); !ok {
		t.Error("collar vs kitty must not compare")
	}
}

func TestHigherOrderBuiltinsCheckLambdaArity(t *testing.T) {
	two := NewFuncWithArity("lambda", 2, func(args ...Value) Value { return args[1] })
	zero := NewFuncWithArity("lambda", 0, func(args ...Value) Value { return NewInt(1) })
	one := NewFuncWithArity("lambda", 1, func(args ...Value) Value { return args[0] })
	l := NewList(NewInt(1), NewInt(2))
	for name, v := range map[string]Value{
		"lick":  Lick(l, two),
		"picky": Picky(l, zero),
		"curl":  Curl(l, NewInt(0), one),
		"~>":    RecoverWith(&Furball{Message: "Hiss! x"}, two),
	} {
		if _, ok := v.(*Furball); !ok {
			t.Errorf("%s: want Furball, got %v", name, v)
		}
	}
	if _, ok := Lick(l, one).(*List); !ok {
		t.Error("matching arity must still work")
	}
}

func TestToIntRefusesUnrepresentableFloats(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 1e30, -1e30} {
		if _, ok := ToInt(NewFloat(v)).(*Furball); !ok {
			t.Errorf("ToInt(%v) must be a Furball", v)
		}
	}
	if n, ok := ToInt(NewFloat(-3.9)).(*Int); !ok || n.Val != -3 {
		t.Errorf("ToInt(-3.9) = %v", ToInt(NewFloat(-3.9)))
	}
}

func TestRoundNeverYieldsNegativeZero(t *testing.T) {
	if s := Round(NewFloat(-0.4), NewInt(0)).String(); s != "0" {
		t.Errorf("round(-0.4) = %s", s)
	}
}
