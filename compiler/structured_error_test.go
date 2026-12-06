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
	pre := structuredErrorPrelude + `meow bad(e ParseError) landing[int, ParseError] { bring tumbled(e) }
meow failed() landing[int, ParseFailed] { bring tumbled(ParseFailed(1, 2)) }
`
	tests := []struct {
		name    string
		body    string
		output  string
		failure string
	}{
		{
			"handled and taken apart",
			"nya(peek(bad(BadDigit(\"x\"))) { landed(_) => \"?\", tumbled(e) => peek(e) { BadDigit(c) => c, Empty => \"e\" } })\n",
			"x\n",
			"",
		},
		{
			"a struct, and its fields",
			"nya(peek(failed()) { landed(_) => 0, tumbled(ParseFailed(l, c)) => l * 10 + c, tumbled(_) => 0 })\n",
			"12\n",
			"",
		},
		{
			"printed",
			"nya(bad(BadDigit(\"x\")))\n",
			"tumbled(BadDigit(x))\n",
			"",
		},
		{
			"not handled by anyone",
			"nya(\"start\")\nnya(bad(BadDigit(\"x\"))?)\n",
			"start\n",
			"Hiss! BadDigit(\"x\")",
		},
		{
			"not handled, a struct",
			"nya(failed()?)\n",
			"",
			"Hiss! ParseFailed{line: 1, col: 2}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := pre + tt.body
			out, failure := runCompiled(t, src)
			if out != tt.output || !strings.HasSuffix(failure, tt.failure) {
				t.Errorf("compiled: output %q failure %q, want %q and %q", out, failure, tt.output, tt.failure)
			}
			out, failure = runInterpreted(t, src)
			if out != tt.output || !strings.HasSuffix(failure, tt.failure) {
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
			"type E struct {\n  Empty\n  BadDigit(ch String)\n}\nfn bad() Result[Int, E] {\n  return Err(BadDigit(\"x\"))\n}\nprint(\"start\")\n_ := bad()?\n",
			"prog.wsk:9:1: error: BadDigit(\"x\")",
		},
		{
			"prog.nyan", dialect.Meow,
			structuredErrorPrelude + "meow bad() landing[int, ParseError] { bring tumbled(BadDigit(\"x\")) }\nnya(\"start\")\nnyan _ = bad()?\n",
			"prog.nyan:11:1: Hiss! BadDigit(\"x\")",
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
