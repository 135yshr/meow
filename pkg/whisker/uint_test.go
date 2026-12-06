package whisker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/whisker"
)

func TestUIntLiteralAndType(t *testing.T) {
	prog := parseWsk(t, "fn f(a UInt) UInt { return a + 1024u }\n")
	fn := prog.Stmts[0].(*ast.FuncStmt)
	if bt, ok := fn.Params[0].TypeAnn.(*ast.BasicType); !ok || bt.Name != "uint" {
		t.Errorf("param type = %#v, want BasicType uint", fn.Params[0].TypeAnn)
	}
	if bt, ok := fn.ReturnType.(*ast.BasicType); !ok || bt.Name != "uint" {
		t.Errorf("return type = %#v, want BasicType uint", fn.ReturnType)
	}
	ret := fn.Body[0].(*ast.ReturnStmt)
	lit, ok := ret.Value.(*ast.BinaryExpr).Right.(*ast.UIntLit)
	if !ok || lit.Value != 1024 {
		t.Errorf("right operand = %#v, want UIntLit 1024", ret.Value.(*ast.BinaryExpr).Right)
	}
}

func TestUIntLiteralOverflow(t *testing.T) {
	_, errs := whisker.Parse("x := 18446744073709551616u\n", "p.wsk")
	if len(errs) != 1 {
		t.Fatalf("errs = %v, want one", errs)
	}
}
