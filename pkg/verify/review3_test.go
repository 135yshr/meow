package verify_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/verify"
)

// Beg clauses that call each other are refused, as vow clauses are.
func TestRequiresThatCallEachOtherAreRefused(t *testing.T) {
	for name, src := range map[string]string{
		"beg and beg": `meow a(n int) int
  beg b(n) > 0
{
  n
}
meow b(n int) int
  beg a(n) > 0
{
  n
}
meow f(n int) int
  vow prey == prey
{
  a(n)
}
`,
		"beg and vow": `meow a(n int) int
  beg b(n) > 0
{
  n
}
meow b(n int) int
  vow a(prey) > 0
{
  n
}
meow f(n int) int
  vow prey == prey
{
  a(n)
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
	v, err := translate(t, "meow f(result int) int\n  beg result != 0\n{\n  10 / result\n}\n", "f")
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
