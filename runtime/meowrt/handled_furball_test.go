package meowrt

import "testing"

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
