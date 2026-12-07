package codegen_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/codegen"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

func parseMeow(t *testing.T, src string) *ast.Program {
	t.Helper()
	prog, errs := parser.New(lexer.New(src, "a_test.nyan").Tokens()).Parse()
	if len(errs) > 0 {
		t.Fatalf("parse errors: %v", errs)
	}
	return prog
}

func TestExtractOutputsByPrefix(t *testing.T) {
	src := `meow catwalk_greeting() {
  nya("Hello, Tama!")
  # Output:
  # Hello, Tama!
}

meow example_old() {
  nya("old")
  # Output:
  # old
}`
	toks := lexer.New(src, "x.nyan").Tokens()
	co := codegen.ExtractOutputs(toks, dialect.Meow.Prefixes.Output, dialect.Meow.LineComment)
	if got := co["catwalk_greeting"]; got != "Hello, Tama!\n" {
		t.Errorf("catwalk_greeting: got %q", got)
	}
	if _, ok := co["example_old"]; ok {
		t.Error("example_old is not an output test under the catwalk_ prefix")
	}
}

// In meow, example_ is an ordinary name, and catwalk_ still compares output.
func TestMeowExampleFunctionIsOrdinary(t *testing.T) {
	prog := parseMeow(t, "meow example_greeting() {\n  nya(\"hi\")\n  # Output:\n  # hi\n}\n")
	g := codegen.NewTest()
	g.SetCatwalkOutput(codegen.CatwalkOutput{})
	code, err := g.GenerateTest(prog)
	if err != nil {
		t.Fatalf("example_ is an ordinary function in meow: %v", err)
	}
	if strings.Contains(code, "meow_testing.Catwalk(") {
		t.Errorf("example_greeting must not be run as an output test in meow:\n%s", code)
	}
}

func TestMeowCatwalkFunctionStillCompares(t *testing.T) {
	prog := parseMeow(t, "meow catwalk_greeting() {\n  nya(\"hi\")\n  # Output:\n  # hi\n}\n")
	g := codegen.NewTest()
	g.SetCatwalkOutput(codegen.CatwalkOutput{"catwalk_greeting": "hi\n"})
	code, err := g.GenerateTest(prog)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(code, `meow_testing.Catwalk(meow.NewString("catwalk_greeting")`) {
		t.Errorf("catwalk_greeting should be run as an output test:\n%s", code)
	}
}
