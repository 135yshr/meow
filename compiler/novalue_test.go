package compiler_test

import "testing"

const noValuePrelude = `meow validate(x int) furball {
  sniff (x < 0) { bring hiss("negative") }
}
`

// Every place a call of a function that returns `error` alone can stand, and a
// binding whose value fails, behave the same compiled and interpreted (#239):
// a failure is a value, handled where it is written.
func TestANoValueCallBehavesTheSameCompiledAndInterpreted(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		output string
	}{
		{
			"as a statement",
			"meow f(x int) int | furball {\n  validate(x)?\n  bring 1\n}\nnya(f(1))\nnya(f(-1) ~> 9)\n",
			"1\n9\n",
		},
		{
			"returned from a function with no value",
			"meow g(x int) furball {\n  bring validate(x)\n}\ng(1) ~> err { nya(\"bad\") }\ng(-1) ~> err { nya(\"bad\") }\n",
			"bad\n",
		},
		{
			"with a fallback, as an argument",
			"pounce meow h(x int) string {\n  validate(x) ~> err { nya(\"bad\") }\n  bring \"done\"\n}\nnya(h(1))\nnya(h(-1))\n",
			"done\nbad\ndone\n",
		},
		{
			"a statement in a function that cannot fail goes on handled",
			"pounce meow k(x int) int {\n  validate(x) ~> err { nya(\"handled\") }\n  bring 1\n}\nnya(k(-1))\n",
			"handled\n1\n",
		},
		{
			"a binding whose value fails, in a function that may fail",
			"meow pos(x int) int | furball {\n  sniff (x < 0) { bring hiss(\"negative\") }\n  bring x\n}\nmeow m(x int) int | furball {\n  nyan v = pos(x) ~> err { err }\n  bring v\n}\nnya(m(4) ~> -9)\nnya(m(-5) ~> -9)\n",
			"4\n-9\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := noValuePrelude + tt.body
			out, failure := runCompiled(t, src)
			iout, ifailure := runInterpreted(t, src)
			if out != iout || failure != ifailure {
				t.Errorf("compiled and interpreted disagree:\ncompiled:    %q %q\ninterpreted: %q %q", out, failure, iout, ifailure)
			}
			if out != tt.output || failure != "" {
				t.Errorf("output %q failure %q, want %q", out, failure, tt.output)
			}
		})
	}
}
