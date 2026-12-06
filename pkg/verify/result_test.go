package verify_test

import "testing"

// A function that may fail, written anywhere in the file, does not stop a pure
// function beside it from being translated (#239).
func TestAFunctionThatMayFailBesideAPureOneDoesNotGetInTheWay(t *testing.T) {
	for name, src := range map[string]string{
		"whisker": `fn parse(s String) Result[Int, String] {
  if s == "" { return Err("empty") }
  return Ok(1)
}
fn check(x Int) Result[Unit, String] {
  if x < 0 { return Err("negative") }
  return Ok(())
}
fn double(x Int) Int
  requires x > 0
  ensures result > x
{
  return x + x
}
`,
		"meow": `meow parse(s string) landing[int, string] {
  sniff (s == "") { bring tumbled("empty") }
  bring landed(1)
}
meow check(x int) landing[unit, string] {
  sniff (x < 0) { bring tumbled("negative") }
  bring landed(())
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
