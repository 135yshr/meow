package meowrt

import (
	"math"
	"testing"
)

func TestIntArithmeticOverflowIsADefect(t *testing.T) {
	max, min := NewInt(math.MaxInt64), NewInt(math.MinInt64)
	cases := map[string]func() Value{
		"max + 1":            func() Value { return Add(max, NewInt(1)) },
		"1 + max":            func() Value { return Add(NewInt(1), max) },
		"min + -1":           func() Value { return Add(min, NewInt(-1)) },
		"min - 1":            func() Value { return Sub(min, NewInt(1)) },
		"max - -1":           func() Value { return Sub(max, NewInt(-1)) },
		"0 - min":            func() Value { return Sub(NewInt(0), min) },
		"max * 2":            func() Value { return Mul(max, NewInt(2)) },
		"min * -1":           func() Value { return Mul(min, NewInt(-1)) },
		"-1 * min":           func() Value { return Mul(NewInt(-1), min) },
		"3037000500 squared": func() Value { return Mul(NewInt(3037000500), NewInt(3037000500)) },
		"min / -1":           func() Value { return Div(min, NewInt(-1)) },
		"min % -1":           func() Value { return Mod(min, NewInt(-1)) },
		"-min":               func() Value { return Negate(min) },
		"AddInt":             func() Value { return NewInt(AddInt(math.MaxInt64, 1)) },
		"DivInt min":         func() Value { return NewInt(DivInt(math.MinInt64, -1)) },
	}
	for name, fn := range cases {
		t.Run(name, func(t *testing.T) { expectDefect(t, "Integer overflow", fn) })
	}
}

func TestIntArithmeticAtTheEdgesIsExact(t *testing.T) {
	max, min := int64(math.MaxInt64), int64(math.MinInt64)
	if got := AddInt(max, -1); got != max-1 {
		t.Errorf("max + -1 = %d", got)
	}
	if got := AddInt(min, max); got != -1 {
		t.Errorf("min + max = %d", got)
	}
	if got := SubInt(min, -1); got != min+1 {
		t.Errorf("min - -1 = %d", got)
	}
	if got := SubInt(-1, max); got != min {
		t.Errorf("-1 - max = %d", got)
	}
	if got := MulInt(min, 1); got != min {
		t.Errorf("min * 1 = %d", got)
	}
	if got := MulInt(3037000499, 3037000499); got != 9223372030926249001 {
		t.Errorf("3037000499 squared = %d", got)
	}
	if got := MulInt(0, min); got != 0 {
		t.Errorf("0 * min = %d", got)
	}
	if got := DivInt(min, 1); got != min {
		t.Errorf("min / 1 = %d", got)
	}
	if got := DivInt(max, -1); got != -max {
		t.Errorf("max / -1 = %d", got)
	}
	if got := ModInt(min, 2); got != 0 {
		t.Errorf("min %% 2 = %d", got)
	}
	if got := NegInt(max); got != -max {
		t.Errorf("-max = %d", got)
	}
}

func TestIntDivisionByZeroIsStillADefect(t *testing.T) {
	expectDefect(t, "Division by zero", func() Value { return Div(NewInt(1), NewInt(0)) })
	expectDefect(t, "Division by zero", func() Value { return Mod(NewInt(1), NewInt(0)) })
}
