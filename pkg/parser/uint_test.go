package parser_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

func TestUIntLiteralParses(t *testing.T) {
	prog := parse(t, `nyan x = 18446744073709551615u`)
	lit, ok := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.UIntLit)
	if !ok {
		t.Fatalf("expected UIntLit, got %T", prog.Stmts[0].(*ast.VarStmt).Value)
	}
	if lit.Value != 18446744073709551615 {
		t.Errorf("value = %d", lit.Value)
	}
}

func TestUIntLiteralOverflow(t *testing.T) {
	_, errs := parser.New(lexer.New(`nyan x = 18446744073709551616u`, "t.nyan").Tokens()).Parse()
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "overflows uint") {
		t.Fatalf("errs = %v, want one 'overflows uint'", errs)
	}
}

func TestUIntTypeWord(t *testing.T) {
	prog := parse(t, `meow f(a uint) uint { bring a }`)
	fn := prog.Stmts[0].(*ast.FuncStmt)
	if bt, ok := fn.Params[0].TypeAnn.(*ast.BasicType); !ok || bt.Name != "uint" {
		t.Errorf("param type = %#v, want BasicType uint", fn.Params[0].TypeAnn)
	}
	if bt, ok := fn.ReturnType.(*ast.BasicType); !ok || bt.Name != "uint" {
		t.Errorf("return type = %#v, want BasicType uint", fn.ReturnType)
	}
}
