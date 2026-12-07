package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

// A Go named type that is read as a number keeps its Go type through the
// arithmetic the program does on it (#324): time.second * 90 is a
// time.Duration, as it is in Go, so its methods are still there.
var (
	arithDur = types.GoType{Pkg: "time", Name: "Duration", Repr: tInt, Members: fakeMembers{
		"String":  method("String", types.GoFunc{Results: []types.Type{tString}}),
		"Seconds": method("Seconds", types.GoFunc{Results: []types.Type{types.FloatType{}}}),
	}}
	arithMonth = types.GoType{Pkg: "time", Name: "Month", Repr: tInt, Members: fakeMembers{
		"String": method("String", types.GoFunc{Results: []types.Type{tString}}),
	}}
	// A unit with an unsigned and a float representation, for the rule that
	// holds for every numeric representation.
	arithMask = types.GoType{Pkg: "p", Name: "Mask", Repr: types.UIntType{}}
	arithGain = types.GoType{Pkg: "p", Name: "Gain", Repr: types.FloatType{}}
)

var arithGo = fakeGo{
	"time.second":  {Kind: types.GoConstMember, Path: "time", Name: "Second", Type: arithDur},
	"time.minute":  {Kind: types.GoConstMember, Path: "time", Name: "Minute", Type: arithDur},
	"time.january": {Kind: types.GoConstMember, Path: "time", Name: "January", Type: arithMonth},
	"p.mask":       {Kind: types.GoConstMember, Path: "p", Name: "Mask", Type: arithMask},
	"p.gain":       {Kind: types.GoConstMember, Path: "p", Name: "Gain", Type: arithGain},
}

func arithVar(t *testing.T, expr string) (typ, errs string) {
	t.Helper()
	info, tes := goCheck(t, "nab go \"time\"\nnab go \"p\"\nnyan n = 3\nnyan f = 1.5\nnyan x = "+expr+"\n", arithGo)
	if info != nil && info.VarTypes["x"] != nil {
		typ = info.VarTypes["x"].String()
	}
	return typ, messages(tes)
}

// [1] The result of an operator is the Go type, whichever side it is on.
func TestGoNamedNumberKeepsItsTypeThroughArithmetic(t *testing.T) {
	tests := []struct{ expr, want string }{
		{"time.second + time.minute", "time.Duration"},
		{"time.second - time.minute", "time.Duration"},
		{"time.second * time.minute", "time.Duration"},
		{"time.minute / time.second", "time.Duration"},
		{"time.minute % time.second", "time.Duration"},
		{"time.second * 90", "time.Duration"},
		{"90 * time.second", "time.Duration"},
		{"time.second + n", "time.Duration"},
		{"n - time.second", "time.Duration"},
		{"time.minute / 2", "time.Duration"},
		{"2 / time.minute", "time.Duration"},
		{"time.minute % 7", "time.Duration"},
		{"7 % time.minute", "time.Duration"},
		{"-time.second", "time.Duration"},
		{"time.second * 90 + time.minute", "time.Duration"},
		{"(time.second * 90) * 2", "time.Duration"},
		// The same holds for the other representations.
		{"p.mask + p.mask", "p.Mask"},
		{"p.gain * 2.5", "p.Gain"},
		{"2.5 * p.gain", "p.Gain"},
		{"p.gain - f", "p.Gain"},
		{"-p.gain", "p.Gain"},
		// Plain numbers stay plain.
		{"n * 90", "int"},
		{"f * 2.5", "float"},
		{"-n", "int"},
	}
	for _, tt := range tests {
		got, errs := arithVar(t, tt.expr)
		if errs != "" || got != tt.want {
			t.Errorf("%s: type %q, errors %q; want %q", tt.expr, got, errs, tt.want)
		}
	}
}

// [2] Two different named types do not meet, as in Go; a Go type and a number
// of another kind do not either.
func TestGoNamedNumbersOfDifferentTypesDoNotMix(t *testing.T) {
	tests := []struct{ expr, want string }{
		{"time.second + time.january", "Cannot add time.Duration and time.Month"},
		{"time.january - time.second", "Cannot subtract time.Month and time.Duration"},
		{"time.second * time.january", "Cannot multiply time.Duration and time.Month"},
		{"time.second / time.january", "Cannot divide time.Duration and time.Month"},
		{"time.second % time.january", "Cannot modulo time.Duration and time.Month"},
		{"time.second + 1.5", "Cannot add time.Duration and float"},
		{"p.gain * 2", "Cannot multiply p.Gain and int"},
	}
	for _, tt := range tests {
		got, errs := arithVar(t, tt.expr)
		if !strings.Contains(errs, tt.want) {
			t.Errorf("%s: type %q, errors %q; want %q", tt.expr, got, errs, tt.want)
		}
	}
}

// [3] A comparison is a bool, and still lets a Go number meet a plain one. The
// rule for comparisons is not changed by #324.
func TestGoNamedNumberComparisonsAreBool(t *testing.T) {
	for _, op := range []string{"==", "!=", "<", "<=", ">", ">="} {
		for _, expr := range []string{"time.second " + op + " time.minute", "time.second " + op + " 5", "5 " + op + " time.second"} {
			got, errs := arithVar(t, expr)
			if errs != "" || got != "bool" {
				t.Errorf("%s: type %q, errors %q; want bool", expr, got, errs)
			}
		}
	}
}

// [4] The method a Go type has is still there after the arithmetic.
func TestMethodOfAComputedGoNumberIsCalled(t *testing.T) {
	tests := []struct{ expr, want string }{
		{"(time.second * 90).string()", "string"},
		{"(90 * time.second).string()", "string"},
		{"(-time.second).string()", "string"},
		{"(time.minute / time.second).seconds()", "float"},
	}
	for _, tt := range tests {
		got, errs := arithVar(t, tt.expr)
		if errs != "" || got != tt.want {
			t.Errorf("%s: type %q, errors %q; want %q", tt.expr, got, errs, tt.want)
		}
	}
}

// A Go number is still a number where one is wanted.
func TestComputedGoNumberStillPassesAsItsRepr(t *testing.T) {
	src := "nab go \"time\"\nmeow half(n int) int { n / 2 }\nnyan d = time.second * 90\nnyan a int = d / time.second\nnya(half(d))\n"
	if _, errs := goCheck(t, src, arithGo); len(errs) > 0 {
		t.Errorf("%s", messages(errs))
	}
}
