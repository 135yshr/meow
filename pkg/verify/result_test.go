package verify_test

import "testing"

// A function that may fail, written anywhere in the file, does not stop a pure
// function beside it from being translated (#239).
func TestAFunctionThatMayFailBesideAPureOneDoesNotGetInTheWay(t *testing.T) {
	for name, src := range map[string]string{
		"whisker": `fn parse(s String) Result[Int, String] {
  if s == "" { Err("empty") } else { Ok(1) }
}
fn check(x Int) Result[Unit, String] {
  if x < 0 { Err("negative") } else { Ok(()) }
}
fn double(x Int) Int
  requires x > 0
  ensures result > x
{
  x + x
}
`,
		"meow": `meow parse(s string) landing[int, string] {
  sniff (s == "") { tumbled("empty") } scratch { landed(1) }
}
meow check(x int) landing[unit, string] {
  sniff (x < 0) { tumbled("negative") } scratch { landed(()) }
}
meow double(x int) int
  beg x > 0
  vow prey > x
{
  x + x
}
`,
	} {
		if _, err := translate(t, src, "double"); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
