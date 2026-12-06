package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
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
		name    string
		dialect *dialect.Dialect
		src     string
	}{
		{"meow record field", dialect.Meow, "kitty Handler { run: paw(int) int }\nmeow twice(x int) int { x * 2 }\nnyan h = Handler(twice)\nnyan v = h.run(_)\n"},
		{"whisker record field", dialect.Whisker, "type Handler struct { run fn(Int) Int }\nfn twice(x Int) Int { x * 2 }\neffect fn use() Int {\n  h := Handler(twice)\n  v := h.run(_)\n  v\n}\n"},
		{"meow sum variant", dialect.Meow, "kitty Job { Quick(run: paw(int) int), Slow(run: paw(int) int, delay: int) }\nmeow twice(x int) int { x * 2 }\nnyan j = Quick(twice)\nnyan v = j.run(_)\n"},
		{"whisker sum variant", dialect.Whisker, "type Job struct {\n  Quick(run fn(Int) Int)\n  Slow(run fn(Int) Int, delay Int)\n}\nfn twice(x Int) Int { x * 2 }\neffect fn use() Int {\n  j := Quick(twice)\n  v := j.run(_)\n  v\n}\n"},
		{"meow non-function field", dialect.Meow, "kitty Cat { name: string }\nnyan c = Cat(\"tama\")\nnyan v = c.name(_)\n"},
		{"whisker non-function field", dialect.Whisker, "type Cat struct { name String }\neffect fn use() String {\n  c := Cat(\"tama\")\n  v := c.name(_)\n  v\n}\n"},
		{"meow nested receiver", dialect.Meow, "kitty Handler { run: paw(int) int }\nkitty Wrap { h: Handler }\nmeow twice(x int) int { x * 2 }\nnyan w = Wrap(Handler(twice))\nnyan v = w.h.run(_)\n"},
		{"whisker nested receiver", dialect.Whisker, "type Handler struct { run fn(Int) Int }\ntype Wrap struct { h Handler }\nfn twice(x Int) Int { x * 2 }\neffect fn use() Int {\n  w := Wrap(Handler(twice))\n  v := w.h.run(_)\n  v\n}\n"},
		{"meow piped call", dialect.Meow, "kitty Handler { run: paw(int) int }\nmeow twice(x int) int { x * 2 }\nnyan h = Handler(twice)\nnyan v = 5 |=| h.run(_)\n"},
		{"meow generic record", dialect.Meow, "kitty Box[T] { run: paw(T) T }\nmeow twice(x int) int { x * 2 }\nnyan v = Box(twice).run(_)\n"},
		{"meow alias receiver", dialect.Meow, "kitty Handler { run: paw(int) int }\nbreed H = Handler\nmeow twice(x int) int { x * 2 }\nmeow use(h H) int {\n  nyan v = h.run(_)\n  v\n}\n"},
		{"whisker alias receiver", dialect.Whisker, "type Handler struct { run fn(Int) Int }\ntype H = Handler\nfn twice(x Int) Int { x * 2 }\neffect fn use(h H) Int {\n  v := h.run(_)\n  v\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := effectErrs(t, tt.dialect, tt.src)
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
		name    string
		dialect *dialect.Dialect
		src     string
	}{
		{"meow type variable", dialect.Meow, "meow f[T](c T) int {\n  nyan v = c.run(_)\n  v\n}\n"},
		{"whisker type variable", dialect.Whisker, "effect fn f[T](c T) Int {\n  v := c.run(_)\n  v\n}\n"},
		// A value Go answers has a type nothing in the program declares.
		{"meow Go value member", dialect.Meow, "nab go \"encoding/json\"\npounce meow f(text string) landing[int, string] {\n  nyan cat = json.unmarshal(text, _)?\n  landed(cat.read(_))\n}\n"},
		{"whisker Go value member", dialect.Whisker, "import go \"encoding/json\"\neffect fn f(text String) Result[Int, String] {\n  cat := json.unmarshal(text, _)?\n  Ok(cat.read(_))\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := effectErrs(t, tt.dialect, tt.src); got != "" {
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
		name    string
		dialect *dialect.Dialect
		src     string
	}{
		{"meow", dialect.Meow, "kitty Handler { run: paw(int) int }\nmeow twice(x int) int { x * 2 }\nnyan h = Handler(twice)\nnyan v = h.run(_)\n"},
		{"whisker", dialect.Whisker, "type Handler struct { run fn(Int) Int }\nfn twice(x Int) Int { x * 2 }\neffect fn use() Int {\n  h := Handler(twice)\n  v := h.run(_)\n  v\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := effectErrs(t, tt.dialect, tt.src)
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
