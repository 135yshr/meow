package linter

import "testing"

// The result forms (`?`, Ok, Err, match on a Result) raise no shadowing
// diagnostic, and a binding named err shadows nothing: err is not a builtin.
func TestTheResultFormsRaiseNoFalsePositivesInMeow(t *testing.T) {
	diags := lint(t, `meow parse(s string) Result[int, string] {
  sniff (s == "") { bring Err("empty") }
  bring Ok(1)
}
meow twice(s string) Result[int, string] {
  nyan n = parse(s)?
  bring Ok(n * 2)
}
meow safe(s string) int {
  bring unwrap_or(parse(s), 0)
}
meow handled(s string) int {
  bring peek(parse(s)) { Ok(n) => n, Err(err) => 0 }
}
nya(safe("1"), handled("2"))
`)
	if got := only(diags, "shadows-builtin"); len(got) > 0 {
		t.Errorf("unexpected diagnostics %v", got)
	}
}

func TestTheResultFormsRaiseNoFalsePositivesInWhisker(t *testing.T) {
	diags := lintWhisker(t, `fn parse(s string) Result[int, string] {
  if s == "" { return Err("empty") }
  return Ok(1)
}
fn twice(s string) Result[int, string] {
  n := parse(s)?
  return Ok(n * 2)
}
fn safe(s string) int { return unwrap_or(parse(s), 0) }
fn handled(s string) int { return match parse(s) { Ok(n) => n, Err(err) => 0 } }
print(safe("1"), handled("2"))
`)
	if got := only(diags, "shadows-builtin"); len(got) > 0 {
		t.Errorf("unexpected diagnostics %v", got)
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
