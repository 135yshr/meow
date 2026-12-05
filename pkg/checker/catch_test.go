package checker_test

import (
	"strings"
	"testing"
)

func firstError(t *testing.T, src string) string {
	t.Helper()
	_, errs := check(t, src)
	if len(errs) == 0 {
		t.Fatalf("%q: accepted, want an error", src)
	}
	return errs[0].Message
}

// A function written where the default value goes used to be the handler. It
// is refused now, with the new spelling named (#238).
func TestTheOldHandlerFormPointsAtTheNewOne(t *testing.T) {
	got := firstError(t, "nyan x = hiss(\"boom\") ~> paw(err) { 0 }")
	if !strings.Contains(got, "x ~> err { ... }") {
		t.Errorf("says %q, want it to name x ~> err { ... }", got)
	}
}

func TestAHandlerAndADefaultValueAreAccepted(t *testing.T) {
	for _, src := range []string{
		"nyan x = hiss(\"boom\") ~> 0",
		"nyan x = hiss(\"boom\") ~> err { 0 }",
		"nyan x = hiss(\"boom\") ~> err {\n  nyan n = 2\n  n * 2\n}",
		// A function is a value after ~>.
		"meow f(e furball) int { bring 0 }\nnyan x = hiss(\"boom\") ~> f",
		// A lambda inside a handler has a bring of its own.
		"nyan x = hiss(\"boom\") ~> err {\n  nyan g = paw() { bring 5 }\n  g()\n}",
	} {
		if _, errs := check(t, src); len(errs) > 0 {
			t.Errorf("%q: %v", src, errs)
		}
	}
}

func TestAHandlerRefusesBring(t *testing.T) {
	for src, want := range map[string]string{
		"meow f() int {\n  bring hiss(\"x\") ~> err {\n    bring 1\n  }\n}":         "bring",
		"nyan x = hiss(\"x\") ~> err {\n  sniff (yarn) {\n    bring 2\n  }\n  3\n}": "bring",
	} {
		got := firstError(t, src)
		if !strings.Contains(got, want) || !strings.Contains(got, "x ~> err { ... }") {
			t.Errorf("%q: says %q, want %s refused in the handler", src, got, want)
		}
	}
}
