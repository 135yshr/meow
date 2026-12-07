package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

// allNyanErrors parses and checks meow source and returns every message.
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
		name, nyan, wantNyan string
	}{
		{"T | error", "meow f() int | furball {\n  1\n}\n", "write landing[T, "},
		{"error alone", "meow f() furball {\n  nya(1)\n}\n", "Use a kitty of your own"},
		{"catch", "nyan x = 1 ~> 0\n", "is gone: use settle(x, fallback)"},
		{"err", "nyan x = hiss(\"a\")\n", "is gone: write tumbled(\"...\") with landing[T, string]"},
	} {
		if got := allNyanErrors(tt.nyan); !strings.Contains(got, tt.wantNyan) {
			t.Errorf("%s (meow): errors = %q, want %q", tt.name, got, tt.wantNyan)
		}
	}
}

func TestAProgramMayDefineItsOwnFailAndTry(t *testing.T) {
	for _, name := range []string{"fail", "try", "is_error"} {
		src := "meow " + name + "(msg string) string {\n  msg\n}\nnya(" + name + "(\"x\"))\n"
		if got := allNyanErrors(src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}
