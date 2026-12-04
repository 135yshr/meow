package parser_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

// `int | furball` is a result type with a value and the one error that may
// stand in its place (#239).
func TestResultTypeOnAFunction(t *testing.T) {
	prog := parse(t, `meow divide(a int, b int) int | furball {
  bring a / b
}
meow lookup(s string) string | NotFound {
  bring s
}
meow validate(x int) furball {
  bring catnap
}`)
	rt, ok := prog.Stmts[0].(*ast.FuncStmt).ReturnType.(*ast.ResultType)
	if !ok {
		t.Fatalf("divide returns %#v, want a result type", prog.Stmts[0].(*ast.FuncStmt).ReturnType)
	}
	if v, isBasic := rt.Value.(*ast.BasicType); !isBasic || v.Name != "int" {
		t.Errorf("value is %#v, want int", rt.Value)
	}
	if e, isBasic := rt.Err.(*ast.BasicType); !isBasic || e.Name != "furball" {
		t.Errorf("error is %#v, want furball", rt.Err)
	}
	rt2, ok := prog.Stmts[1].(*ast.FuncStmt).ReturnType.(*ast.ResultType)
	if !ok {
		t.Fatalf("lookup returns %#v, want a result type", prog.Stmts[1].(*ast.FuncStmt).ReturnType)
	}
	if e, isNamed := rt2.Err.(*ast.NamedType); !isNamed || e.Name != "NotFound" {
		t.Errorf("error is %#v, want NotFound", rt2.Err)
	}
	if _, ok := prog.Stmts[2].(*ast.FuncStmt).ReturnType.(*ast.BasicType); !ok {
		t.Errorf("validate keeps a plain furball, got %#v", prog.Stmts[2].(*ast.FuncStmt).ReturnType)
	}
}

func TestResultTypeInAFunctionType(t *testing.T) {
	prog := parse(t, `nyan f paw(string) int | furball = paw(s string) { 1 }`)
	ft, ok := prog.Stmts[0].(*ast.VarStmt).TypeAnn.(*ast.FuncTypeExpr)
	if !ok {
		t.Fatalf("got %#v", prog.Stmts[0].(*ast.VarStmt).TypeAnn)
	}
	if _, ok := ft.Return.(*ast.ResultType); !ok {
		t.Errorf("the function type returns %#v, want a result type", ft.Return)
	}
}

func TestMoreThanOneTypeAfterTheBarIsRefused(t *testing.T) {
	got := parseErrorText("meow f() int | ParseError | IOError {\n  bring 1\n}\n")
	if !strings.Contains(got, "one error type") {
		t.Errorf("got %q, want a message that the right of | holds one error type", got)
	}
}
