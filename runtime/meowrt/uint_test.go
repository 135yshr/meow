package meowrt

import (
	"math"
	"testing"
)

func TestUIntValue(t *testing.T) {
	v := NewUInt(math.MaxUint64)
	if v.Type() != "UInt" || v.String() != "18446744073709551615" {
		t.Errorf("type %q, string %q", v.Type(), v.String())
	}
	if NewUInt(0).IsTruthy() || !NewUInt(1).IsTruthy() {
		t.Error("truthiness follows Int: zero is false")
	}
}

func TestCheckedUIntArithmetic(t *testing.T) {
	if AddUInt(2, 3) != 5 || SubUInt(5, 3) != 2 || MulUInt(4, 5) != 20 || DivUInt(7, 2) != 3 || ModUInt(7, 2) != 1 {
		t.Error("plain arithmetic")
	}
	if AddUInt(math.MaxUint64-1, 1) != math.MaxUint64 || MulUInt(math.MaxUint64, 1) != math.MaxUint64 || MulUInt(0, math.MaxUint64) != 0 {
		t.Error("arithmetic up to the largest value")
	}
	expectDefect(t, "Integer overflow: 18446744073709551615 + 1 does not fit in a uint", func() Value { return NewUInt(AddUInt(math.MaxUint64, 1)) })
	expectDefect(t, "Integer overflow: 0 - 1 does not fit in a uint", func() Value { return NewUInt(SubUInt(0, 1)) })
	expectDefect(t, "Integer overflow: 4294967296 * 4294967296 does not fit in a uint", func() Value { return NewUInt(MulUInt(1<<32, 1<<32)) })
	expectDefect(t, "Division by zero", func() Value { return NewUInt(DivUInt(1, 0)) })
	expectDefect(t, "Division by zero", func() Value { return NewUInt(ModUInt(1, 0)) })
}

func TestBoxedUIntOperators(t *testing.T) {
	u := func(x uint64) Value { return NewUInt(x) }
	if Add(u(1), u(2)).(*UInt).Val != 3 || Sub(u(5), u(2)).(*UInt).Val != 3 ||
		Mul(u(3), u(4)).(*UInt).Val != 12 || Div(u(9), u(2)).(*UInt).Val != 4 || Mod(u(9), u(2)).(*UInt).Val != 1 {
		t.Error("boxed arithmetic")
	}
	if !Equal(u(1), u(1)).(*Bool).Val || !LessThan(u(1), u(2)).(*Bool).Val || !GreaterThan(u(math.MaxUint64), u(1)).(*Bool).Val ||
		!LessEqual(u(1), u(1)).(*Bool).Val || !GreaterEqual(u(2), u(1)).(*Bool).Val {
		t.Error("boxed comparison, above the largest int included")
	}
	expectDefect(t, "Integer overflow", func() Value { return Sub(u(0), u(1)) })
	expectDefect(t, "Cannot add UInt and Int", func() Value { return Add(u(1), NewInt(1)) })
	expectDefect(t, "Cannot add Int and UInt", func() Value { return Add(NewInt(1), u(1)) })
	expectDefect(t, "Cannot modulo UInt and Int", func() Value { return Mod(u(1), NewInt(1)) })
	expectDefect(t, "Cannot compare UInt and Int", func() Value { return Equal(u(1), NewInt(1)) })
	expectDefect(t, "Cannot negate UInt", func() Value { return Negate(u(1)) })
}

func TestUIntConversions(t *testing.T) {
	if o := ToUInt(NewInt(7)); o.String() != Some(NewUInt(7)).String() {
		t.Errorf("ToUInt(7) = %s", o)
	}
	if o := ToUInt(NewInt(-1)); o.String() != None().String() {
		t.Errorf("ToUInt(-1) = %s, want none", o)
	}
	if o := UIntToInt(NewUInt(math.MaxInt64)); o.String() != Some(NewInt(math.MaxInt64)).String() {
		t.Errorf("UIntToInt(max int) = %s", o)
	}
	if o := UIntToInt(NewUInt(math.MaxInt64 + 1)); o.String() != None().String() {
		t.Errorf("UIntToInt(max int + 1) = %s, want none", o)
	}
	if f := ToFloat(NewUInt(math.MaxUint64)).(*Float).Val; f != 18446744073709551615.0 {
		t.Errorf("ToFloat = %v", f)
	}
	if s := ToString(NewUInt(math.MaxUint64)).(*String).Val; s != "18446744073709551615" {
		t.Errorf("ToString = %q", s)
	}
	expectDefect(t, "Cannot convert Float to UInt", func() Value { return ToUInt(NewFloat(1)) })
	expectDefect(t, "Cannot convert Int to Int, only a UInt", func() Value { return UIntToInt(NewInt(1)) })
}
