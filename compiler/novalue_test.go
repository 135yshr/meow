package compiler_test

import "testing"

const noValuePrelude = `meow validate(x int) Result[unit, string] {
  sniff (x < 0) { bring Err("negative") }
  bring Ok(())
}
`

// A function that gives no value on success returns Result[unit, E]: its call
// behaves the same compiled and interpreted wherever it can stand (#239).
func TestANoValueCallBehavesTheSameCompiledAndInterpreted(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		output string
	}{
		{
			"as a statement",
			"meow f(x int) Result[int, string] {\n  validate(x)?\n  bring Ok(1)\n}\nnya(unwrap_or(f(1), 0))\nnya(unwrap_or(f(-1), 9))\n",
			"1\n9\n",
		},
		{
			"returned from a function",
			"meow g(x int) Result[unit, string] {\n  bring validate(x)\n}\nnya(peek(g(1)) { Ok(_) => \"ok\", Err(_) => \"bad\" })\nnya(peek(g(-1)) { Ok(_) => \"ok\", Err(_) => \"bad\" })\n",
			"ok\nbad\n",
		},
		{
			"handled with an arm",
			"pounce meow h(x int) string {\n  peek(validate(x)) { Ok(_) => (), Err(_) => nya(\"bad\") }\n  bring \"done\"\n}\nnya(h(1))\nnya(h(-1))\n",
			"done\nbad\ndone\n",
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
