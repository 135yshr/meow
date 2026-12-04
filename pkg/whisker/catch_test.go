package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/whisker"
)

func firstExpr(t *testing.T, src string) ast.Expr {
	t.Helper()
	prog, errs := whisker.Parse(src, "prog.wsk")
	if len(errs) > 0 {
		t.Fatalf("%q: %v", src, errs)
	}
	stmt, ok := prog.Stmts[len(prog.Stmts)-1].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("%q: got %T", src, prog.Stmts[len(prog.Stmts)-1])
	}
	return stmt.Expr
}

// catch takes a default value or a handler block (#238).
func TestCatchHasTwoForms(t *testing.T) {
	dflt, ok := firstExpr(t, "f() catch 0\n").(*ast.CatchExpr)
	if !ok || dflt.Right == nil || dflt.Handler != nil || dflt.Recover {
		t.Fatalf("a default value read as %+v", dflt)
	}
	handler, ok := firstExpr(t, "f() catch err { g(err) }\n").(*ast.CatchExpr)
	if !ok || handler.Right != nil || handler.Handler == nil {
		t.Fatalf("a handler read as %+v", handler)
	}
	if got := handler.Handler.Params; len(got) != 1 || got[0].Name != "err" {
		t.Errorf("the handler's parameter is %+v, want err", got)
	}
	if handler.Handler.Body == nil && handler.Handler.Block == nil {
		t.Error("the handler has no body")
	}
}

// catch has the lowest precedence, so it takes a whole pipe or comparison.
func TestCatchIsTheLowestPrecedence(t *testing.T) {
	for src, wantLeft := range map[string]string{
		"a() |> b() catch 0\n": "*ast.PipeExpr",
		"x == y catch 0\n":     "*ast.BinaryExpr",
		"a || b catch 0\n":     "*ast.BinaryExpr",
	} {
		ce, ok := firstExpr(t, src).(*ast.CatchExpr)
		if !ok {
			t.Errorf("%q is not a catch expression", src)
			continue
		}
		if got := typeName(ce.Left); got != wantLeft {
			t.Errorf("%q catches for a %s, want %s", src, got, wantLeft)
		}
	}
	// Left associative: (a catch b) catch c.
	ce := firstExpr(t, "f() catch b catch c\n").(*ast.CatchExpr)
	if _, ok := ce.Left.(*ast.CatchExpr); !ok {
		t.Errorf("f() catch b catch c did not nest to the left: %+v", ce)
	}
}

func typeName(e ast.Expr) string {
	switch e.(type) {
	case *ast.PipeExpr:
		return "*ast.PipeExpr"
	case *ast.BinaryExpr:
		return "*ast.BinaryExpr"
	}
	return "other"
}

// catch is a contextual word: a name everywhere an operator cannot stand.
func TestCatchIsAContextualKeyword(t *testing.T) {
	if got := interpret(t, dialect.Whisker, "catch := 1\nprint(catch + 1)\n"); got != "2\n" {
		t.Errorf("printed %q, want 2", got)
	}
	if got := interpret(t, dialect.Whisker, "fn catch(x int) int { x * 2 }\nprint(catch(4))\n"); got != "8\n" {
		t.Errorf("a function named catch printed %q, want 8", got)
	}
	if got := interpret(t, dialect.Whisker, "catch := 5\nprint(1 / 0 catch catch)\n"); got != "5\n" {
		t.Errorf("a default value named catch printed %q, want 5", got)
	}
}

// In the header of an if, for or match, `x catch name {` is a default value
// and the brace starts the body; parentheses bring the handler back (#238).
func TestCatchInAHeaderReadsADefaultValue(t *testing.T) {
	for src, want := range map[string]string{
		"fallback := true\nif 1 / 0 == 1 catch fallback {\n  print(\"yes\")\n}\n":                 "yes\n",
		"if (1 / 0 == 1 catch err { false }) {\n  print(\"yes\")\n} else {\n  print(\"no\")\n}\n": "no\n",
		"for 1 / 0 == 1 catch false {\n  print(\"loop\")\n}\nprint(\"done\")\n":                   "done\n",
		"xs := [1, 2]\nfor x in xs catch [] {\n  print(x)\n}\n":                                   "1\n2\n",
		"match 1 / 0 catch 7 {\n  7 => print(\"seven\")\n  _ => print(\"other\")\n}\n":            "seven\n",
		// Inside brackets the rule no longer applies.
		"if [1 / 0 catch err { 3 }][0] == 3 {\n  print(\"yes\")\n}\n":   "yes\n",
		"if len([1 / 0 catch err { 3 }]) == 1 {\n  print(\"yes\")\n}\n": "yes\n",
	} {
		if got := interpret(t, dialect.Whisker, src); got != want {
			t.Errorf("%q printed %q, want %q", src, got, want)
		}
	}
}

func TestCatchRunsOnTheInterpreter(t *testing.T) {
	for src, want := range map[string]string{
		"print(1 / 0 catch 0)\n":                                                           "0\n",
		"print(10 / 5 catch 0)\n":                                                          "2\n",
		"print(1 / 0 catch err { 42 })\n":                                                  "42\n",
		"print(1 / 0 catch err { \"caught: \" + string(err) })\n":                          "caught: error: Division by zero\n",
		"print(10 / 5 catch err { print(\"never\") })\n":                                   "2\n",
		"print(int(\"x\") |> string() catch \"failed\")\n":                                 "failed\n",
		"print(\"4\" |> int() catch 0, \"x\" |> int() catch 0)\n":                          "4 0\n",
		"print(1 / 0 catch 1 / 0 catch 9)\n":                                               "9\n",
		"fn whole(x float) int { int(x) }\nprint(whole(99999999999999999999.0) catch 7)\n": "7\n",
		"print(1 / 0 catch err {\n  n := 4\n  n * 2\n})\n":                                 "8\n",
		// A function after catch is the result, and is not called.
		"fn named(e error) string { \"named\" }\nprint(1 / 0 catch named)\n": "<fn named>\n",
		"h := fn(e error) { 1 }\nf := 1 / 0 catch h\nprint(f)\n":             "<fn lambda>\n",
	} {
		if got := interpret(t, dialect.Whisker, src); got != want {
			t.Errorf("%q printed %q, want %q", src, got, want)
		}
	}
}

// The retired forms are read, so they can be refused by name.
func TestRecoverIsRefusedAndPointsAtCatch(t *testing.T) {
	for _, src := range []string{
		"recover(int(\"x\"), 0)\n",
		"int(\"x\") |> recover(0)\n",
		"recover(int(\"x\"), fn(e error) { 0 })\n",
	} {
		prog, errs := whisker.Parse(src, "prog.wsk")
		if len(errs) > 0 {
			t.Fatalf("%q: the parser should still read it: %v", src, errs)
		}
		ce, ok := prog.Stmts[0].(*ast.ExprStmt).Expr.(*ast.CatchExpr)
		if !ok || !ce.Recover {
			t.Fatalf("%q read as %T, want a retired catch", src, prog.Stmts[0])
		}
		_, checkErrs := checker.NewWithDialect(dialect.Whisker).Check(prog)
		if len(checkErrs) == 0 || !strings.Contains(checkErrs[0].Message, "catch") {
			t.Errorf("%q: errors %v, want one pointing at catch", src, checkErrs)
		}
	}
}

// A program's own recover is an ordinary call, as it always was.
func TestOwnRecoverIsStillACall(t *testing.T) {
	for src, want := range map[string]string{
		"fn recover(a int, b int) int { a + b }\nprint(recover(1, 2))\n":                                                                  "3\n",
		"print(recover(1, 2))\nfn recover(a int, b int) int { a + b }\n":                                                                  "3\n",
		"type recover struct { a int\n b int }\npair := recover(1, 2)\nprint(pair.b)\n":                                                   "2\n",
		"fn run() int {\n  fn call() int { recover(1, 2) }\n  fn recover(a int, b int) int { a + b }\n  return call()\n}\nprint(run())\n": "3\n",
	} {
		if got := interpret(t, dialect.Whisker, src); got != want {
			t.Errorf("%q printed %q, want %q", src, got, want)
		}
	}
}

func TestWhiskerHasNoCatchArrow(t *testing.T) {
	_, errs := whisker.Parse("print(int(\"x\") ~> 0)\n", "prog.wsk")
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "x catch fallback") {
		t.Errorf("errors %v, want ~> refused with catch named", errs)
	}
}

// A function literal after catch is not a handler any more.
func TestACatchedLambdaPointsAtTheHandlerForm(t *testing.T) {
	prog, errs := whisker.Parse("x := 1 / 0 catch fn(err error) { 0 }\n", "prog.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	_, checkErrs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	if len(checkErrs) == 0 || !strings.Contains(checkErrs[0].Message, "x catch err { ... }") {
		t.Errorf("errors %v, want one pointing at x catch err { ... }", checkErrs)
	}
}

// return, break and continue are refused in a handler for now.
func TestAHandlerRefusesReturnBreakAndContinue(t *testing.T) {
	for src, want := range map[string]string{
		"fn f() int {\n  return 1 / 0 catch err {\n    return 1\n  }\n}\n": "return",
		"for true {\n  x := 1 / 0 catch err {\n    break\n  }\n}\n":        "break",
		"for true {\n  x := 1 / 0 catch err {\n    continue\n  }\n}\n":     "continue",
		"x := 1 / 0 catch err {\n  if true {\n    return 2\n  }\n  3\n}\n": "return",
	} {
		prog, errs := whisker.Parse(src, "prog.wsk")
		if len(errs) > 0 {
			t.Fatalf("%q: %v", src, errs)
		}
		_, checkErrs := checker.NewWithDialect(dialect.Whisker).Check(prog)
		if len(checkErrs) == 0 || !strings.Contains(checkErrs[0].Message, want) || !strings.Contains(checkErrs[0].Message, "catch err") {
			t.Errorf("%q: errors %v, want %s refused in the handler", src, checkErrs, want)
		}
	}
	// What a handler holds of its own is fine: a loop with its own break, and
	// a lambda with its own return.
	ok := "x := 1 / 0 catch err {\n  n := 0\n  for n < 3 {\n    n = n + 1\n    break\n  }\n  f := fn() { return 5 }\n  f()\n}\nprint(x)\n"
	if _, errs := whisker.Parse(ok, "prog.wsk"); len(errs) > 0 {
		t.Fatal(errs)
	}
}
