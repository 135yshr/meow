package codegen_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/codegen"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

func parseWhisker(t *testing.T, src string) *ast.Program {
	t.Helper()
	prog, errs := whisker.Parse(src, "calc_test.wsk")
	if len(errs) > 0 {
		t.Fatalf("parse errors: %v", errs)
	}
	return prog
}

func parseMeow(t *testing.T, src string) *ast.Program {
	t.Helper()
	prog, errs := parser.New(lexer.New(src, "a_test.nyan").Tokens()).Parse()
	if len(errs) > 0 {
		t.Fatalf("parse errors: %v", errs)
	}
	return prog
}

func TestExtractOutputsByPrefix(t *testing.T) {
	src := `fn exampleGreeting() {
  print("Hello, Tama!")
  // Output:
  // Hello, Tama!
}

fn catwalk_old() {
  print("old")
  // Output:
  // old
}`
	toks := lexer.NewWithDialect(src, "x.wsk", dialect.Whisker).Tokens()
	co := codegen.ExtractOutputs(toks, "example", "//")
	if got := co["exampleGreeting"]; got != "Hello, Tama!\n" {
		t.Errorf("exampleGreeting: got %q", got)
	}
	if _, ok := co["catwalk_old"]; ok {
		t.Error("catwalk_old is not an output test under the example prefix")
	}
}

func TestWhiskerExampleFunctionIsAnOutputTest(t *testing.T) {
	prog := parseWhisker(t, "fn exampleGreeting() {\n  print(\"Hello, Tama!\")\n  // Output:\n  // Hello, Tama!\n}\n")
	g := codegen.NewTest()
	g.SetDialect(dialect.Whisker)
	g.SetCatwalkOutput(codegen.CatwalkOutput{"exampleGreeting": "Hello, Tama!\n"})
	code, err := g.GenerateTest(prog)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(code, `meow_testing.Catwalk(meow.NewString("exampleGreeting")`) {
		t.Errorf("exampleGreeting should be run as an output test:\n%s", code)
	}
}

// Whisker keeps no migration period: a catwalk_ function must not be left
// unrun, and the error says what to rename it to without a word of meow.
func TestWhiskerCatwalkFunctionIsRefusedWithARename(t *testing.T) {
	prog := parseWhisker(t, "fn catwalk_greeting() {\n  print(\"hi\")\n  // Output:\n  // hi\n}\n")
	g := codegen.NewTest()
	g.SetDialect(dialect.Whisker)
	_, err := g.GenerateTest(prog)
	if err == nil {
		t.Fatal("want an error for a catwalk_ function in Whisker")
	}
	msg := dialect.Whisker.Say(err.Error())
	for _, want := range []string{"catwalk_greeting", "exampleGreeting", "rename"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q should mention %q", msg, want)
		}
	}
	if strings.Contains(msg, "Hiss") || strings.Contains(msg, "nya") {
		t.Errorf("error %q should be in Whisker's voice", msg)
	}
}

func TestWhiskerExampleWithoutOutputBlockIsAnError(t *testing.T) {
	prog := parseWhisker(t, "fn exampleSilent() {\n  print(\"hi\")\n}\n")
	g := codegen.NewTest()
	g.SetDialect(dialect.Whisker)
	g.SetCatwalkOutput(codegen.CatwalkOutput{})
	_, err := g.GenerateTest(prog)
	if err == nil {
		t.Fatal("want an error for an example function with no Output block")
	}
	for _, want := range []string{"exampleSilent", "// Output:"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q should mention %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "catwalk") {
		t.Errorf("error %q must not say catwalk to a Whisker user", err)
	}
}

func TestWhiskerExampleWithParametersIsAnError(t *testing.T) {
	prog := parseWhisker(t, "fn exampleX(a Int) {\n  print(a)\n}\n")
	g := codegen.NewTest()
	g.SetDialect(dialect.Whisker)
	_, err := g.GenerateTest(prog)
	if err == nil || !strings.Contains(err.Error(), "exampleX") || strings.Contains(err.Error(), "catwalk") {
		t.Errorf("got %v, want an error naming exampleX and not catwalk", err)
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

// The snake_case prefixes Whisker used to have are refused with the camelCase
// name, so that a test is not silently left unrun.
func TestWhiskerSnakeCaseTestPrefixesAreRefusedWithARename(t *testing.T) {
	for old, want := range map[string]string{"test_add_one": "testAddOne", "prop_sym": "propSym", "example_hi": "exampleHi"} {
		prog := parseWhisker(t, "fn "+old+"() {\n  print(\"hi\")\n}\n")
		g := codegen.NewTest()
		g.SetDialect(dialect.Whisker)
		g.SetCatwalkOutput(codegen.CatwalkOutput{})
		_, err := g.GenerateTest(prog)
		if err == nil || !strings.Contains(err.Error(), old) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want an error naming %s", old, err, want)
		}
	}
}
