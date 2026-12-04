package interpreter

import (
	"strings"
	"testing"
)

// `x ~> err { ... }` runs the block with the error when x fails, and not
// otherwise; `x ~> value` is the value as it stands (#238).
func TestCatchHandlerAndDefaultValue(t *testing.T) {
	for src, want := range map[string]string{
		"nya(hiss(\"boom\") ~> 0)":                                  "0",
		"nya(7 ~> 0)":                                               "7",
		"nya(hiss(\"boom\") ~> err { 42 })":                         "42",
		"nya(7 ~> err { nya(\"never\") })":                          "7",
		"nya(hiss(\"boom\") ~> err { \"got: \" + to_string(err) })": "got: Hiss! boom",
		"nya(hiss(\"boom\") ~> err {\n  nyan n = 4\n  n * 2\n})":    "8",
		"nya(1 / 0 |=| to_string() ~> \"failed\")":                  "failed",
	} {
		if got := strings.TrimSpace(runMeow(t, src)); got != want {
			t.Errorf("%q printed %q, want %q", src, got, want)
		}
	}
}

// A function after ~> is returned as it is, and never called.
func TestCatchReturnsAFunctionValueWithoutCallingIt(t *testing.T) {
	src := `meow handler(e furball) int {
  nya("called")
  bring 1
}
nyan h = hiss("boom") ~> handler
nya(h)
`
	got := strings.TrimSpace(runMeow(t, src))
	if got != "<meow handler>" {
		t.Errorf("printed %q, want the function itself and no \"called\"", got)
	}
}
