package compiler_test

import (
	"strings"
	"testing"
)

const resultPrelude = `kitty ParseError {
  Empty
  BadDigit(ch: string)
}
meow parse(s string) Result[int, string] {
  sniff (s == "") { bring Err("empty") }
  bring Ok(1)
}
meow strict(s string) Result[int, ParseError] {
  sniff (s == "") { bring Err(Empty) }
  sniff (s == "x") { bring Err(BadDigit("x")) }
  bring Ok(2)
}
meow show(e ParseError) string {
  bring peek(e) { Empty => "empty", BadDigit(c) => c }
}
`

// A function that may fail returns a Result, an ordinary value; ? hands an Err
// on and binds the rest of the block to an Ok. All of it runs the same
// compiled and interpreted.
func TestAFunctionThatMayFailBehavesTheSameCompiledAndInterpreted(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		output  string
		failure string
	}{
		{"flows to the caller", "meow f(s string) Result[int, string] {\n  bring Ok(parse(s)? + 1)\n}\nnya(unwrap_or(f(\"a\"), 0))\nnya(unwrap_or(f(\"\"), 0))\n", "2\n0\n", ""},
		{"flows out unhandled", "meow f(s string) Result[int, string] {\n  bring Ok(parse(s)? + 1)\n}\nnya(f(\"\")?)\n", "", "Hiss! empty"},
		{"a typed binding with a default", "nyan n int = unwrap_or(parse(\"\"), 7)\nnya(n)\n", "7\n", ""},
		{
			"the Result is a value until it is read",
			"meow f(s string) Result[int, string] {\n  nyan r = parse(s)\n  bring r\n}\nnya(f(\"a\"))\nnya(f(\"\"))\n",
			"Ok(1)\nErr(empty)\n", "",
		},
		{
			"an error of its own type",
			"nya(peek(strict(\"\")) { Ok(n) => \"ok\", Err(e) => show(e) })\n" +
				"nya(peek(strict(\"x\")) { Ok(n) => \"ok\", Err(e) => show(e) })\n" +
				"nya(peek(strict(\"a\")) { Ok(n) => \"ok\", Err(e) => show(e) })\n",
			"empty\nx\nok\n", "",
		},
		{
			"the error type is kept by ?",
			"meow g(s string) Result[int, ParseError] {\n  nyan n = strict(s)?\n  bring Ok(n + 1)\n}\nnya(peek(g(\"x\")) { Ok(n) => \"ok\", Err(e) => show(e) })\nnya(peek(g(\"a\")) { Ok(n) => to_string(n), Err(e) => show(e) })\n",
			"x\n3\n", "",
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
			if (failure == "") != (tt.failure == "") || (tt.failure != "" && !strings.Contains(failure, tt.failure)) {
				t.Errorf("failure %q, want one like %q", failure, tt.failure)
			}
		})
	}
}

// ? is a bind over the rest of the block, not a return: a self call after it is
// still a tail call and runs in constant stack.
func TestATailCallAfterATryStillRunsInConstantDepth(t *testing.T) {
	src := `meow step(n int) Result[int, string] {
  sniff (n < 0) { bring Err("negative") } scratch { bring Ok(n) }
}
meow count(n int, acc int) Result[int, string] {
  nyan m = step(n)?
  sniff (m == 0) { bring Ok(acc) } scratch { bring count(m - 1, acc + 1) }
}
nya(unwrap_or(count(3000000, 0), -1))
`
	out, failure := runCompiled(t, src)
	if failure != "" || out != "3000000\n" {
		t.Errorf("compiled: output %q failure %q", out, failure)
	}
}

// Several ? in one statement run left to right, and stop at the first Err.
func TestSeveralTriesRunLeftToRightAndStopAtTheFirstErr(t *testing.T) {
	src := `pounce meow half(n int) Result[int, string] {
  nya("half " + to_string(n))
  sniff (n % 2 != 0) { bring Err("odd " + to_string(n)) }
  bring Ok(n / 2)
}
pounce meow both(a int, b int) Result[int, string] {
  bring Ok(half(a)? + half(b)?)
}
nya(both(4, 8))
nya(both(3, 8))
nya(both(4, 7))
`
	want := "half 4\nhalf 8\nOk(6)\nhalf 3\nErr(odd 3)\nhalf 4\nhalf 7\nErr(odd 7)\n"
	out, failure := runCompiled(t, src)
	iout, ifailure := runInterpreted(t, src)
	if out != want || failure != "" || iout != want || ifailure != "" {
		t.Errorf("compiled %q %q, interpreted %q %q, want %q", out, failure, iout, ifailure, want)
	}
}
