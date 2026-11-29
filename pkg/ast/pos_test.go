package ast_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
)

// A member access starts where what it is read from starts, not at the dot. A
// call to `strconv.atoi("x")` is reported at the start of the statement.
func TestMemberExprStartsAtItsObject(t *testing.T) {
	obj := &ast.Ident{Token: token.Token{Pos: token.Position{Line: 3, Column: 1}}, Name: "strconv"}
	dot := token.Token{Pos: token.Position{Line: 3, Column: 8}}
	m := &ast.MemberExpr{Token: dot, Object: obj, Member: "atoi"}
	call := &ast.CallExpr{Fn: m}

	if got := m.Pos(); got.Column != 1 {
		t.Errorf("member at column %d, want 1", got.Column)
	}
	if got := call.Pos(); got.Column != 1 {
		t.Errorf("call at column %d, want 1", got.Column)
	}
}
