package linter

import "testing"

// The result forms (`?`, Ok, Err, match on a Result) raise no shadowing
// diagnostic, and a binding named err shadows nothing: err is not a builtin.
func TestTheResultFormsRaiseNoFalsePositivesInMeow(t *testing.T) {
	diags := lint(t, `meow parse(s string) landing[int, string] {
  sniff (s == "") { tumbled("empty") } scratch { landed(1) }
}
meow twice(s string) landing[int, string] {
  nyan n = parse(s)?
  landed(n * 2)
}
meow safe(s string) int {
  settle(parse(s), 0)
}
meow handled(s string) int {
  peek(parse(s)) { landed(n) => n, tumbled(err) => 0 }
}
nya(safe("1"), handled("2"))
`)
	if got := only(diags, "shadows-builtin"); len(got) > 0 {
		t.Errorf("unexpected diagnostics %v", got)
	}
}

func TestTheResultFormsRaiseNoFalsePositivesInWhisker(t *testing.T) {
	diags := lintWhisker(t, `fn parse(s String) Result[Int, String] {
  if s == "" { Err("empty") } else { Ok(1) }
}
fn twice(s String) Result[Int, String] {
  n := parse(s)?
  Ok(n * 2)
}
fn safe(s String) Int { unwrapOr(parse(s), 0) }
fn handled(s String) Int { match parse(s) { Ok(n) => n, Err(err) => 0 } }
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
