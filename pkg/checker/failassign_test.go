package checker_test

import (
	"strings"
	"testing"
)

const wskParse = "fn parse(s string) int | error {\n  if s == \"\" { fail(\"empty\") }\n  return 1\n}\n"

// A function that may fail is assignable only to a function type, or an
// interface method, that says it may fail (#239).
func TestAMayFailFunctionIsAssignableOnlyWhereFailureIsDeclared(t *testing.T) {
	rejected := map[string]string{
		"argument": wskParse + "fn apply(f fn(string) int, s string) int { return f(s) }\nprint(apply(parse, \"\"))\n",
		"binding":  wskParse + "f fn(string) int := parse\nprint(f(\"\"))\n",
		"return":   wskParse + "fn pick() fn(string) int { return parse }\nprint(pick()(\"\"))\n",
		"field":    wskParse + "type Holder struct { f fn(string) int }\nh := Holder(parse)\nprint(h.f(\"\"))\n",
		"interface": "type Showable interface { show() string }\ntype Cat struct { n int }\n" +
			"fn (c Cat) show() string | error {\n  if c.n == 0 { fail(\"x\") }\n  return \"cat\"\n}\n" +
			"fn viaTrick(s Showable) string { return s.show() }\nprint(viaTrick(Cat(0)))\n",
		"strict into other kind": wskKinds + "type IOError struct { Gone }\n" +
			"fn p(s string) int | ParseError { fail(Empty) }\nf fn(string) int | IOError := p\n",
		"error into strict": wskKinds + wskParse + "f fn(string) int | ParseError := parse\n",
	}
	for name, src := range rejected {
		got := wskErrs(t, src)
		if !strings.Contains(got, "may fail") {
			t.Errorf("%s: errors = %q, want one saying the function may fail", name, got)
		}
	}
	accepted := map[string]string{
		"may-fail to may-fail":    wskParse + "fn apply(f fn(string) int | error, s string) int | error { return f(s) }\nprint(apply(parse, \"a\"))\n",
		"cannot fail to may-fail": "fn one(s string) int { return 1 }\nf fn(string) int | error := one\nprint(f(\"\") catch 0)\n",
		"untyped function":        "fn p(s string) { fail(\"x\") }\nf fn(string) int := p\nprint(f(\"\"))\n",
		"lambda":                  "f fn(string) int := fn(s) { 1 }\nprint(f(\"\"))\n",
		"strict to error":         wskKinds + "fn p(s string) int | ParseError { fail(Empty) }\nf fn(string) int | error := p\nprint(f(\"\") catch 0)\n",
		"strict to same":          wskKinds + "fn p(s string) int | ParseError { fail(Empty) }\nf fn(string) int | ParseError := p\nprint(f(\"\") catch 0)\n",
	}
	for name, src := range accepted {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

func TestAMayFailFunctionNotAssignableMessageNamesTheFixInBothVoices(t *testing.T) {
	got := wskErrs(t, wskParse+"fn apply(f fn(string) int, s string) int { return f(s) }\nprint(apply(parse, \"\"))\n")
	if !strings.Contains(got, "fn(string) int | error") {
		t.Errorf("whisker: %q does not name the fix", got)
	}
	got = checkErrors(t, "meow parse(s string) int | furball {\n  sniff (s == \"\") { hiss(\"e\") }\n  bring 1\n}\n"+
		"meow apply(f paw(string) int, s string) int { bring f(s) }\nnya(apply(parse, \"\"))\n")
	if !strings.Contains(got, "paw(string) int | furball") {
		t.Errorf("meow: %q does not name the fix", got)
	}
}
