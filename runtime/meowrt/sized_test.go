package meowrt

import (
	"math"
	"strings"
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

func TestAConversionReadsANumberFromText(t *testing.T) {
	cases := []struct {
		got  Value
		want string
	}{
		{ConvertInt(NewString(" 42 ")), "42"},
		{ConvertFloat(NewString("3.5")), "3.5"},
		{Convert(NewString("200"), KUint8), "200"},
		{Convert(NewString("-128"), KInt8), "-128"},
		{Convert(NewString("1.5"), KFloat32), "1.5"},
		{Convert(NewString("300"), KUint8), `Hiss! Cannot read "300" as uint8, nya~`},
		{Convert(NewString("-1"), KUint), `Hiss! Cannot read "-1" as uint, nya~`},
		{ConvertInt(NewString("cat")), `Hiss! Cannot read "cat" as an Int, nya~`},
	}
	for i, c := range cases {
		if c.got.String() != c.want {
			t.Errorf("case %d: got %s, want %s", i, c.got, c.want)
		}
	}
}

func TestAConversionRefusesACaughtErrorValue(t *testing.T) {
	caught := &Furball{Message: "Hiss! boom", Handled: true}
	for i, got := range []Value{ConvertInt(caught), ConvertFloat(caught), Convert(caught, KUint8)} {
		f, ok := got.(*Furball)
		if !ok || f == caught || !strings.Contains(f.Message, "Cannot convert") {
			t.Errorf("case %d: got %v, want a conversion error", i, got)
		}
	}
	live := &Furball{Message: "Hiss! boom"}
	if got := ConvertInt(live); got != live {
		t.Errorf("an uncaught Furball became %v, want it passed through", got)
	}
}
