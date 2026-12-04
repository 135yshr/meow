package verify_test

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/verify"
)

// A parameter the program calls __result is its own, not the returned value.
func TestAParameterCalledUnderscoreResultIsNotTheReturnedValue(t *testing.T) {
	v, err := translate(t, "pure fn f(__result int) int\n  requires __result == 1\n  ensures result == __result\n{\n  return 0\n}\n", "f")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script(v), "(assert (not (= result v___result)))") {
		t.Errorf("the ensures should compare result with the parameter:\n%s", script(v))
	}
}

// A return nested in a branch takes its path away from what follows, also when
// an if without a return comes before it in the same branch.
func TestANestedReturnKeepsItsPathFromTheContinuation(t *testing.T) {
	for name, src := range map[string]string{
		"return alone": `pure fn f(x int) int
  ensures result == 0
{
  if x == 0 {
    if x == 0 { return 0 }
  }
  return 0 / x
}
`,
		"after an if without a return": `pure fn f(x int) int
  ensures result == 0
{
  if x == 0 {
    if x == 0 { let y = 1 }
    if x == 0 { return 0 }
  }
  return 0 / x
}
`,
	} {
		t.Run(name, func(t *testing.T) { checkDivisorHolds(t, src) })
	}
}

func checkDivisorHolds(t *testing.T, src string) {
	t.Helper()
	v, err := translate(t, src, "f")
	if err != nil {
		t.Fatal(err)
	}
	z3, lerr := exec.LookPath("z3")
	for _, o := range v.Obligations {
		if o.Kind != "divisor" {
			continue
		}
		if lerr != nil {
			if !strings.Contains(o.Script, "(not (= x (_ bv0 64)))") {
				t.Errorf("the division's path should exclude x == 0:\n%s", o.Script)
			}
			return
		}
		cmd := exec.Command(z3, "-in")
		cmd.Stdin = strings.NewReader(o.Script)
		out, _ := cmd.CombinedOutput()
		if strings.TrimSpace(string(out)) != "unsat" {
			t.Errorf("x = 0 returns before the division, so the divisor obligation holds; z3 says %s\n%s", out, o.Script)
		}
		return
	}
	t.Error("no divisor obligation")
}

// -(-128) is 128 at run time, which an int8 cannot hold.
func TestANegatedPatternThatIsNotALiteralIsRefused(t *testing.T) {
	_, err := translate(t, "pure fn f(x int8) int\n  ensures result == 1\n{\n  return match x {\n    -(-128) => 1,\n    _ => 0\n  }\n}\n", "f")
	if _, ok := errors.AsType[*verify.Unsupported](err); !ok {
		t.Errorf("want a refusal, got %v", err)
	}
}
