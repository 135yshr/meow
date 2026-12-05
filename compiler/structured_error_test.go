package compiler_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

const structuredErrorPrelude = `kitty ParseError {
  Empty
  BadDigit(ch: string)
}
kitty ParseFailed {
  line: int
  col: int
}
`

// A program that fails with a value of its own type reads, handled or not, the
// same on the compiled path and on the playground's interpreter (#237).
func TestAStructuredErrorBehavesTheSameCompiledAndInterpreted(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		output  string
		failure string
	}{
		{
			"handled and taken apart",
			"nya(hiss(BadDigit(\"x\")) ~> err { peek(err) { BadDigit(c) => c, _ => \"?\" } })\n",
			"x\n",
			"",
		},
		{
			"a struct, and its fields",
			"nya(hiss(ParseFailed(3, 7)) ~> err { peek(err) { ParseFailed(l, c) => l * 10 + c, _ => 0 } })\n",
			"37\n",
			"",
		},
		{
			"a message falls to the last arm",
			"nya(hiss(\"words\") ~> err { peek(err) { Empty => \"e\", _ => \"other\" } })\n",
			"other\n",
			"",
		},
		{
			"a runtime error matches no arm of the program's",
			"nya(to_string(1 / 0) ~> err { peek(err) { Empty => \"e\", BadDigit(c) => c, _ => \"runtime\" } })\n",
			"runtime\n",
			"",
		},
		{
			"printed",
			"nya(hiss(BadDigit(\"x\")) ~> err { nya(err)\n\"done\" })\n",
			"Hiss! BadDigit(\"x\")\ndone\n",
			"",
		},
		{
			"not handled by anyone",
			"nya(\"start\")\nhiss(BadDigit(\"x\"))?\n",
			"start\n",
			"prog.nyan:10:20: Hiss! BadDigit(\"x\")",
		},
		{
			"not handled, from a typed function",
			"meow f() int | furball {\n  bring hiss(ParseFailed(1, 2))\n}\nnya(f())\n",
			"",
			"prog.nyan:10:3: Hiss! ParseFailed{line: 1, col: 2}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := structuredErrorPrelude + tt.body
			out, failure := runCompiled(t, src)
			if out != tt.output || failure != tt.failure {
				t.Errorf("compiled: output %q failure %q, want %q and %q", out, failure, tt.output, tt.failure)
			}
			out, failure = runInterpreted(t, src)
			if out != tt.output || failure != tt.failure {
				t.Errorf("interpreted: output %q failure %q, want %q and %q", out, failure, tt.output, tt.failure)
			}
		})
	}
}

// An error nobody handles prints the value it carries and ends the program
// with status 1, in Whisker's words as well as Meow's.
func TestAnUnhandledStructuredErrorEndsWithStatusOne(t *testing.T) {
	tests := []struct {
		file   string
		d      *dialect.Dialect
		source string
		want   string
	}{
		{
			"prog.wsk", dialect.Whisker,
			"type E struct {\n  Empty\n  BadDigit(ch string)\n}\nprint(\"start\")\nerr(BadDigit(\"x\"))?\n",
			"prog.wsk:6:19: error: BadDigit(\"x\")",
		},
		{
			"prog.nyan", dialect.Meow,
			structuredErrorPrelude + "nya(\"start\")\nhiss(BadDigit(\"x\"))?\n",
			"prog.nyan:10:20: Hiss! BadDigit(\"x\")",
		},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, tt.file)
			if err := os.WriteFile(path, []byte(tt.source), 0o644); err != nil {
				t.Fatal(err)
			}
			c := compiler.New(nil)
			c.SetDialect(tt.d)
			bin := filepath.Join(dir, "prog")
			if err := c.Build(path, bin); err != nil {
				t.Fatalf("build failed: %v", err)
			}
			cmd := exec.Command(bin)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 {
				t.Errorf("exit = %v, want status 1", err)
			}
			if stdout.String() != "start\n" {
				t.Errorf("stdout = %q", stdout.String())
			}
			got := strings.TrimSpace(stderr.String())
			if i := strings.LastIndex(got, "prog."); i >= 0 {
				got = got[i:]
			}
			if got != tt.want {
				t.Errorf("stderr = %q, want %q", got, tt.want)
			}
		})
	}
}
