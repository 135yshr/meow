package meowrt

import "testing"

func TestVariantStringsReadAsWritten(t *testing.T) {
	tests := []struct {
		v    Value
		want string
	}{
		{NewVariant(SumOption, VariantNone, nil), "None"},
		{NewVariant(SumOption, VariantSome, []string{"value"}, NewInt(3)), "Some(3)"},
		{NewVariant("Shape", "Rect", []string{"w", "h"}, NewInt(2), NewInt(5)), "Rect(2, 5)"},
	}
	for _, tt := range tests {
		if got := tt.v.String(); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}

func TestVariantArityIsChecked(t *testing.T) {
	if _, ok := defectAsFurball(func() Value { return NewVariant(SumOption, VariantSome, []string{"value"}) }).(*Furball); !ok {
		t.Error("a variant built with too few arguments should be a defect")
	}
}

func TestVariantsOfOneSumCompare(t *testing.T) {
	some1 := NewVariant(SumOption, VariantSome, []string{"value"}, NewInt(1))
	none := NewVariant(SumOption, VariantNone, nil)
	if !Equal(some1, NewVariant(SumOption, VariantSome, []string{"value"}, NewInt(1))).IsTruthy() {
		t.Error("Some(1) should equal Some(1)")
	}
	if r := Equal(some1, none); r.IsTruthy() {
		t.Errorf("Some(1) should not equal None, got %v", r)
	} else if _, failed := r.(*Furball); failed {
		t.Errorf("two variants of one sum are comparable, got %v", r)
	}
	// A one-field variant whose field is called value is not a collar, so two
	// of different sums are not comparable either.
	ok := NewVariant(SumResult, VariantOk, []string{"value"}, NewInt(1))
	if _, failed := defectAsFurball(func() Value { return Equal(some1, ok) }).(*Furball); !failed {
		t.Error("Some(1) and Ok(1) belong to different sums and are not comparable")
	}
	red := NewVariant("Color", "Red", nil)
	if _, failed := defectAsFurball(func() Value { return Equal(none, red) }).(*Furball); !failed {
		t.Error("variants of different sums are not comparable")
	}
}

func TestMatchConstructor(t *testing.T) {
	v := NewVariant("Shape", "Rect", []string{"w", "h"}, NewInt(2), NewInt(5))
	if !MatchConstructor(v, "Rect", 2) {
		t.Error("Rect(2, 5) should match Rect with two fields")
	}
	if MatchConstructor(v, "Circle", 1) || MatchConstructor(NewInt(1), "Rect", 2) {
		t.Error("only a Rect matches Rect")
	}
	if got := ConstructorField(v, 1); !Equal(got, NewInt(5)).IsTruthy() {
		t.Errorf("field 1 of Rect(2, 5) is 5, got %v", got)
	}
	if _, failed := defectAsFurball(func() Value { return ConstructorField(v, 2) }).(*Furball); !failed {
		t.Error("a field past the last one is a Furball")
	}
}

func TestMethodGroomedOntoASumReachesEachVariant(t *testing.T) {
	defer ClearMethods()
	RegisterMethod(SumOption, "tag", func(args ...Value) Value { return NewString(args[0].(*Kitty).TypeName) })
	none := NewVariant(SumOption, VariantNone, nil)
	if !HasMethod(none.(*Kitty), "tag") {
		t.Fatal("None should have the method groomed onto Option")
	}
	if got := DispatchMethod(none, "tag"); got.String() != "__None" {
		t.Errorf("got %v", got)
	}
}
