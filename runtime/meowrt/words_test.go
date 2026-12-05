package meowrt

import (
	"strings"
	"testing"
)

// TestWordsNameTheProgramsDialect: with a dialect's words in use, runtime
// messages name its builtins and types; without them, meow's.
func TestWordsNameTheProgramsDialect(t *testing.T) {
	t.Cleanup(func() { UseWords(nil) })
	check := func(want map[string]string) {
		t.Helper()
		if got := defectAsFurball(func() Value { return Lick(NewInt(1), NewFunc("f", func(...Value) Value { return nil })) }).String(); !strings.Contains(got, want["lick"]) {
			t.Errorf("Lick on an Int: %q, want it to name %q", got, want["lick"])
		}
		if got := NewFunc("f", func(...Value) Value { return nil }).String(); got != "<"+want["meow"]+" f>" {
			t.Errorf("a Func prints %q, want %q", got, "<"+want["meow"]+" f>")
		}
		if got := (&Furball{Message: "x"}).Type(); got != want["Furball"] {
			t.Errorf("a Furball's type is %q, want %q", got, want["Furball"])
		}
		if got := defectAsFurball(func() Value { return Whiff(NewInt(1), NewString("a")) }).String(); !strings.Contains(got, want["whiff"]+" requires") {
			t.Errorf("Whiff on an Int: %q, want it to name %q", got, want["whiff"])
		}
	}
	check(map[string]string{"lick": "lick", "meow": "meow", "Furball": "Furball", "whiff": "whiff"})
	UseWords(map[string]string{"lick": "map", "meow": "fn", "Furball": "Error", "whiff": "contains"})
	check(map[string]string{"lick": "map", "meow": "fn", "Furball": "Error", "whiff": "contains"})
	UseWords(nil)
	check(map[string]string{"lick": "lick", "meow": "meow", "Furball": "Furball", "whiff": "whiff"})
}
