package meowrt

import (
	"io/fs"
	"math"
	"testing"
	"time"
)

// A value read out of a Go named type keeps that type through the operators
// (#324): time.second * 90 is still a time.Duration, as it is in Go, so a
// method of the type can be called on the result.

type gain float64

func (g gain) Double() gain { return g * 2 }

type mask uint64

func (m mask) Bits() int { return int(m) }

type shade string

func (s shade) Loud() string { return string(s) + "!" }

type temperature float32

func (temperature) Unit() string { return "K" }

// originOf is the Go value a result was read out of.
func originOf(t *testing.T, v Value) any {
	t.Helper()
	o, ok := v.(Origin)
	if !ok {
		t.Fatalf("%T has no origin", v)
	}
	return o.Origin()
}

func wantOrigin(t *testing.T, what string, v Value, want any) {
	t.Helper()
	if got := originOf(t, v); got != want {
		t.Errorf("%s: origin %#v (%T), want %#v (%T)", what, got, got, want, want)
	}
}

// [5] A result takes the Go type of an operand that has one, whichever side.
func TestOperatorsCarryTheGoTypeOfAnOperand(t *testing.T) {
	sec := FromGo(time.Second)
	minute := FromGo(time.Minute)
	tests := []struct {
		name string
		got  Value
		want time.Duration
	}{
		{"Duration + Duration", Add(sec, minute), time.Minute + time.Second},
		{"Duration - Duration", Sub(minute, sec), time.Minute - time.Second},
		{"Duration * Duration", Mul(FromGo(time.Duration(2)), FromGo(time.Duration(3))), 6},
		{"Duration / Duration", Div(minute, sec), 60},
		{"Duration % Duration", Mod(minute, FromGo(7*time.Second)), 4 * time.Second},
		{"Duration * Int", Mul(sec, NewInt(90)), 90 * time.Second},
		{"Int * Duration", Mul(NewInt(90), sec), 90 * time.Second},
		{"Duration - Int", Sub(sec, NewInt(1)), time.Second - 1},
		{"Int - Duration", Sub(NewInt(1), sec), 1 - time.Second},
		{"Int / Duration", Div(NewInt(1e9*60), sec), 60},
		{"Int % Duration", Mod(NewInt(7), FromGo(time.Duration(4))), 3},
		{"Duration / Int", Div(minute, NewInt(60)), time.Second},
		{"-Duration", Negate(sec), -time.Second},
		{"chained", Add(Mul(sec, NewInt(90)), minute), 150 * time.Second},
	}
	for _, tt := range tests {
		wantOrigin(t, tt.name, tt.got, tt.want)
		// The number is what it was.
		if n, ok := tt.got.(*Int); !ok || n.Val != int64(tt.want) {
			t.Errorf("%s: value %v, want %d", tt.name, tt.got, int64(tt.want))
		}
	}
}

// The method of the type is called on the result.
func TestMethodOfACarriedGoTypeIsCalled(t *testing.T) {
	e := Mul(FromGo(time.Second), NewInt(90))
	if got := CallMember(e, "string"); got.String() != "1m30s" {
		t.Errorf("(time.second * 90).string() = %v, want 1m30s", got)
	}
}

// Plain numbers stay plain, and the printed form of a carried one is the number.
func TestOperatorsLeavePlainValuesWithoutAnOrigin(t *testing.T) {
	for name, v := range map[string]Value{
		"int":   Mul(NewInt(2), NewInt(3)),
		"float": Mul(NewFloat(2), NewFloat(3)),
		"uint":  Mul(NewUInt(2), NewUInt(3)),
		"str":   Add(NewString("a"), NewString("b")),
		"neg":   Negate(NewInt(2)),
	} {
		if got := originOf(t, v); got != nil {
			t.Errorf("%s: origin %#v, want none", name, got)
		}
	}
	if got := Mul(FromGo(time.Second), NewInt(90)).String(); got != "90000000000" {
		t.Errorf("a Duration prints as %q, want the number 90000000000", got)
	}
}

// Every kind of number carries its type.
func TestOperatorsCarryUnsignedFloatAndTextTypes(t *testing.T) {
	wantOrigin(t, "UInt", Add(FromGo(mask(1)), NewUInt(2)), mask(3))
	wantOrigin(t, "UInt sub", Sub(NewUInt(5), FromGo(mask(2))), mask(3))
	wantOrigin(t, "UInt mod", Mod(FromGo(mask(7)), NewUInt(4)), mask(3))
	wantOrigin(t, "Float", Mul(FromGo(gain(1.5)), NewFloat(2)), gain(3))
	wantOrigin(t, "Float neg", Negate(FromGo(gain(1.5))), gain(-1.5))
	wantOrigin(t, "String", Add(FromGo(shade("a")), NewString("b")), shade("ab"))
	wantOrigin(t, "String right", Add(NewString("a"), FromGo(shade("b"))), shade("ab"))
	if got := CallMember(Mul(FromGo(gain(1.5)), NewFloat(2)), "double"); got.String() != "6" {
		t.Errorf("double of a carried gain = %v, want 6", got)
	}
}

// [6] Types that disagree leave a plain value: the checker could not tell, so
// the arithmetic itself does not stop.
func TestOperatorsOfDifferentGoTypesGiveAPlainValue(t *testing.T) {
	sec := FromGo(time.Second)
	jan := FromGo(time.January)
	for name, v := range map[string]Value{
		"add": Add(sec, jan),
		"sub": Sub(sec, jan),
		"mul": Mul(sec, jan),
		"div": Div(sec, jan),
		"mod": Mod(sec, jan),
	} {
		if got := originOf(t, v); got != nil {
			t.Errorf("%s: origin %#v, want none", name, got)
		}
	}
	if n := Add(sec, jan).(*Int).Val; n != int64(time.Second)+int64(time.January) {
		t.Errorf("the sum is %d", n)
	}
}

// A pointer a call filled in is a value of its own (#328), not the number it
// points at: the arithmetic neither reads through it nor carries it.
func TestOperatorsDoNotCarryAPointer(t *testing.T) {
	n := 4
	expectDefect(t, "Cannot add", func() Value { return Add(FromGo(&n), NewInt(1)) })
}

// [7] A result that does not fit the type is a defect, as it is for an int.
func TestCarriedGoTypeOutOfRangeIsADefect(t *testing.T) {
	big := FromGo(time.Duration(math.MaxInt64))
	expectDefect(t, "Integer overflow", func() Value { return Add(big, NewInt(1)) })
	expectDefect(t, "Integer overflow", func() Value { return Mul(big, NewInt(2)) })
	expectDefect(t, "Integer overflow", func() Value { return Sub(FromGo(time.Duration(math.MinInt64)), NewInt(1)) })
	expectDefect(t, "Division by zero", func() Value { return Div(FromGo(time.Second), NewInt(0)) })
	expectDefect(t, "Division by zero", func() Value { return Mod(FromGo(time.Second), NewInt(0)) })
	expectDefect(t, "negating", func() Value { return Negate(FromGo(time.Duration(math.MinInt64))) })
	expectDefect(t, "Integer overflow", func() Value { return Add(FromGo(mask(math.MaxUint64)), NewUInt(1)) })
	expectDefect(t, "Integer overflow", func() Value { return Sub(FromGo(mask(1)), NewUInt(2)) })
}

// A type narrower than an Int does not wrap around either.
func TestCarriedNarrowGoTypeOutOfRangeIsADefect(t *testing.T) {
	mode := FromGo(fs.FileMode(0o644))
	wantOrigin(t, "in range", Add(mode, NewInt(1)), fs.FileMode(0o645))
	expectDefect(t, "does not fit", func() Value { return Sub(mode, NewInt(0o645)) })
	expectDefect(t, "does not fit", func() Value { return Mul(mode, NewInt(math.MaxInt32)) })
	expectDefect(t, "does not fit", func() Value { return Negate(mode) })
	// A plain Int is not held to the range of a type it is not.
	if got := Mul(NewInt(1<<40), NewInt(2)).(*Int).Val; got != 1<<41 {
		t.Errorf("got %d", got)
	}
}

// A float32 type is held to its range as well.
func TestCarriedFloat32OutOfRangeIsADefect(t *testing.T) {
	expectDefect(t, "does not fit", func() Value { return Mul(FromGo(temperature(3e38)), NewFloat(10)) })
}
