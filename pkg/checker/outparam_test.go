package checker_test

import (
	"strings"
	"testing"
)

// _ marks where a Go function writes its result, so it goes in a call to Go
// and nowhere else.
func TestOutParamIsOnlyForGoCalls(t *testing.T) {
	const refused = "_ marks a Go out-parameter, so it only goes in a call to a Go function"
	pre := "nab go \"encoding/json\"\nnab \"clock\"\nmeow f(a int, b int) int { a }\n"
	tests := []struct {
		name, src, want string // want is empty when the program is accepted
	}{
		{"a Go package function", "pounce meow g(t string) { nyan v = json.unmarshal(t, _)\n nya(v) }", ""},
		{"a member of a value", "pounce meow g(c string) { nyan v = c.read(_)\n nya(v) }", ""},
		{"a meow function", "nyan v = f(1, _)", refused},
		{"a builtin", "nya(_)", refused},
		{"a function of meow's own package", "nyan v = clock.now(_)", refused},
		{"a bare name", "nyan v = _", refused},
		{"inside an expression", "nyan v = f(1, 2) + _", refused},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := check(t, pre+tt.src)
			if tt.want == "" {
				if len(errs) > 0 {
					t.Fatalf("unexpected errors: %v", errs)
				}
				return
			}
			for _, e := range errs {
				if strings.Contains(e.Message, tt.want) {
					return
				}
			}
			t.Errorf("want an error containing %q, got %v", tt.want, errs)
		})
	}
}

// _ marks a Go out-parameter, so it never goes to a function field of a record
// the program declares: that field is a meow function, not a Go one.
func TestOutParamIsRefusedForARecordsFunctionField(t *testing.T) {
	const refused = "_ marks a Go out-parameter, so it only goes in a call to a Go function"
	tests := []struct {
		name string
		src  string
	}{
		{"meow record field", "kitty Handler { run: paw(int) int }\nmeow twice(x int) int { x * 2 }\nnyan h = Handler(twice)\nnyan v = h.run(_)\n"},
		{"meow sum variant", "kitty Job { Quick(run: paw(int) int), Slow(run: paw(int) int, delay: int) }\nmeow twice(x int) int { x * 2 }\nnyan j = Quick(twice)\nnyan v = j.run(_)\n"},
		{"meow non-function field", "kitty Cat { name: string }\nnyan c = Cat(\"tama\")\nnyan v = c.name(_)\n"},
		{"meow nested receiver", "kitty Handler { run: paw(int) int }\nkitty Wrap { h: Handler }\nmeow twice(x int) int { x * 2 }\nnyan w = Wrap(Handler(twice))\nnyan v = w.h.run(_)\n"},
		{"meow piped call", "kitty Handler { run: paw(int) int }\nmeow twice(x int) int { x * 2 }\nnyan h = Handler(twice)\nnyan v = 5 |=| h.run(_)\n"},
		{"meow generic record", "kitty Box[T] { run: paw(T) T }\nmeow twice(x int) int { x * 2 }\nnyan v = Box(twice).run(_)\n"},
		{"meow alias receiver", "kitty Handler { run: paw(int) int }\nbreed H = Handler\nmeow twice(x int) int { x * 2 }\nmeow use(h H) int {\n  nyan v = h.run(_)\n  v\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := effectErrs(t, tt.src)
			if !strings.Contains(got, refused) {
				t.Errorf("want an error containing %q, got:\n%s", refused, got)
			}
		})
	}
}

// A receiver whose type is not known (a type variable, an untyped parameter, a
// Go value) is not a record the program declares, so _ is not refused for it
// here. Its run-time check, which is what catches a record, is still there.
func TestOutParamIsAcceptedForAnUnknownReceiver(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"meow type variable", "meow f[T](c T) int {\n  nyan v = c.run(_)\n  v\n}\n"},
		// A value Go answers has a type nothing in the program declares.
		{"meow Go value member", "nab go \"encoding/json\"\npounce meow f(text string) landing[int, string] {\n  nyan cat = json.unmarshal(text, _)?\n  landed(cat.read(_))\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := effectErrs(t, tt.src); got != "" {
				t.Errorf("want no errors, got:\n%s", got)
			}
		})
	}
}

// The refusal of a record's function field says which field and which record
// it is, and the call gets exactly one error for it.
func TestOutParamRefusalForAFieldNamesItAndGivesOneError(t *testing.T) {
	const want = "_ marks a Go out-parameter, so it only goes in a call to a Go function: run is a field of Handler, not a Go function"
	tests := []struct {
		name string
		src  string
	}{
		{"meow", "kitty Handler { run: paw(int) int }\nmeow twice(x int) int { x * 2 }\nnyan h = Handler(twice)\nnyan v = h.run(_)\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := effectErrs(t, tt.src)
			lines := strings.Split(strings.TrimSpace(got), "\n")
			if len(lines) != 1 {
				t.Fatalf("want exactly one error, got %d:\n%s", len(lines), got)
			}
			if !strings.Contains(got, want) {
				t.Errorf("want an error containing %q, got:\n%s", want, got)
			}
		})
	}
}
