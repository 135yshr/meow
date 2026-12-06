package formatter

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

// compileErrors reads source with the dialect's own parser, the one every
// reader but the formatter uses, and answers its errors.
func compileErrors(d *dialect.Dialect, source string) []*parser.ParseError {
	if d.ShortBinding {
		_, errs := whisker.Parse(source, "t.wsk")
		return errs
	}
	_, errs := parser.New(lexer.NewWithDialect(source, "t.nyan", d).Tokens()).Parse()
	return errs
}

// [決定] bring / return are a compile error, but `fmt` still reads an old
// source and rewrites it into one that compiles.
func TestFormatMigratesAnOldSourceIntoOneThatCompiles(t *testing.T) {
	for name, tc := range map[string]struct {
		d   *dialect.Dialect
		src string
	}{
		"meow":    {dialect.Meow, "meow f(x int) int {\n  sniff (x < 0) { bring 0 }\n  bring x * 2\n}\nnya(f(3))\n"},
		"whisker": {dialect.Whisker, "fn f(x Int) Int {\n  if x < 0 { return 0 }\n  return x * 2\n}\nprint(f(3))\n"},
	} {
		t.Run(name, func(t *testing.T) {
			if errs := compileErrors(tc.d, tc.src); len(errs) == 0 {
				t.Fatal("the old source compiles, so the test shows nothing")
			}
			out := FormatSourceIn(tc.d, tc.src, "t")
			if strings.Contains(out, tc.d.ReturnWord) {
				t.Errorf("the result still has %q:\n%s", tc.d.ReturnWord, out)
			}
			if errs := compileErrors(tc.d, out); len(errs) != 0 {
				t.Errorf("the result does not compile: %v\n%s", errs, out)
			}
		})
	}
}

// [決定] A return that cannot go without copying the rest of a block into more
// than one branch stays as written, and the compiler then refuses it with the
// message that says what to write.
func TestFormatKeepsAReturnItCannotRemoveAndTheCompilerRefusesIt(t *testing.T) {
	for name, tc := range map[string]struct {
		d   *dialect.Dialect
		src string
	}{
		"meow":    {dialect.Meow, "meow f(a bool, b bool) int {\n  sniff (a) {\n    sniff (b) {\n      bring 1\n    }\n  }\n  bring 2\n}\n"},
		"whisker": {dialect.Whisker, "fn f(a Bool, b Bool) Int {\n  if a {\n    if b {\n      return 1\n    }\n  }\n  return 2\n}\n"},
	} {
		t.Run(name, func(t *testing.T) {
			out := FormatSourceIn(tc.d, tc.src, "t")
			if !strings.Contains(out, tc.d.ReturnWord) {
				t.Fatalf("fmt rewrote what it cannot rewrite safely:\n%s", out)
			}
			errs := compileErrors(tc.d, out)
			if len(errs) == 0 {
				t.Fatalf("the output compiles, but still has %q:\n%s", tc.d.ReturnWord, out)
			}
			want := tc.d.ReturnWord + " was removed: a function gives the value of the last expression of its body"
			if !strings.Contains(errs[0].Message, want) {
				t.Errorf("first error %q, want it to say %q", errs[0].Message, want)
			}
		})
	}
}
