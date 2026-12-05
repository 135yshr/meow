package whisker_test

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

// A `{` after the arrow opens a block worth its last expression, unless a dict
// literal follows it: `{}`, or a string and a colon.
func TestMatchArmBodyIsABlockUnlessItIsADict(t *testing.T) {
	tests := []struct {
		name  string
		src   string
		block bool
	}{
		{"a block", "x := match 1 {\n  1 => {\n    y := 2\n    y * 2\n  },\n  _ => 0\n}\n", true},
		{"a block on one line", "x := match 1 { 1 => { 2 }, _ => 0 }\n", true},
		{"an empty dict", "x := match 1 { 1 => {}, _ => { \"a\": 1 } }\n", false},
		{"a dict with a string key", "x := match 1 { 1 => { \"a\": 1 }, _ => { \"b\": 2 } }\n", false},
		{"a dict with its key on the next line", "x := match 1 { 1 => {\n \"a\": 1 }, _ => {} }\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := firstMatch(parseWsk(t, tt.src))
			if m == nil {
				t.Fatal("no match in the tree")
			}
			_, isBlock := m.Arms[0].Body.(*ast.BlockExpr)
			if isBlock != tt.block {
				t.Errorf("first arm is a %T, block = %v, want %v", m.Arms[0].Body, isBlock, tt.block)
			}
		})
	}
}

// A match that ends a function has arms that return, and one that ends a branch
// of an if that ends it does too.
func TestAMatchEndingAFunctionIsReadAsReturningFromEachArm(t *testing.T) {
	for name, src := range map[string]string{
		"the body": "fn f(n Int) Int {\n  match n {\n    0 => 1,\n    _ => f(n - 1)\n  }\n}\n",
		"a branch": "fn f(n Int) Int {\n  if n > 5 { 0 } else {\n    match n {\n      0 => 1,\n      _ => f(n - 1)\n    }\n  }\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			m := firstMatch(parseWsk(t, src))
			if m == nil || !m.Tail {
				t.Fatalf("the match is not read as a return: %#v", m)
			}
			for i, arm := range m.Arms {
				if len(arm.Tail) == 0 {
					t.Fatalf("arm %d has no statements that return", i)
				}
			}
		})
	}
	if m := firstMatch(parseWsk(t, "x := match 1 { 1 => 2, _ => 3 }\n")); m.Tail {
		t.Error("a match bound to a name is a value")
	}
}
