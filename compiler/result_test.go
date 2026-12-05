package compiler_test

import (
	"strings"
	"testing"
)

const resultPrelude = `kitty ParseError {
  Empty
  BadDigit(ch: string)
}
meow parse(s string) int | furball {
  sniff (s == "") { hiss("empty") }
  bring 1
}
meow strict(s string) int | furball {
  sniff (s == "") { hiss(Empty) }
  sniff (s == "x") { hiss(BadDigit("x")) }
  bring 2
}
`

// A function that may fail runs the same compiled and interpreted: failure
// flows out of it, an error it returns fails it, and one that returns no value
// returns nothing on success (#239).
func TestAFunctionThatMayFailBehavesTheSameCompiledAndInterpreted(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		output  string
		failure string
	}{
		{"flows to the caller", "meow f(s string) int | furball {\n  bring parse(s)? + 1\n}\nnya(f(\"a\"))\nnya(f(\"\") ~> 0)\n", "2\n0\n", ""},
		{"flows out unhandled", "meow f(s string) int | furball {\n  bring parse(s)? + 1\n}\nnya(f(\"\"))\n", "", "prog.nyan:6:7: Hiss! empty"},
		{"a typed binding with a default", "nyan n int = parse(\"\") ~> 7\nnya(n)\n", "7\n", ""},
		{
			"an error got from gag is failed with when returned",
			"meow f(s string) int | furball {\n  nyan r = gag(paw() { parse(s) })\n  bring r\n}\nnya(f(\"a\"))\nnya(f(\"\") ~> 0)\nnya(is_furball(gag(paw() { f(\"\") })))\n",
			"1\n0\ntrue\n", "",
		},
		{
			"an error returned and not handled ends the program",
			"meow f(s string) int | furball {\n  nyan r = gag(paw() { parse(s) })\n  bring r\n}\nnya(f(\"\"))\nnya(\"after\")\n",
			"", "prog.nyan:6:7: Hiss! empty",
		},
		{
			"on the boxed path",
			"meow f(xs litter) int | furball {\n  nyan r = gag(paw() { parse(\"\") })\n  bring r\n}\nnya(f([1]) ~> 5)\nnya(f([1]) ~> err { 6 })\nnya(f([1]))\n",
			"5\n6\n", "prog.nyan:6:7: Hiss! empty",
		},
		{
			"a handler's error is returned by being failed with again",
			"meow f(s string) int | furball {\n  bring parse(s) ~> err { hiss(err) }\n}\nnya(f(\"a\"))\nnya(f(\"\") ~> 9)\n",
			"1\n9\n", "",
		},
		{
			"no value on success",
			"meow check(x int) furball {\n  sniff (x < 0) { hiss(\"negative\") }\n}\ncheck(1) ~> err { nya(\"bad\") }\ncheck(-1) ~> err { nya(\"bad\") }\nnya(is_furball(gag(paw() { check(-1) })))\n",
			"bad\ntrue\n", "",
		},
		{
			"no value, returning an error",
			"meow check(x int) furball {\n  nyan r = gag(paw() { parse(\"\") })\n  bring r\n}\ncheck(1) ~> err { nya(\"bad\") }\n",
			"bad\n", "",
		},
		{
			"one kind of error",
			"nya(strict(\"\") ~> err { peek(err) { Empty => \"empty\", BadDigit(c) => c, _ => \"other\" } })\n" +
				"nya(strict(\"x\") ~> err { peek(err) { Empty => \"empty\", BadDigit(c) => c, _ => \"other\" } })\n" +
				"nya(strict(\"a\"))\n",
			"empty\nx\n2\n", "",
		},
		{
			"converted to the one kind",
			"meow conv(s string) int | furball {\n  bring parse(s) ~> err { hiss(Empty) }\n}\nnya(conv(\"\") ~> err { peek(err) { Empty => \"converted\", _ => \"other\" } })\nnya(conv(\"a\"))\n",
			"converted\n1\n", "",
		},
		{
			"a plain value of a named type",
			"meow make() ParseError {\n  bring Empty\n}\nnya(peek(make()) { Empty => \"empty\", _ => \"other\" })\n",
			"empty\n", "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := resultPrelude + tt.body
			out, failure := runCompiled(t, src)
			iout, ifailure := runInterpreted(t, src)
			if out != iout || failure != ifailure {
				t.Errorf("compiled and interpreted disagree:\ncompiled:    %q %q\ninterpreted: %q %q", out, failure, iout, ifailure)
			}
			if out != tt.output {
				t.Errorf("output %q, want %q", out, tt.output)
			}
			if (failure == "") != (tt.failure == "") || (tt.failure != "" && !strings.Contains(failure, "Hiss! empty")) {
				t.Errorf("failure %q, want one like %q", failure, tt.failure)
			}
		})
	}
}
