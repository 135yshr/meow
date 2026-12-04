package meowrt

import (
	"fmt"
	"testing"
)

// A dialect with words of its own for "Hiss!" and "nya~" says them instead;
// meow, with no table, keeps its own.
func TestRevoice(t *testing.T) {
	whisker := map[string]string{"Hiss!": "error:", "nya~": ""}
	for _, tc := range []struct{ in, want string }{
		{"Hiss! Division by zero, nya~", "error: Division by zero"},
		{"f.wsk:5:1: Hiss! Division by zero, nya~", "f.wsk:5:1: error: Division by zero"},
		{"Hiss! Cannot read x, nya~: no such file", "error: Cannot read x: no such file"},
		{"All 4 tests passed, nya~!", "All 4 tests passed!"},
		{"0 passed, 1 failed, nya~", "0 passed, 1 failed"},
		{"Hiss! boom", "error: boom"},
		{"caught: Hiss! division by zero", "caught: error: division by zero"},
		{"no marker at all", "no marker at all"},
		// Only the markers meow's messages put at the ends change; the same
		// words inside a file name or a value are what the message reports.
		{"Hiss! Cannot read nya~.wsk, nya~: open nya~.wsk: no such file",
			"error: Cannot read nya~.wsk: open nya~.wsk: no such file"},
		{`Hiss! the number of cases must be 1 or more, got "nya~", nya~`,
			`error: the number of cases must be 1 or more, got "nya~"`},
		{`    s = "a nya~"`, `    s = "a nya~"`},
		{"x Hiss! y", "x Hiss! y"},
		{"Hiss! Hiss! is a cat sound, nya~", "error: Hiss! is a cat sound"},
		{"  FAIL: test_a - panic: Hiss! boom, nya~", "  FAIL: test_a - panic: error: boom"},
		{"a.wsk:1:1: Hiss! a, nya~\na.wsk:2:1: Hiss! b, nya~", "a.wsk:1:1: error: a\na.wsk:2:1: error: b"},
		// The operating-system error follows ", nya~: " only, so a name or a
		// value holding " nya~: " is left as it is.
		{"Hiss! Cannot read x nya~: y.wsk, nya~: open x nya~: y.wsk: no such file",
			"error: Cannot read x nya~: y.wsk: open x nya~: y.wsk: no such file"},
		{`Hiss! the seed must be a non-negative whole number, got "a nya~: b", nya~`,
			`error: the seed must be a non-negative whole number, got "a nya~: b"`},
	} {
		if got := Revoice(tc.in, whisker); got != tc.want {
			t.Errorf("Revoice(%q) = %q, want %q", tc.in, got, tc.want)
		}
		if got := Revoice(tc.in, nil); got != tc.in {
			t.Errorf("meow's Revoice(%q) = %q, want it unchanged", tc.in, got)
		}
	}
}

// What a program prints follows the words it installed: an error value and
// nil in Whisker's words, and in meow's when none are installed.
func TestValuesPrintInTheProgramsWords(t *testing.T) {
	defer UseWords(nil)
	f := &Furball{Message: "Hiss! Division by zero, nya~"}

	UseWords(nil)
	if got := f.String(); got != "Hiss! Division by zero, nya~" {
		t.Errorf("meow error prints %q", got)
	}
	if got := NewNil().String(); got != "catnap" {
		t.Errorf("meow nil prints %q", got)
	}

	UseWords(map[string]string{"Hiss!": "error:", "nya~": "", "catnap": "nil"})
	if got := f.String(); got != "error: Division by zero" {
		t.Errorf("Whisker error prints %q", got)
	}
	if got := NewNil().String(); got != "nil" {
		t.Errorf("Whisker nil prints %q", got)
	}
	// The message itself keeps meow's words: code that tells a failure apart
	// by them reads Message, and only printing changes.
	if f.Message != "Hiss! Division by zero, nya~" {
		t.Errorf("the message changed: %q", f.Message)
	}
}

// An error the program raises with fail is its own words after the runtime's
// "Hiss!": a "nya~" in them is the program's, and stays.
func TestARaisedErrorKeepsTheProgramsWords(t *testing.T) {
	defer UseWords(nil)
	UseWords(map[string]string{"Hiss!": "error:", "nya~": ""})
	for msg, want := range map[string]string{
		"hello, nya~":      "error: hello, nya~",
		"Hiss! is a sound": "error: Hiss! is a sound",
		"purr nya~ purr":   "error: purr nya~ purr",
	} {
		f, ok := Hiss(NewString(msg)).(*Furball)
		if !ok {
			t.Fatalf("Hiss(%q) is not an error", msg)
		}
		if got := f.String(); got != want {
			t.Errorf("fail(%q) prints %q, want %q", msg, got, want)
		}
	}
}

// A raised error keeps its mark when it is handed to the program (gag,
// recover), so it still prints the program's own words.
func TestAHandledRaisedErrorKeepsTheProgramsWords(t *testing.T) {
	defer UseWords(nil)
	UseWords(map[string]string{"Hiss!": "error:", "nya~": ""})
	handled := Gag(NewFunc("f", func(args ...Value) Value { return Hiss(NewString("hello, nya~")) }))
	if got := handled.String(); got != "error: hello, nya~" {
		t.Errorf("a handled fail prints %q", got)
	}
}

// A message the program raised is its own text after the runtime's "Hiss!",
// however it ends and whatever its later lines say, and it stays so when it
// is raised out of a typed function as a panic.
func TestARaisedMessageIsTheProgramsOwnText(t *testing.T) {
	defer UseWords(nil)
	UseWords(map[string]string{"Hiss!": "error:", "nya~": ""})
	for in, want := range map[string]string{
		"Hiss! hello, nya~":        "error: hello, nya~",
		"Hiss! hello\nHiss! world": "error: hello\nHiss! world",
		"f.wsk:2:1: Hiss! hi nya~": "f.wsk:2:1: error: hi nya~",
	} {
		if got := sayRaised(in); got != want {
			t.Errorf("sayRaised(%q) = %q, want %q", in, got, want)
		}
	}
	panicked := func() (r any) {
		defer func() { r = recover() }()
		Propagate(&Furball{Message: "Hiss! hello, nya~", Raised: true})
		return nil
	}()
	if got := SayPanic(panicked); got != "error: hello, nya~" {
		t.Errorf("SayPanic(a raised panic) = %q", got)
	}
	if got := fmt.Sprint(panicked); got != "Hiss! hello, nya~" {
		t.Errorf("a raised panic reads as %q, want the message as raised", got)
	}
	if got := SayPanic("Hiss! Division by zero, nya~"); got != "error: Division by zero" {
		t.Errorf("SayPanic(a runtime panic) = %q", got)
	}
	caught := Gag(NewFunc("f", func(...Value) Value {
		return Propagate(&Furball{Message: "Hiss! hello, nya~", Raised: true})
	}))
	if got := caught.String(); got != "error: hello, nya~" {
		t.Errorf("a raised error caught by gag says %q", got)
	}
}
