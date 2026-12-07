package formatter

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

// compileErrors reads source with meow's own parser, the one every reader but
// the formatter uses, and answers its errors.
func compileErrors(source string) []*parser.ParseError {
	_, errs := parser.New(lexer.NewWithDialect(source, "t.nyan", dialect.Meow).Tokens()).Parse()
	return errs
}

// [決定] bring is a compile error, but `fmt` still reads an old source and
// rewrites it into one that compiles.
func TestFormatMigratesAnOldSourceIntoOneThatCompiles(t *testing.T) {
	d := dialect.Meow
	src := "meow f(x int) int {\n  sniff (x < 0) { bring 0 }\n  bring x * 2\n}\nnya(f(3))\n"
	if errs := compileErrors(src); len(errs) == 0 {
		t.Fatal("the old source compiles, so the test shows nothing")
	}
	out := FormatSource(src, "t")
	if strings.Contains(out, d.ReturnWord) {
		t.Errorf("the result still has %q:\n%s", d.ReturnWord, out)
	}
	if errs := compileErrors(out); len(errs) != 0 {
		t.Errorf("the result does not compile: %v\n%s", errs, out)
	}
}

// [決定] A bring that cannot go without copying the rest of a block into more
// than one branch stays as written, and the compiler then refuses it with the
// message that says what to write.
func TestFormatKeepsAReturnItCannotRemoveAndTheCompilerRefusesIt(t *testing.T) {
	d := dialect.Meow
	src := "meow f(a bool, b bool) int {\n  sniff (a) {\n    sniff (b) {\n      bring 1\n    }\n  }\n  bring 2\n}\n"
	out := FormatSource(src, "t")
	if !strings.Contains(out, d.ReturnWord) {
		t.Fatalf("fmt rewrote what it cannot rewrite safely:\n%s", out)
	}
	errs := compileErrors(out)
	if len(errs) == 0 {
		t.Fatalf("the output compiles, but still has %q:\n%s", d.ReturnWord, out)
	}
	want := d.ReturnWord + " was removed: a function gives the value of the last expression of its body"
	if !strings.Contains(errs[0].Message, want) {
		t.Errorf("first error %q, want it to say %q", errs[0].Message, want)
	}
}
