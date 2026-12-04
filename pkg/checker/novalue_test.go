package checker_test

import (
	"strings"
	"testing"
)

const wskValidate = "fn validate(x int) error {\n  if x < 0 { fail(\"negative\") }\n}\n"

// A function whose result is `error` alone returns no value on success, so its
// call is no value to bind, pass on or compute with (#239).
func TestACallOfAFunctionThatReturnsNoValueIsNotAValue(t *testing.T) {
	rejected := map[string]string{
		"binding":               wskValidate + "fn f(x int) int | error {\n  v := validate(x)\n  return 1\n}\n",
		"binding at top":        wskValidate + "v := validate(1) catch 0\nw := validate(1)\n",
		"typed binding":         wskValidate + "fn f(x int) int | error {\n  v int := validate(x)\n  return 1\n}\n",
		"argument":              wskValidate + "fn f(x int) int | error {\n  print(validate(x))\n  return 1\n}\n",
		"operand":               wskValidate + "fn f(x int) int | error {\n  return validate(x) + 1\n}\n",
		"returned as a value":   wskValidate + "fn f(x int) int | error {\n  return validate(x)\n}\n",
		"piped in":              wskValidate + "fn f(x int) int | error {\n  validate(x) |> print\n  return 1\n}\n",
		"function type":         "fn f(g fn(int) error, x int) int | error {\n  v := g(x)\n  return 1\n}\n",
		"after a pipe, binding": wskValidate + "fn f(x int) int | error {\n  v := x |> validate\n  return 1\n}\n",
	}
	for name, src := range rejected {
		if got := wskErrs(t, src); !strings.Contains(got, "returns no value") {
			t.Errorf("%s: errors = %q, want one saying the function returns no value", name, got)
		}
	}
	accepted := map[string]string{
		"statement":       wskValidate + "fn f(x int) int | error {\n  validate(x)\n  return 1\n}\n",
		"handled":         wskValidate + "fn f(x int) int {\n  validate(x) catch err { print(err) }\n  return 1\n}\n",
		"with a fallback": wskValidate + "print(validate(1) catch \"bad\")\n",
		"forwarded":       wskValidate + "fn g(x int) error {\n  return validate(x)\n}\n",
		"at top":          wskValidate + "validate(1)\n",
	}
	for name, src := range accepted {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

func TestAMeowCallOfAFurballFunctionIsNotAValue(t *testing.T) {
	src := "meow validate(x int) furball {\n  sniff (x < 0) { hiss(\"negative\") }\n}\nmeow f(x int) int | furball {\n  nyan v = validate(x)\n  bring 1\n}\n"
	if got := checkErrors(t, src); !strings.Contains(got, "validate returns no value") {
		t.Errorf("errors = %q", got)
	}
}
