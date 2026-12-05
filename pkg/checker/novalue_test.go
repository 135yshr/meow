package checker_test

import (
	"strings"
	"testing"
)

const wskValidate = "effect fn validate(x int) error {\n  if x < 0 { return err(\"negative\") }\n}\n"

// A function whose result is `error` alone returns no value on success: its
// call is a result that holds nothing, and once ? or catch has handled it there
// is no value left to bind, pass on or compute with (#239, #254).
func TestWhatIsLeftOfANoValueCallIsNotAValue(t *testing.T) {
	rejected := map[string]string{
		"binding":               wskValidate + "effect fn f(x int) int | error {\n  v := validate(x)?\n  return 1\n}\n",
		"binding with a catch":  wskValidate + "v := validate(1) catch 0\n",
		"typed binding":         wskValidate + "effect fn f(x int) int | error {\n  v int := validate(x)?\n  return 1\n}\n",
		"argument":              wskValidate + "effect fn f(x int) int | error {\n  print(validate(x)?)\n  return 1\n}\n",
		"operand":               wskValidate + "effect fn f(x int) int | error {\n  return validate(x)? + 1\n}\n",
		"returned as a value":   wskValidate + "effect fn f(x int) int | error {\n  return validate(x)?\n}\n",
		"piped in":              wskValidate + "effect fn f(x int) int | error {\n  validate(x)? |> print\n  return 1\n}\n",
		"function type":         "effect fn f(g fn(int) error, x int) int | error {\n  v := g(x)?\n  return 1\n}\n",
		"after a pipe, binding": wskValidate + "effect fn f(x int) int | error {\n  v := (x |> validate)?\n  return 1\n}\n",
		"a list":                wskValidate + "xs := [validate(1)?]\n",
		"a basket":              wskValidate + "d := {\"a\": validate(1)?}\n",
	}
	for name, src := range rejected {
		if got := wskErrs(t, src); !strings.Contains(got, "returns no value") {
			t.Errorf("%s: errors = %q, want one saying the function returns no value", name, got)
		}
	}
	accepted := map[string]string{
		"statement":       wskValidate + "effect fn f(x int) int | error {\n  validate(x)?\n  return 1\n}\n",
		"handled":         wskValidate + "effect fn f(x int) int {\n  validate(x) catch err { print(err) }\n  return 1\n}\n",
		"with a fallback": wskValidate + "validate(1) catch \"bad\"\n",
		"forwarded":       wskValidate + "effect fn g(x int) error {\n  return validate(x)\n}\n",
		"at top":          wskValidate + "validate(1)?\n",
		"bound":           wskValidate + "r := validate(1)\nr?\n",
		"listed":          wskValidate + "xs := [validate(1), validate(2)]\nprint(xs)\n",
	}
	for name, src := range accepted {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

func TestAMeowNoValueCallLeavesNoValueOnceHandled(t *testing.T) {
	src := "pounce meow validate(x int) furball {\n  sniff (x < 0) { bring hiss(\"negative\") }\n}\npounce meow f(x int) int | furball {\n  nyan v = validate(x)?\n  bring 1\n}\n"
	if got := checkErrors(t, src); !strings.Contains(got, "validate returns no value") {
		t.Errorf("errors = %q", got)
	}
}
