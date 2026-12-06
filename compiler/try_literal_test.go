package compiler_test

import (
	"strings"
	"testing"
)

const tryPrelude = `meow bad() landing[int, string] {
  bring tumbled("boom")
}
`

// x? hands the Err on where it is, even inside a list or a basket; compiled and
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
			"pounce meow lst() landing[litter, string] {\n  nyan xs = [bad()?, 1]\n  nya(\"not reached\")\n  bring landed(xs)\n}\nnya(settle(lst(), [0]))\nnya(\"after\")\n",
			"[0]\nafter\n", false,
		},
		{
			"a basket in a function",
			"pounce meow mk() landing[basket, string] {\n  nyan d = {\"a\": bad()?}\n  nya(\"not reached\")\n  bring landed(d)\n}\nnya(len(settle(mk(), {})))\nnya(\"after\")\n",
			"0\nafter\n", false,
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
			"a list of values still works",
			"meow ok() landing[litter, string] {\n  bring landed([parse_ok()?, 2])\n}\nmeow parse_ok() landing[int, string] {\n  bring landed(1)\n}\nnya(ok())\n",
			"landed([1, 2])\n", false,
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
