package checker_test

import (
	"strings"
	"testing"
)

// betray / assert_violates turn an error inside the block into their own
// assertion failure, so a may-fail call there is handled.
func TestBetrayHandlesAFailureInsideItsBlock(t *testing.T) {
	meow := "meow safe(s string) string | furball {\n  sniff (s == \"\") { bring hiss(\"empty\") }\n  bring s\n}\n" +
		"pounce meow helper() string {\n  betray(paw() { safe(\"\") })\n  bring \"ok\"\n}\n"
	if got := checkErrors(t, meow); got != "" {
		t.Errorf("meow: unexpected errors:\n%s", got)
	}
	wsk := "fn safe(s string) string | error {\n  if s == \"\" { return err(\"empty\") }\n  return s\n}\n" +
		"effect fn helper() string {\n  assert_violates(fn() { safe(\"\") })\n  return \"ok\"\n}\n"
	if got := wskErrs(t, wsk); got != "" {
		t.Errorf("whisker: unexpected errors:\n%s", got)
	}
	// Outside the block it is still unhandled.
	bad := "fn safe(s string) string | error {\n  if s == \"\" { return err(\"empty\") }\n  return s\n}\n" +
		"effect fn helper() string {\n  assert_violates(fn() { safe(\"\") })\n  return safe(\"x\")\n}\n"
	if got := wskErrs(t, bad); !strings.Contains(got, "it may fail") {
		t.Errorf("errors = %q, want the call outside the block refused", got)
	}
}
