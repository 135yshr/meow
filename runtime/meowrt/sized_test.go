package meowrt

import (
	"math"
	"testing"
)

func TestSizedArithmeticWrapsLikeGo(t *testing.T) {
	cases := []struct {
		got  Value
		want string
	}{
		{Add(NewSized(KUint8, 255), NewSized(KUint8, 1)), "0"},
		{Add(NewSized(KInt8, 127), NewInt(1)), "-128"},
		{Sub(NewSized(KUint, 0), NewSized(KUint, 1)), "18446744073709551615"},
		{Mul(NewSized(KInt16, 300), NewSized(KInt16, 300)), "24464"},
		{Div(NewSized(KInt8, -128), NewSized(KInt8, -1)), "-128"},
		{Negate(NewSized(KInt8, -128)), "-128"},
		{Convert(NewInt(300), KUint8), "44"},
		{Convert(NewFloat(-3.9), KInt32), "-3"},
		{ConvertInt(NewSized(KUint64, uint64(math.MaxUint64))), "-1"},
	}
	for i, c := range cases {
		if c.got.String() != c.want {
			t.Errorf("case %d: got %s, want %s", i, c.got, c.want)
		}
	}
}

func TestSizedDivisionByZeroIsAFurball(t *testing.T) {
	r := Div(NewSized(KUint, 1), NewSized(KUint, 0))
	if f, ok := r.(*Furball); !ok || f.Message != "Hiss! Division by zero, nya~" {
		t.Errorf("got %v, want the division by zero Furball", r)
	}
}

func TestDifferentSizedKindsDoNotMeet(t *testing.T) {
	if _, ok := Add(NewSized(KInt8, 1), NewSized(KInt16, 1)).(*Furball); !ok {
		t.Error("int8 + int16 did not fail")
	}
}

func TestAFloat32NaNIsUnordered(t *testing.T) {
	inf := NewSized(KFloat32, math.Inf(1))
	nan := Sub(inf, inf)
	for name, got := range map[string]Value{
		"==": Equal(nan, nan), "<": LessThan(nan, nan), "<=": LessEqual(nan, nan),
		">": GreaterThan(nan, nan), ">=": GreaterEqual(nan, nan),
	} {
		if got.IsTruthy() {
			t.Errorf("NaN %s NaN is true, want false", name)
		}
	}
	if !NotEqual(nan, nan).IsTruthy() {
		t.Error("NaN != NaN is false, want true")
	}
}
