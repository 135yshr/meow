package checker_test

import "testing"

// betray / assert_violates turn a defect inside the block into their own
// assertion failure; a Result inside it is an ordinary value.
func TestBetrayTakesAResultInsideItsBlock(t *testing.T) {
	meow := "meow safe(s string) Result[string, string] {\n  sniff (s == \"\") { bring Err(\"empty\") }\n  bring Ok(s)\n}\n" +
		"pounce meow helper() string {\n  betray(paw() { unwrap_or(safe(\"\"), \"x\") })\n  bring \"ok\"\n}\n"
	if got := checkErrors(t, meow); got != "" {
		t.Errorf("meow: unexpected errors:\n%s", got)
	}
}
