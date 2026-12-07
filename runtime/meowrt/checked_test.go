package meowrt

import (
	"math"
	"testing"
)

func TestIntArithmeticOverflowIsADefect(t *testing.T) {
	hi, lo := NewInt(math.MaxInt64), NewInt(math.MinInt64)
	cases := map[string]func() Value{
		"max + 1":            func() Value { return Add(hi, NewInt(1)) },
		"1 + max":            func() Value { return Add(NewInt(1), hi) },
		"min + -1":           func() Value { return Add(lo, NewInt(-1)) },
		"min - 1":            func() Value { return Sub(lo, NewInt(1)) },
		"max - -1":           func() Value { return Sub(hi, NewInt(-1)) },
		"0 - min":            func() Value { return Sub(NewInt(0), lo) },
		"max * 2":            func() Value { return Mul(hi, NewInt(2)) },
		"min * -1":           func() Value { return Mul(lo, NewInt(-1)) },
		"-1 * min":           func() Value { return Mul(NewInt(-1), lo) },
		"3037000500 squared": func() Value { return Mul(NewInt(3037000500), NewInt(3037000500)) },
		"min / -1":           func() Value { return Div(lo, NewInt(-1)) },
		"min % -1":           func() Value { return Mod(lo, NewInt(-1)) },
		"-min":               func() Value { return Negate(lo) },
		"AddInt":             func() Value { return NewInt(AddInt(math.MaxInt64, 1)) },
		"DivInt min":         func() Value { return NewInt(DivInt(math.MinInt64, -1)) },
	}
	for name, fn := range cases {
		t.Run(name, func(t *testing.T) { expectDefect(t, "Integer overflow", fn) })
	}
}

func TestIntArithmeticAtTheEdgesIsExact(t *testing.T) {
	hi, lo := int64(math.MaxInt64), int64(math.MinInt64)
	if got := AddInt(hi, -1); got != hi-1 {
		t.Errorf("max + -1 = %d", got)
	}
	if got := AddInt(lo, hi); got != -1 {
		t.Errorf("min + max = %d", got)
	}
	if got := SubInt(lo, -1); got != lo+1 {
		t.Errorf("min - -1 = %d", got)
	}
	if got := SubInt(-1, hi); got != lo {
		t.Errorf("-1 - max = %d", got)
	}
	if got := MulInt(lo, 1); got != lo {
		t.Errorf("min * 1 = %d", got)
	}
	if got := MulInt(3037000499, 3037000499); got != 9223372030926249001 {
		t.Errorf("3037000499 squared = %d", got)
	}
	if got := MulInt(0, lo); got != 0 {
		t.Errorf("0 * min = %d", got)
	}
	if got := DivInt(lo, 1); got != lo {
		t.Errorf("min / 1 = %d", got)
	}
	if got := DivInt(hi, -1); got != -hi {
		t.Errorf("max / -1 = %d", got)
	}
	if got := ModInt(lo, 2); got != 0 {
		t.Errorf("min %% 2 = %d", got)
	}
	if got := NegInt(hi); got != -hi {
		t.Errorf("-max = %d", got)
	}
}

func TestIntDivisionByZeroIsStillADefect(t *testing.T) {
	expectDefect(t, "Division by zero", func() Value { return Div(NewInt(1), NewInt(0)) })
	expectDefect(t, "Division by zero", func() Value { return Mod(NewInt(1), NewInt(0)) })
}

// An overflow names the type the way the program's dialect writes it: int and
// uint in meow, and in the words installed when a program installs others.
func TestOverflowNamesTheTypeInTheProgramsDialect(t *testing.T) {
	defer UseWords(nil)
	cases := []struct {
		name  string
		words map[string]string
		fn    func() Value
		want  string
	}{
		{"meow int", nil, func() Value { return NewInt(AddInt(math.MaxInt64, 2)) }, "does not fit in an int"},
		{"meow negate", nil, func() Value { return NewInt(NegInt(math.MinInt64)) }, "does not fit in an int"},
		{"meow uint", nil, func() Value { return NewUInt(SubUInt(1, 2)) }, "does not fit in a uint"},
		{"installed int", map[string]string{"int": "Int"}, func() Value { return NewInt(AddInt(math.MaxInt64, 2)) }, "does not fit in an Int"},
		{"installed negate", map[string]string{"int": "Int"}, func() Value { return NewInt(NegInt(math.MinInt64)) }, "does not fit in an Int"},
		{"installed uint", map[string]string{"uint": "UInt"}, func() Value { return NewUInt(SubUInt(1, 2)) }, "does not fit in a UInt"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			UseWords(c.words)
			expectDefect(t, c.want, c.fn)
		})
	}
}
