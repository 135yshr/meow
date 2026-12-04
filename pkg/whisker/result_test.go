package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/whisker"
)

// `int | error` is a result type with a value and the one error that may
// stand in its place (#239).
func TestResultTypeOnAFunction(t *testing.T) {
	prog, errs := whisker.Parse(`fn divide(a int, b int) int | error {
  return a / b
}
fn lookup(s string) string | NotFound {
  return s
}
fn validate(x int) error {
  return nil
}
`, "prog.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	fn := func(i int) *ast.FuncStmt { return prog.Stmts[i].(*ast.FuncStmt) }
	rt, ok := fn(0).ReturnType.(*ast.ResultType)
	if !ok {
		t.Fatalf("divide returns %#v, want a result type", fn(0).ReturnType)
	}
	if v, isBasic := rt.Value.(*ast.BasicType); !isBasic || v.Name != "int" {
		t.Errorf("value is %#v, want int", rt.Value)
	}
	// Whisker's error is the shared AST's furball.
	if e, isBasic := rt.Err.(*ast.BasicType); !isBasic || e.Name != "furball" {
		t.Errorf("error is %#v, want furball", rt.Err)
	}
	rt2, ok := fn(1).ReturnType.(*ast.ResultType)
	if !ok {
		t.Fatalf("lookup returns %#v, want a result type", fn(1).ReturnType)
	}
	if e, isNamed := rt2.Err.(*ast.NamedType); !isNamed || e.Name != "NotFound" {
		t.Errorf("error is %#v, want NotFound", rt2.Err)
	}
	if b, ok := fn(2).ReturnType.(*ast.BasicType); !ok || b.Name != "furball" {
		t.Errorf("validate keeps a plain error, got %#v", fn(2).ReturnType)
	}
}

func TestResultTypeInAFunctionTypeAndAMethod(t *testing.T) {
	prog, errs := whisker.Parse(`type Box struct { n int }
fn (b Box) get() int | error { return b.n }
fn parse(s string) int | error { return 1 }
f fn(string) int | error := parse
`, "prog.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	m := prog.Stmts[1].(*ast.LearnStmt).Methods[0]
	if _, ok := m.ReturnType.(*ast.ResultType); !ok {
		t.Errorf("the method returns %#v, want a result type", m.ReturnType)
	}
	ft, ok := prog.Stmts[3].(*ast.VarStmt).TypeAnn.(*ast.FuncTypeExpr)
	if !ok {
		t.Fatalf("got %#v", prog.Stmts[3].(*ast.VarStmt).TypeAnn)
	}
	if _, ok := ft.Return.(*ast.ResultType); !ok {
		t.Errorf("the function type returns %#v, want a result type", ft.Return)
	}
}

func TestMoreThanOneTypeAfterTheBarIsRefused(t *testing.T) {
	_, errs := whisker.Parse("fn f() int | ParseError | IOError {\n  return 1\n}\n", "prog.wsk")
	if len(errs) == 0 || !strings.Contains(errs[0].Error(), "one error type") {
		t.Errorf("got %v, want a message that the right of | holds one error type", errs)
	}
}
