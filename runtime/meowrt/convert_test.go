package meowrt

import (
	"io/fs"
	"math"
	"reflect"
	"testing"
	"time"
)

// A Go type written as a call converts to it (#325), as Go does:
// time.Duration(5) is a Duration, with the methods of one.

type label string

func (l label) Loud() string { return string(l) + "!" }

type path []string

func (p path) Len() int { return len(p) }

func TestConvertGivesTheGoType(t *testing.T) {
	tests := []struct {
		name string
		got  Value
		want any
	}{
		{"Duration", ConvertTo[time.Duration]("time.Duration", NewInt(5)), time.Duration(5)},
		{"Duration of a Duration", ConvertTo[time.Duration]("time.Duration", FromGo(time.Second)), time.Second},
		{"Month of a Duration", ConvertTo[time.Month]("time.Month", FromGo(time.Duration(3))), time.March},
		{"Duration of a Month", ConvertTo[time.Duration]("time.Duration", FromGo(time.March)), time.Duration(3)},
		{"FileMode", ConvertTo[fs.FileMode]("os.FileMode", NewInt(0o644)), fs.FileMode(0o644)},
		{"UInt type", ConvertTo[mask]("p.Mask", NewUInt(7)), mask(7)},
		{"Float type", ConvertTo[gain]("p.Gain", NewFloat(1.5)), gain(1.5)},
		{"an Int into a Float type", ConvertTo[gain]("p.Gain", NewInt(2)), gain(2)},
		{"text type", ConvertTo[label]("p.Label", NewString("x")), label("x")},
		{"list type", ConvertTo[path]("p.Path", NewList(NewString("a"), NewString("b"))), path{"a", "b"}},
	}
	for _, tt := range tests {
		got := originOf(t, tt.got)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: origin %#v (%T), want %#v (%T)", tt.name, got, got, tt.want, tt.want)
		}
	}
}

// The value still reads as the number it is.
func TestConvertedValueReadsAsItsRepr(t *testing.T) {
	if got := ConvertTo[time.Duration]("time.Duration", NewInt(5)); got.String() != "5" || got.Type() != "Int" {
		t.Errorf("time.Duration(5) is %s %v, want the Int 5", got.Type(), got)
	}
}

// The type's methods are there on the result.
func TestConvertedValueHasTheMethodsOfTheType(t *testing.T) {
	for _, tt := range []struct {
		name string
		v    Value
		call string
		want string
	}{
		{"Duration", ConvertTo[time.Duration]("time.Duration", NewInt(90_000_000_000)), "string", "1m30s"},
		{"Month", ConvertTo[time.Month]("time.Month", NewInt(3)), "string", "March"},
		{"text type", ConvertTo[label]("p.Label", NewString("x")), "loud", "x!"},
		{"list type", ConvertTo[path]("p.Path", NewList(NewString("a"))), "len", "1"},
	} {
		if got := CallMember(tt.v, tt.call); got.String() != tt.want {
			t.Errorf("%s: %s = %v, want %s", tt.name, tt.call, got, tt.want)
		}
	}
}

// [6] A type narrower than an Int is held to its range, rather than wrapped.
func TestConvertOutOfRangeIsADefect(t *testing.T) {
	expectDefect(t, "does not fit", func() Value { return ConvertTo[fs.FileMode]("os.FileMode", NewInt(-1)) })
	expectDefect(t, "does not fit", func() Value { return ConvertTo[fs.FileMode]("os.FileMode", NewInt(1<<32)) })
	expectDefect(t, "does not fit", func() Value { return ConvertTo[fs.FileMode]("os.FileMode", NewInt(math.MaxInt64)) })
	if got := originOf(t, ConvertTo[fs.FileMode]("os.FileMode", NewInt(math.MaxUint32))); got != fs.FileMode(math.MaxUint32) {
		t.Errorf("the largest that fits: %#v", got)
	}
}

// A value of another kind is a defect that names the conversion.
func TestConvertOfTheWrongKindIsADefect(t *testing.T) {
	expectDefect(t, "time.Duration", func() Value { return ConvertTo[time.Duration]("time.Duration", NewFloat(1.5)) })
	expectDefect(t, "time.Duration", func() Value { return ConvertTo[time.Duration]("time.Duration", NewString("x")) })
	expectDefect(t, "p.Mask", func() Value { return ConvertTo[mask]("p.Mask", NewInt(1)) })
}
