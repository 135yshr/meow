package verify_test

import "testing"

// A function that may fail, written anywhere in the file, does not stop a pure
// function beside it from being translated (#239).
func TestAFunctionThatMayFailBesideAPureOneDoesNotGetInTheWay(t *testing.T) {
	for name, src := range map[string]string{
		"whisker": `fn parse(s string) Result[int, string] {
  if s == "" { return Err("empty") }
  return Ok(1)
}
fn check(x int) Result[unit, string] {
  if x < 0 { return Err("negative") }
  return Ok(())
}
fn double(x int) int
  requires x > 0
  ensures result > x
{
  return x + x
}
`,
		"meow": `meow parse(s string) Result[int, string] {
  sniff (s == "") { bring Err("empty") }
  bring Ok(1)
}
meow check(x int) Result[unit, string] {
  sniff (x < 0) { bring Err("negative") }
  bring Ok(())
}
meow double(x int) int
  beg x > 0
  vow prey > x
{
  bring x + x
}
`,
	} {
		if _, err := translate(t, src, "double"); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
