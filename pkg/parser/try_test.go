package parser_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

// `e ? f` is infix when a function follows on the same line, and `e?` is
// postfix at the end of an expression.
func TestQuestionMarkIsInfixOrPostfix(t *testing.T) {
	for _, tt := range []struct {
		src     string
		mapped  bool
		mapType string
	}{
		{"nyan x = a?\n", false, ""},
		{"nyan x = a ? Wrap\n", true, "*ast.Ident"},
		{"nyan x = parse(s) ? paw() { Bad(s) }\n", true, "*ast.LambdaExpr"},
		{"nyan x = a ? errors.Wrap\n", true, "*ast.MemberExpr"},
	} {
		prog := parse(t, tt.src)
		try, ok := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.TryExpr)
		if !ok {
			t.Errorf("%q: value is %T, want a TryExpr", tt.src, prog.Stmts[0].(*ast.VarStmt).Value)
			continue
		}
		if (try.Map != nil) != tt.mapped {
			t.Errorf("%q: Map = %v, want mapped %v", tt.src, try.Map, tt.mapped)
		}
		if tt.mapped {
			if got := typeName(try.Map); got != tt.mapType {
				t.Errorf("%q: Map is %s, want %s", tt.src, got, tt.mapType)
			}
		}
	}
}

func typeName(x any) string {
	switch x.(type) {
	case *ast.Ident:
		return "*ast.Ident"
	case *ast.LambdaExpr:
		return "*ast.LambdaExpr"
	case *ast.MemberExpr:
		return "*ast.MemberExpr"
	}
	return "other"
}
