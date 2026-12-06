package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/whisker"
)

func parseErrors(src string) string {
	_, errs := whisker.Parse(src, "prog.wsk")
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error())
		b.WriteString("\n")
	}
	return b.String()
}

// A result type is the prelude's Result[T, E], an ordinary generic type.
func TestResultIsAnOrdinaryGenericType(t *testing.T) {
	prog, errs := whisker.Parse(`fn divide(a Int, b Int) Result[Int, String] {
  return Ok(a / b)
}
fn validate(x Int) Result[Unit, String] {
  return Ok(())
}
`, "prog.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	for i := range 2 {
		rt, ok := prog.Stmts[i].(*ast.FuncStmt).ReturnType.(*ast.NamedType)
		if !ok || rt.Name != prelude.Result || len(rt.Args) != 2 {
			t.Errorf("function %d returns %#v, want Result with two arguments", i, prog.Stmts[i].(*ast.FuncStmt).ReturnType)
		}
	}
}

// `T | error` is gone, in every place a type is written, and the message says
// what to write.
func TestTheOldResultTypeIsRefusedWithTheReplacement(t *testing.T) {
	for name, src := range map[string]string{
		"function":      "fn f() Int | Error {\n  return 1\n}\n",
		"method":        "type Box struct { n Int }\nfn (b Box) get() Int | Error { return b.n }\n",
		"function type": "f fn(String) Int | Error := parse\n",
		"binding":       "x Int | Error := 1\n",
		"parameter":     "fn f(x Int | Error) Int {\n  return 1\n}\n",
		"field":         "type Box struct { n Int | Error }\n",
	} {
		got := parseErrors(src)
		if !strings.Contains(got, "write Result[T, E] with an error type of your own") {
			t.Errorf("%s: got %q, want a message that says to write Result[T, E]", name, got)
		}
	}
}

func TestTheErrorTypeIsGoneEverywhere(t *testing.T) {
	for _, src := range []string{
		"fn check(x Int) Error {\n  return ()\n}\n",
		"fn show(e Error) String {\n  return \"x\"\n}\n",
	} {
		got := parseErrors(src)
		for _, want := range []string{"no built-in error type", "String for a message", "Option[T]"} {
			if !strings.Contains(got, want) {
				t.Errorf("%q: got %q, want it to say %q", src, got, want)
			}
		}
	}
	if got := parseErrors("type Error struct { Bad }\nfn f(e Error) Int {\n  return 1\n}\n"); got != "" {
		t.Errorf("a type the program declares itself was refused: %q", got)
	}
}

func TestCatchIsRefusedWithTheReplacement(t *testing.T) {
	for _, src := range []string{"f() catch 0\n", "f() catch e { g(e) }\n", "x := f() catch 0\n"} {
		got := parseErrors(src)
		if !strings.Contains(got, "catch is gone: use unwrapOr(x, fallback), or match on Ok/Err") {
			t.Errorf("%q: got %q, want the message naming unwrapOr", src, got)
		}
	}
}
