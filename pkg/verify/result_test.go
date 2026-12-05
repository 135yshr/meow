package verify_test

import "testing"

// A function that may fail, written anywhere in the file, does not stop a pure
// function beside it from being translated (#239).
func TestAFunctionThatMayFailBesideAPureOneDoesNotGetInTheWay(t *testing.T) {
	for name, src := range map[string]string{
		"whisker": `fn parse(s string) int | error {
  if s == "" { return err("empty") }
  return 1
}
fn check(x int) error {
  if x < 0 { return err("negative") }
}
pure fn double(x int) int
  requires x > 0
  ensures result > x
{
  return x + x
}
`,
		"meow": `meow parse(s string) int | furball {
  sniff (s == "") { bring hiss("empty") }
  bring 1
}
meow check(x int) furball {
  sniff (x < 0) { bring hiss("negative") }
}
trill meow double(x int) int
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
