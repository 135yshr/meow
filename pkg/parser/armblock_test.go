package parser_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

func firstMatch(prog *ast.Program) *ast.MatchExpr {
	for n := range ast.Preorder(prog) {
		if m, ok := n.(*ast.MatchExpr); ok {
			return m
		}
	}
	return nil
}

// A `{` after the arrow opens a block worth its last expression, unless a basket
// literal follows it: `{}`, or a string and a colon.
func TestPeekArmBodyIsABlockUnlessItIsABasket(t *testing.T) {
	tests := []struct {
		name  string
		src   string
		block bool
	}{
		{"a block", "nya(peek(1) { 1 => {\n nyan y = 2\n y * 2\n }, _ => 0 })", true},
		{"a block on one line", "nya(peek(1) { 1 => { 2 }, _ => 0 })", true},
		{"a block of a name", "nya(peek(1) { 1 => { y }, _ => 0 })", true},
		{"an empty basket", "nya(peek(1) { 1 => {}, _ => { \"a\": 1 } })", false},
		{"a basket with a string key", "nya(peek(1) { 1 => { \"a\": 1 }, _ => { \"b\": 2 } })", false},
		{"a basket with its key on the next line", "nya(peek(1) { 1 => {\n \"a\": 1 }, _ => {} })", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog := parse(t, tt.src)
			m := firstMatch(prog)
			if m == nil {
				t.Fatal("no peek in the tree")
			}
			_, isBlock := m.Arms[0].Body.(*ast.BlockExpr)
			if isBlock != tt.block {
				t.Errorf("first arm is a %T, block = %v, want %v", m.Arms[0].Body, isBlock, tt.block)
			}
		})
	}
}

func TestPeekArmBlockHoldsItsStatements(t *testing.T) {
	prog := parse(t, "nya(peek(1) { 1 => {\n nyan y = 2\n y * 2\n }, _ => 0 })")
	b, ok := firstMatch(prog).Arms[0].Body.(*ast.BlockExpr)
	if !ok || len(b.Stmts) != 2 {
		t.Fatalf("got %#v, want a block of two statements", firstMatch(prog).Arms[0].Body)
	}
	if _, ok := b.Stmts[1].(*ast.ExprStmt); !ok {
		t.Errorf("the block ends in %T, want the expression it gives", b.Stmts[1])
	}
}

// A peek that is the last thing a function does has arms that return, so what an
// arm ends in is in tail position.
func TestAPeekEndingAFunctionIsReadAsReturningFromEachArm(t *testing.T) {
	prog := parse(t, "meow f(n int) int {\n  peek(n) {\n    0 => 1,\n    _ => {\n      nyan k = n\n      k\n    }\n  }\n}")
	m := firstMatch(prog)
	if m == nil || !m.Tail {
		t.Fatalf("the peek is not read as a return: %#v", m)
	}
	for i, arm := range m.Arms {
		if len(arm.Tail) == 0 {
			t.Fatalf("arm %d has no statements that return", i)
		}
		if _, ok := arm.Tail[len(arm.Tail)-1].(*ast.ReturnStmt); !ok {
			t.Errorf("arm %d ends in %T, want a return", i, arm.Tail[len(arm.Tail)-1])
		}
	}
	// One that is only a value is not a return.
	prog = parse(t, "nyan x = peek(1) { 1 => 2, _ => 3 }")
	if firstMatch(prog).Tail {
		t.Error("a peek bound to a name is a value")
	}
}
