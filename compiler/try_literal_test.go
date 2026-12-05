package compiler_test

import (
	"strings"
	"testing"
)

const tryPrelude = `meow bad() int | furball {
  bring hiss("boom")
}
`

// x? raises the failure where it is, even inside a list or a basket, where the
// check a statement makes would only see the container; compiled and
// interpreted programs agree (#254).
func TestQuestionInsideALiteralFailsAtOnce(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		output  string
		failure bool
	}{
		{
			"a list in a function",
			"pounce meow lst() litter | furball {\n  nyan xs = [bad()?, 1]\n  nya(\"not reached\")\n  bring xs\n}\nnya(lst() ~> err { \"caught\" })\nnya(\"after\")\n",
			"caught\nafter\n", false,
		},
		{
			"a basket in a function",
			"pounce meow mk() basket | furball {\n  nyan d = {\"a\": bad()?}\n  nya(\"not reached\")\n  bring d\n}\nnya(mk() ~> err { \"caught\" })\nnya(\"after\")\n",
			"caught\nafter\n", false,
		},
		{
			"a list at the top level ends the program",
			"nya(\"before\")\nnyan xs = [bad()?, 1]\nnya(\"not reached\")\n",
			"before\n", true,
		},
		{
			"a basket at the top level ends the program",
			"nya(\"before\")\nnyan d = {\"a\": bad()?}\nnya(\"not reached\")\n",
			"before\n", true,
		},
		{
			"a ? after a pipe stage is for the pipe",
			"meow safe(x int) int | furball {\n  sniff (x < 0) { bring hiss(\"neg\") }\n  bring x\n}\nmeow k(x int) int | furball {\n  bring x |=| safe?\n}\nnya(k(3))\nnya(k(-1) ~> 0)\n",
			"3\n0\n", false,
		},
		{
			"a list of values still works",
			"meow ok() litter | furball {\n  bring [parse_ok()?, 2]\n}\nmeow parse_ok() int | furball {\n  bring 1\n}\nnya(ok())\n",
			"[1, 2]\n", false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := tryPrelude + tt.body
			out, failure := runCompiled(t, src)
			iout, ifailure := runInterpreted(t, src)
			if out != iout || (failure == "") != (ifailure == "") {
				t.Errorf("compiled and interpreted disagree:\ncompiled:    %q %q\ninterpreted: %q %q", out, failure, iout, ifailure)
			}
			if out != tt.output {
				t.Errorf("output %q, want %q", out, tt.output)
			}
			if tt.failure && !strings.Contains(failure, "Hiss! boom") {
				t.Errorf("failure %q, want the boom", failure)
			}
			if !tt.failure && failure != "" {
				t.Errorf("unexpected failure %q", failure)
			}
		})
	}
}
