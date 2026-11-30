package parser_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

func TestFuncTypeAnnotations(t *testing.T) {
	prog := parse(t, `meow apply(f paw(int, paw(string) bool) int, g paw(), x int) paw(int) {
  bring f
}`)
	fn := prog.Stmts[0].(*ast.FuncStmt)
	f, ok := fn.Params[0].TypeAnn.(*ast.FuncTypeExpr)
	if !ok || len(f.Params) != 2 || f.Return == nil {
		t.Fatalf("f: expected paw(int, paw(string) bool) int, got %#v", fn.Params[0].TypeAnn)
	}
	if inner, isFunc := f.Params[1].(*ast.FuncTypeExpr); !isFunc || inner.Return == nil {
		t.Errorf("expected a nested function type, got %#v", f.Params[1])
	}
	g, ok := fn.Params[1].TypeAnn.(*ast.FuncTypeExpr)
	if !ok || len(g.Params) != 0 || g.Return != nil {
		t.Errorf("g: expected paw() with no return, got %#v", fn.Params[1].TypeAnn)
	}
	if _, isBasic := fn.Params[2].TypeAnn.(*ast.BasicType); !isBasic {
		t.Errorf("x keeps its own type, got %#v", fn.Params[2].TypeAnn)
	}
	ret, ok := fn.ReturnType.(*ast.FuncTypeExpr)
	if !ok || ret.Return != nil {
		t.Errorf("expected return type paw(int), got %#v", fn.ReturnType)
	}
}

func TestFuncTypeOnBindingAndBreed(t *testing.T) {
	prog := parse(t, `breed Pred = paw(int) bool
nyan f paw(int) int = paw(x int) { x }`)
	if _, ok := prog.Stmts[0].(*ast.BreedStmt).Original.(*ast.FuncTypeExpr); !ok {
		t.Error("breed should name a function type")
	}
	v := prog.Stmts[1].(*ast.VarStmt)
	if _, ok := v.TypeAnn.(*ast.FuncTypeExpr); !ok {
		t.Errorf("expected a function type annotation, got %#v", v.TypeAnn)
	}
	if _, ok := v.Value.(*ast.LambdaExpr); !ok {
		t.Errorf("the value is still a lambda, got %T", v.Value)
	}
}

func TestFuncTypeNamedReturnBeforeBrace(t *testing.T) {
	prog := parse(t, `kitty Result { code: int }
kitty Handler { run: paw() Result }`)
	ks := prog.Stmts[1].(*ast.KittyStmt)
	ft, ok := ks.Fields[0].TypeAnn.(*ast.FuncTypeExpr)
	if !ok {
		t.Fatalf("expected a function type, got %#v", ks.Fields[0].TypeAnn)
	}
	if named, isNamed := ft.Return.(*ast.NamedType); !isNamed || named.Name != "Result" {
		t.Errorf("expected return type Result, got %#v", ft.Return)
	}
}
