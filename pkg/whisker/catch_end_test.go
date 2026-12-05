package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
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

// After a handler block the catch expression ends: only another catch may
// follow (#238).
func TestAHandlerEndsTheCatchExpression(t *testing.T) {
	for _, src := range []string{
		"f() catch e { 1 } + 100\n",
		"x := f() catch e { 1 } * 2\n",
		"f() catch e { 1 }(\"x\")\n",
		"f() catch e { 1 }.f\n",
		"f() catch e { 1 }[0]\n",
		"f() catch e { 1 } |> g()\n",
		"f() catch e { 1 }\n  |> g()\n",
		"f() catch e { 1 } == 1\n",
	} {
		if got := parseErrors(src); !strings.Contains(got, "parenthes") {
			t.Errorf("%q: errors %q should tell the user to parenthesise", src, got)
		}
	}
	for src, want := range map[string]string{
		"print((boom() catch e { 1 }) + 100)\n":      "101\n",
		"print(boom() catch e { boom() } catch 5)\n": "5\n",
		"print(boom() catch 1 + 100)\n":              "101\n",
		"print(boom() catch e { 4 })\nprint(2)\n":    "4\n2\n",
	} {
		if got := interpret(t, dialect.Whisker, boomPrelude+src); got != want {
			t.Errorf("%q printed %q, want %q", src, got, want)
		}
	}
}

// A match inside a header reads its arms as ordinary expressions.
func TestCatchHandlerInAMatchArmOfAHeader(t *testing.T) {
	for _, src := range []string{
		"if match 1 {\n  1 => ok(0) catch e { true }\n  _ => false\n} {\n  print(1)\n}\n",
		"for x in match 1 {\n  1 => f() catch e { [] }\n  _ => []\n} {\n  print(x)\n}\n",
		"if match 1 {\n  1 if g() catch e { true } => true\n  _ => false\n} {\n  print(1)\n}\n",
	} {
		if got := parseErrors(src); got != "" {
			t.Errorf("%q: %s", src, got)
		}
	}
}

// A contract clause is a header: the brace after the name starts the body.
func TestCatchInAContractClauseReadsADefaultValue(t *testing.T) {
	for _, kw := range []string{"requires", "ensures"} {
		src := "fn f(n int) int\n  " + kw + " n > 0 catch ok {\n  n\n}\n"
		prog, errs := whisker.Parse(src, "prog.wsk")
		if len(errs) > 0 {
			t.Fatalf("%q: %v", src, errs)
		}
		fn := prog.Stmts[0].(*ast.FuncStmt)
		clause := fn.Requires
		if kw == "ensures" {
			clause = fn.Ensures
		}
		ce, ok := clause[0].(*ast.CatchExpr)
		if !ok || ce.Right == nil || ce.Handler != nil || len(fn.Body) == 0 {
			t.Errorf("%s: read as %+v with body %v", kw, clause[0], fn.Body)
		}
	}
	// Parentheses bring the handler form back.
	src := "fn f(n int) int requires (n > 0 catch ok { true }) {\n  n\n}\n"
	if got := parseErrors(src); got != "" {
		t.Errorf("%q: %s", src, got)
	}
}

// boomPrelude gives a source a call that fails, to handle.
const boomPrelude = "fn boom() int | error { return err(\"Division by zero\") }\nfn flaky() bool | error { return err(\"flaky\") }\nfn fine() int | error { return 5 }\nfn fineList() list | error { return [1, 2] }\n"
