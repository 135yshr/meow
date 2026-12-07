package random

import (
	"errors"
	"strings"
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
)

// stubInt pins the integer source so the assertions are about the conversion
// and the bounds, not about which value happened to come out.
func stubInt(t *testing.T, value int64) *int64 {
	t.Helper()
	original := randomInt
	t.Cleanup(func() { randomInt = original })
	var bound int64
	randomInt = func(n int64) int64 {
		bound = n
		return value
	}
	return &bound
}

func TestRoll(t *testing.T) {
	bound := stubInt(t, 7)

	if got := Roll(meowrt.NewInt(10)); got.String() != "7" {
		t.Errorf("got %q, want %q", got.String(), "7")
	}
	if *bound != 10 {
		t.Errorf("bound: got %d, want 10", *bound)
	}
}

// The bound is exclusive and must be positive: roll(0) has no valid answer.
func TestRollRejectsNonPositiveBound(t *testing.T) {
	for _, n := range []int64{0, -1} {
		expectDefect(t, func() { Roll(meowrt.NewInt(n)) })
	}
}

func TestDrift(t *testing.T) {
	original := randomFloat
	t.Cleanup(func() { randomFloat = original })
	randomFloat = func() float64 { return 0.25 }

	if got := Drift(); got.String() != "0.25" {
		t.Errorf("got %q, want %q", got.String(), "0.25")
	}
}

func TestPick(t *testing.T) {
	bound := stubInt(t, 1)

	list := meowrt.NewList(meowrt.NewString("a"), meowrt.NewString("b"), meowrt.NewString("c"))
	if got := Pick(list); got.String() != "b" {
		t.Errorf("got %q, want %q", got.String(), "b")
	}
	if *bound != 3 {
		t.Errorf("bound: got %d, want 3", *bound)
	}
}

func TestPickRejectsEmptyList(t *testing.T) {
	expectDefect(t, func() { Pick(meowrt.NewList()) })
}

func TestTuft(t *testing.T) {
	original := randomBytes
	t.Cleanup(func() { randomBytes = original })
	randomBytes = func(b []byte) (int, error) {
		for i := range b {
			b[i] = 0xAB
		}
		return len(b), nil
	}

	got := Tuft(meowrt.NewInt(4))
	if got.String() != "abababab" {
		t.Errorf("got %q, want %q", got.String(), "abababab")
	}
}

// Hex doubles the length, which callers sizing an identifier need to know.
func TestTuftLengthIsTwiceTheBytes(t *testing.T) {
	got := Tuft(meowrt.NewInt(8))
	if len(got.String()) != 16 {
		t.Errorf("got %d characters, want 16", len(got.String()))
	}
}

func TestTuftBounds(t *testing.T) {
	for _, n := range []int64{0, -1, maxTuftBytes + 1} {
		expectDefect(t, func() { Tuft(meowrt.NewInt(n)) })
	}
}

func TestTuftReportsSourceFailure(t *testing.T) {
	original := randomBytes
	t.Cleanup(func() { randomBytes = original })
	randomBytes = func([]byte) (int, error) { return 0, errors.New("entropy exhausted") }

	defer func() {
		r := recover()
		v, ok := meowrt.AsViolation(r)
		if !ok || v.Kind != meowrt.KindDefect || !strings.Contains(v.Msg(), "entropy exhausted") {
			t.Errorf("recovered %#v, want a defect naming the cause", r)
		}
	}()
	Tuft(meowrt.NewInt(4))
	t.Error("did not end in a defect")
}

func TestArityAndTypeErrorsAreDefects(t *testing.T) {
	tests := []struct {
		name string
		got  func() meowrt.Value
	}{
		{"roll with no argument", func() meowrt.Value { return Roll() }},
		{"roll with a non-int", func() meowrt.Value { return Roll(meowrt.NewString("ten")) }},
		{"drift with an argument", func() meowrt.Value { return Drift(meowrt.NewInt(1)) }},
		{"pick with no argument", func() meowrt.Value { return Pick() }},
		{"pick with a non-list", func() meowrt.Value { return Pick(meowrt.NewString("abc")) }},
		{"tuft with no argument", func() meowrt.Value { return Tuft() }},
		{"tuft with a non-int", func() meowrt.Value { return Tuft(meowrt.NewString("eight")) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectDefect(t, func() { tt.got() })
		})
	}
}

// expectDefect fails the test unless fn ends in a defect: a call made wrongly
// is the program's mistake, which nothing can catch.
func expectDefect(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if v, ok := meowrt.AsViolation(r); !ok || v.Kind != meowrt.KindDefect {
			t.Fatalf("recovered %#v, want a defect", r)
		}
	}()
	fn()
	t.Fatal("did not end in a defect")
}

// A wrong argument names the type the way the program's dialect writes it: an
// int in meow, an Int in Whisker.
func TestABoundOfTheWrongTypeNamesIntInTheProgramsDialect(t *testing.T) {
	defer meowrt.UseWords(nil)
	tests := []struct {
		name  string
		words map[string]string
		got   func() meowrt.Value
		want  string
	}{
		{"meow roll", nil, func() meowrt.Value { return Roll(meowrt.NewString("ten")) }, "roll expects an int bound"},
		{"meow tuft", nil, func() meowrt.Value { return Tuft(meowrt.NewString("eight")) }, "tuft expects an int length"},
		{"whisker roll", map[string]string{"int": "Int"}, func() meowrt.Value { return Roll(meowrt.NewString("ten")) }, "roll expects an Int bound"},
		{"whisker tuft", map[string]string{"int": "Int"}, func() meowrt.Value { return Tuft(meowrt.NewString("eight")) }, "tuft expects an Int length"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meowrt.UseWords(tt.words)
			defer func() {
				v, ok := meowrt.AsViolation(recover())
				if !ok || !strings.Contains(v.Message, tt.want) {
					t.Fatalf("got %#v, want a defect containing %q", v, tt.want)
				}
			}()
			tt.got()
		})
	}
}
