package verify_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/verify"
)

// Requires clauses that call each other are refused, as ensures clauses are.
func TestRequiresThatCallEachOtherAreRefused(t *testing.T) {
	for name, src := range map[string]string{
		"requires and requires": `pure fn a(n int) int
  requires b(n) > 0
{
  return n
}
pure fn b(n int) int
  requires a(n) > 0
{
  return n
}
pure fn f(n int) int
  ensures result == result
{
  return a(n)
}
`,
		"requires and ensures": `pure fn a(n int) int
  requires b(n) > 0
{
  return n
}
pure fn b(n int) int
  ensures a(result) > 0
{
  return n
}
pure fn f(n int) int
  ensures result == result
{
  return a(n)
}
`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := translate(t, src, "f")
			var u *verify.Unsupported
			if !errors.As(err, &u) || !strings.Contains(u.Reason, "depends on itself") {
				t.Errorf("want a refusal, got %v", err)
			}
		})
	}
}

// A parameter called result does not share the returned value's symbol.
func TestAParameterCalledResultGetsItsOwnSymbol(t *testing.T) {
	v, err := translate(t, "pure fn f(result int) int\n  requires result != 0\n{\n  return 10 / result\n}\n", "f")
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range v.Obligations {
		if strings.Count(o.Script, "(declare-const result ") > 0 {
			t.Errorf("the parameter took the returned value's symbol:\n%s", o.Script)
		}
	}
	if v.Params[0].Name != "result" || v.Params[0].Sym == "result" {
		t.Errorf("params: %+v", v.Params)
	}
}
