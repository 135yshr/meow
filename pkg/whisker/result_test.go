package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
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
	prog, errs := whisker.Parse(`fn divide(a int, b int) Result[int, error] {
  return Ok(a / b)
}
fn validate(x int) Result[unit, string] {
  return Ok(())
}
`, "prog.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	for i := range 2 {
		rt, ok := prog.Stmts[i].(*ast.FuncStmt).ReturnType.(*ast.NamedType)
		if !ok || rt.Name != "Result" || len(rt.Args) != 2 {
			t.Errorf("function %d returns %#v, want Result with two arguments", i, prog.Stmts[i].(*ast.FuncStmt).ReturnType)
		}
	}
}

// `T | error` is gone, in every place a type is written, and the message says
// what to write.
func TestTheOldResultTypeIsRefusedWithTheReplacement(t *testing.T) {
	for name, src := range map[string]string{
		"function":      "fn f() int | error {\n  return 1\n}\n",
		"method":        "type Box struct { n int }\nfn (b Box) get() int | error { return b.n }\n",
		"function type": "f fn(string) int | error := parse\n",
		"binding":       "x int | error := 1\n",
		"parameter":     "fn f(x int | error) int {\n  return 1\n}\n",
		"field":         "type Box struct { n int | error }\n",
	} {
		got := parseErrors(src)
		if !strings.Contains(got, "write Result[T, error]") {
			t.Errorf("%s: got %q, want a message that says to write Result[T, error]", name, got)
		}
	}
}

func TestAResultTypeOfErrorAloneIsRefused(t *testing.T) {
	got := parseErrors("fn check(x int) error {\n  return ()\n}\n")
	if !strings.Contains(got, "Result[unit, error]") {
		t.Errorf("got %q, want a message that says to write Result[unit, error]", got)
	}
	if got := parseErrors("fn show(e error) string {\n  return \"x\"\n}\n"); got != "" {
		t.Errorf("a parameter of type error was refused: %q", got)
	}
}

func TestCatchIsRefusedWithTheReplacement(t *testing.T) {
	for _, src := range []string{"f() catch 0\n", "f() catch e { g(e) }\n", "x := f() catch 0\n"} {
		got := parseErrors(src)
		if !strings.Contains(got, "catch is gone: use unwrap_or(x, fallback), or match on Ok/Err") {
			t.Errorf("%q: got %q, want the message naming unwrap_or", src, got)
		}
	}
}
