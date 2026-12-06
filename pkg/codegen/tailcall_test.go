package codegen_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/codegen"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

func TestSelfTailCallBecomesALoop(t *testing.T) {
	tests := []struct {
		name, src, signature string
	}{
		{
			name: "native",
			src: `meow count(n int, acc int) int {
  sniff (n == 0) { acc } scratch { count(n - 1, acc + 1) }
}`,
			signature: "func count(__tail_n int64, __tail_acc int64) int64 {",
		},
		{
			name: "boxed",
			src: `meow drain(xs litter, n int) int {
  sniff (n == 0) { len(xs) } scratch { drain(xs, n - 1) }
}`,
			signature: "func drain(__tail_xs meow.Value, __tail_n meow.Value) meow.Value {",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code := generateTyped(t, tt.src)
			for _, want := range []string{tt.signature, "__meow_tail:", "continue __meow_tail"} {
				if !strings.Contains(code, want) {
					t.Errorf("expected %q in:\n%s", want, code)
				}
			}
			// The body binds the Meow names afresh on each turn.
			if !strings.Contains(code, "n := __tail_n") {
				t.Errorf("expected the parameter to be rebound each turn:\n%s", code)
			}
		})
	}
}

func TestNonTailRecursionIsLeftAlone(t *testing.T) {
	code := generateTyped(t, `meow fact(n int) int {
  sniff (n <= 1) { 1 } scratch { n * fact(n - 1) }
}`)
	if strings.Contains(code, "__meow_tail") {
		t.Errorf("fact is not tail recursive:\n%s", code)
	}
	if !strings.Contains(code, "func fact(n int64) int64 {") {
		t.Errorf("expected fact's own parameter names:\n%s", code)
	}
}

func TestTypedBodyThatCanRunOffItsEndStaysAnError(t *testing.T) {
	// Without the loop Go refuses a typed body that can run off its end; the
	// loop is left there so that refusal stands instead of a loop that never
	// ends. (The checker rejects this program, but codegen must not depend on
	// that to stay finite, so the program is generated despite the errors.)
	prog, errs := parser.New(lexer.New(`meow f(n int) int {
  sniff (n > 0) {
    f(n - 1)
  } scratch {
    nyan done = 0
  }
}`, "test.nyan").Tokens()).Parse()
	if len(errs) > 0 {
		t.Fatalf("parse errors: %v", errs)
	}
	ti, _ := checker.New().Check(prog)
	g := codegen.New()
	g.SetTypeInfo(ti)
	code, err := g.Generate(prog)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(code, "break __meow_tail") {
		t.Errorf("expected the loop to be left at the end of the body:\n%s", code)
	}
}

func TestZeroArgumentTailCallOnlyContinues(t *testing.T) {
	code := generateTyped(t, `meow settle() int {
  sniff (yarn) { 7 } scratch { settle() }
}`)
	if strings.Contains(code, " = \ncontinue") || strings.Contains(code, "\t = ") {
		t.Errorf("a tail call with no arguments assigns nothing:\n%s", code)
	}
	if !strings.Contains(code, "continue __meow_tail") {
		t.Errorf("expected the loop to continue:\n%s", code)
	}
}
