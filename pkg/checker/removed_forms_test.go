package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

// allWskErrors parses and checks Whisker source and returns every message.
func allWskErrors(src string) string {
	prog, perrs := whisker.Parse(src, "t.wsk")
	var b strings.Builder
	for _, e := range perrs {
		b.WriteString(e.Error() + "\n")
	}
	if len(perrs) == 0 {
		_, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
		for _, e := range errs {
			b.WriteString(e.Error() + "\n")
		}
	}
	return b.String()
}

// allNyanErrors does the same for meow source.
func allNyanErrors(src string) string {
	prog, perrs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
	var b strings.Builder
	for _, e := range perrs {
		b.WriteString(e.Error() + "\n")
	}
	if len(perrs) == 0 {
		_, errs := checker.New().Check(prog)
		for _, e := range errs {
			b.WriteString(e.Error() + "\n")
		}
	}
	return b.String()
}

func TestTheOldFailureFormsAreCompileErrors(t *testing.T) {
	for _, tt := range []struct {
		name, wsk, nyan, want string
	}{
		{"T | error", "fn f() int | error {\n  return 1\n}\n", "meow f() int | furball {\n  bring 1\n}\n", "write Result[T, "},
		{"error alone", "fn f() error {\n  print(1)\n}\n", "meow f() furball {\n  nya(1)\n}\n", "write Result[unit, "},
		{"catch", "x := 1 catch 0\n", "nyan x = 1 ~> 0\n", "is gone: use unwrap_or(x, fallback)"},
		{"err", "x := err(\"a\")\n", "nyan x = hiss(\"a\")\n", "is gone: write Err(\"...\") with Result[T, string]"},
	} {
		if got := allWskErrors(tt.wsk); !strings.Contains(got, tt.want) {
			t.Errorf("%s (whisker): errors = %q, want %q", tt.name, got, tt.want)
		}
		if got := allNyanErrors(tt.nyan); !strings.Contains(got, tt.want) {
			t.Errorf("%s (meow): errors = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestAProgramMayDefineItsOwnFailAndTry(t *testing.T) {
	src := "effect fn fail(msg string) string {\n  return \"failed: \" + msg\n}\nprint(fail(\"x\"))\n"
	if got := allWskErrors(src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
	for _, name := range []string{"fail", "try", "is_error"} {
		src := "meow " + name + "(msg string) string {\n  bring msg\n}\nnya(" + name + "(\"x\"))\n"
		if got := allNyanErrors(src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}
