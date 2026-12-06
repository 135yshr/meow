package parser_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

func parseErrorText(src string) string {
	_, errs := parser.New(lexer.New(src, "test.nyan").Tokens()).Parse()
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error())
		b.WriteString("\n")
	}
	return b.String()
}

// A result type is the prelude's Result[T, E], an ordinary generic type: there
// is nothing special to read.
func TestResultIsAnOrdinaryGenericType(t *testing.T) {
	prog := parse(t, `meow divide(a int, b int) landing[int, furball] {
  landed(a / b)
}
meow validate(x int) landing[unit, string] {
  landed(())
}`)
	for i, want := range []string{"Result", "Result"} {
		rt, ok := prog.Stmts[i].(*ast.FuncStmt).ReturnType.(*ast.NamedType)
		if !ok || rt.Name != want || len(rt.Args) != 2 {
			t.Errorf("function %d returns %#v, want %s with two arguments", i, prog.Stmts[i].(*ast.FuncStmt).ReturnType, want)
		}
	}
}

// `T | furball` is gone, in every place a type is written, and the message says
// what to write.
func TestTheOldResultTypeIsRefusedWithTheReplacement(t *testing.T) {
	for name, src := range map[string]string{
		"function":      "meow f() int | furball {\n  1\n}\n",
		"function type": "nyan f paw(string) int | furball = paw(s string) { 1 }\n",
		"binding":       "nyan x int | furball = 1\n",
		"parameter":     "meow f(x int | furball) int {\n  1\n}\n",
		"field":         "kitty Box {\n  n: int | furball\n}\n",
	} {
		got := parseErrorText(src)
		if !strings.Contains(got, "write landing[T, furball]") {
			t.Errorf("%s: got %q, want a message that says to write landing[T, furball]", name, got)
		}
	}
}

func TestAResultTypeOfFurballAloneIsRefused(t *testing.T) {
	got := parseErrorText("meow check(x int) furball {\n  ()\n}\n")
	if !strings.Contains(got, "landing[unit, furball]") {
		t.Errorf("got %q, want a message that says to write landing[unit, furball]", got)
	}
	// An error as the type of a parameter is a value of that type, not a result.
	if got := parseErrorText("meow show(e furball) string {\n  \"x\"\n}\n"); got != "" {
		t.Errorf("a parameter of type furball was refused: %q", got)
	}
}

func TestCatchIsRefusedWithTheReplacement(t *testing.T) {
	for _, src := range []string{"f() ~> 0\n", "f() ~> err { g(err) }\n"} {
		got := parseErrorText(src)
		if !strings.Contains(got, "settle") {
			t.Errorf("%q: got %q, want a message naming settle", src, got)
		}
	}
}
