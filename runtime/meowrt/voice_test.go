package meowrt

import "testing"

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
