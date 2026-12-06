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
