package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/whisker"
)

// () is the unit value, and a call with no arguments is still a call.
func TestUnitLiteral(t *testing.T) {
	prog, errs := whisker.Parse("u := ()\nf := fn() { 1 }\nprint(f())\n", "prog.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if _, ok := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.UnitLit); !ok {
		t.Errorf("() is %#v, want a unit literal", prog.Stmts[0].(*ast.VarStmt).Value)
	}
	call := prog.Stmts[2].(*ast.ExprStmt).Expr.(*ast.CallExpr).Args[0]
	if c, ok := call.(*ast.CallExpr); !ok || len(c.Args) != 0 {
		t.Errorf("f() is %#v, want a call with no arguments", call)
	}
}

// nil is gone: writing it says what to write, and a program that binds the
// name keeps its own.
func TestNilIsRetired(t *testing.T) {
	for _, src := range []string{"x := nil\n", "print(nil)\n", "fn f() error {\n  return nil\n}\n"} {
		got := parseErrors(src)
		if !strings.Contains(got, "nil is gone: use None (an Option) for a missing value, or () for unit") {
			t.Errorf("%q: got %q", src, got)
		}
	}
	for _, src := range []string{"nil := 1\nprint(nil)\n", "fn f(nil int) int { nil }\n"} {
		if got := parseErrors(src); got != "" {
			t.Errorf("%q: unexpected errors %q", src, got)
		}
	}
}
