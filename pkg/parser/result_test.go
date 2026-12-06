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
	prog := parse(t, `meow divide(a int, b int) landing[int, string] {
  landed(a / b)
}
meow validate(x int) landing[unit, string] {
  landed(())
}`)
	for i, want := range []string{"__Result", "__Result"} {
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
		if !strings.Contains(got, "T | furball is gone: write landing[T, E]") {
			t.Errorf("%s: got %q, want a message that says to write landing[T, E]", name, got)
		}
	}
}

// The built-in error type is gone wherever a type is written, and the message
// says what to use instead: a type of the program's own, a string, or a hunt.
func TestFurballIsNoTypeAnyMore(t *testing.T) {
	for name, src := range map[string]string{
		"result alone": "meow check(x int) furball {\n  ()\n}\n",
		"parameter":    "meow show(e furball) string {\n  \"x\"\n}\n",
		"binding":      "nyan e furball = 1\n",
		"in a landing": "meow f() landing[int, furball] {\n  landed(1)\n}\n",
		"field":        "kitty Box {\n  e: furball\n}\n",
	} {
		got := parseErrorText(src)
		for _, want := range []string{"furball is gone", "kitty of your own", "landing[T, string]", "hunt[T]"} {
			if !strings.Contains(got, want) {
				t.Errorf("%s: got %q, want it to say %q", name, got, want)
			}
		}
	}
}

// A program may declare its own Option, Result, Some and the like: the
// built-in ones are hunt, landing and the rest, held under names no program can
// declare, and the two do not meet.
func TestAProgramMayDeclareTypesCalledOptionAndResult(t *testing.T) {
	prog := parse(t, `kitty Option[T] {
  Some(value: T)
  None
}
meow f(o Option[int]) hunt[int] { caught(1) }`)
	fn := prog.Stmts[1].(*ast.FuncStmt)
	if nt := fn.Params[0].TypeAnn.(*ast.NamedType); nt.Name != "Option" {
		t.Errorf("the program's own Option is %q", nt.Name)
	}
	if nt := fn.ReturnType.(*ast.NamedType); nt.Name != "__Option" {
		t.Errorf("hunt is %q, want __Option", nt.Name)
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
