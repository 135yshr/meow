package linter

import "testing"

// The result-type forms (`?`, `catch`, `return err(...)`, `bring hiss(...)`)
// and the names the language dropped (gag, is_furball; Whisker's fail, try,
// is_error) raise none of the rules that were written around the old forms
// (#258).
func TestTheResultFormsRaiseNoFalsePositivesInMeow(t *testing.T) {
	diags := lint(t, `meow parse(s string) int | error {
  sniff (s == "") { bring hiss("empty") }
  bring 1
}
meow twice(s string) int | error {
  nyan n = parse(s)?
  bring n * 2
}
meow safe(s string) int {
  bring parse(s) ~> 0
}
meow handled(s string) int {
  bring parse(s) ~> err { 0 }
}
nya(safe("1"), handled("2"))
`)
	for _, rule := range []string{"catch-contract", "catch-function", "shadows-builtin"} {
		if got := only(diags, rule); len(got) > 0 {
			t.Errorf("%s: unexpected diagnostics %v", rule, got)
		}
	}
}

func TestTheResultFormsRaiseNoFalsePositivesInWhisker(t *testing.T) {
	diags := lintWhisker(t, `fn parse(s string) int | error {
  if s == "" { return err("empty") }
  return 1
}
fn twice(s string) int | error {
  n := parse(s)?
  return n * 2
}
fn safe(s string) int { return parse(s) catch 0 }
fn handled(s string) int { return parse(s) catch e { 0 } }
print(safe("1"), handled("2"))
`)
	for _, rule := range []string{"catch-contract", "catch-function", "shadows-builtin"} {
		if got := only(diags, rule); len(got) > 0 {
			t.Errorf("%s: unexpected diagnostics %v", rule, got)
		}
	}
}

// A name the language dropped is free to be bound: a binding called `try` or
// `gag` shadows nothing.
func TestADroppedBuiltinNameShadowsNothing(t *testing.T) {
	if got := only(lint(t, "nyan gag = 1\nnya(gag)\n"), "shadows-builtin"); len(got) > 0 {
		t.Errorf("meow gag: %v", got)
	}
	if got := only(lintWhisker(t, "try := 1\nprint(try)\n"), "shadows-builtin"); len(got) > 0 {
		t.Errorf("whisker try: %v", got)
	}
}
