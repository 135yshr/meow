package parser_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/token"
)

func firstUpdate(prog *ast.Program) *ast.UpdateExpr {
	for n := range ast.Preorder(prog) {
		if u, ok := n.(*ast.UpdateExpr); ok {
			return u
		}
	}
	return nil
}

func TestRecordUpdateIsReadAsAnUpdate(t *testing.T) {
	prog := parse(t, "nyan u3 = { u | age: u.age + 1, name: \"mike\" }")
	u := firstUpdate(prog)
	if u == nil {
		t.Fatal("no update in the tree")
	}
	if id, ok := u.Base.(*ast.Ident); !ok || id.Name != "u" {
		t.Errorf("base = %T, want u", u.Base)
	}
	if len(u.Fields) != 2 || u.Fields[0].Name != "age" || u.Fields[1].Name != "name" {
		t.Fatalf("fields = %+v, want age and name", u.Fields)
	}
	if _, ok := u.Fields[0].Value.(*ast.BinaryExpr); !ok {
		t.Errorf("age value = %T, want a sum", u.Fields[0].Value)
	}
}

func TestRecordUpdateAcrossLinesAndWithATrailingComma(t *testing.T) {
	prog := parse(t, "nyan u2 = {\n  u |\n  age: 21,\n  name: \"x\",\n}")
	if u := firstUpdate(prog); u == nil || len(u.Fields) != 2 {
		t.Fatalf("update = %+v, want two fields", u)
	}
}

func TestRecordUpdateBaseMayBeAnyExpression(t *testing.T) {
	prog := parse(t, "nyan u2 = { make(1).inner | age: 1 }.age")
	if firstUpdate(prog) == nil {
		t.Fatal("no update in the tree")
	}
}

func TestBasketLiteralsAreStillBaskets(t *testing.T) {
	prog := parse(t, "nyan a = {}\nnyan b = {\"k\": 1, \"j\": 2}")
	if firstUpdate(prog) != nil {
		t.Fatal("a basket was read as an update")
	}
	for _, s := range prog.Stmts {
		if _, ok := s.(*ast.VarStmt).Value.(*ast.MapLit); !ok {
			t.Errorf("value = %T, want a basket", s.(*ast.VarStmt).Value)
		}
	}
}

func TestRecordUpdateInAMatchArmIsParenthesised(t *testing.T) {
	prog := parse(t, "nyan r = peek (1) { 1 => ({ u | age: 2 }), _ => u }")
	if firstUpdate(prog) == nil {
		t.Fatal("no update in the tree")
	}
	// Without parentheses a { after => opens a block, so the bar is an error.
	_, errs := parser.New(lexer.New("nyan r = peek (1) { 1 => { u | age: 2 }, _ => u }", "t.nyan").Tokens()).Parse()
	if len(errs) == 0 {
		t.Error("an update straight after => parsed; the arm's block rule says it is a block")
	}
}

func TestRecordUpdateNeedsAFieldAndANameForIt(t *testing.T) {
	for _, src := range []string{"nyan x = { u | }", "nyan x = { u | 1: 2 }"} {
		if _, errs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse(); len(errs) == 0 {
			t.Errorf("%q parsed", src)
		}
	}
}

func TestComposeIsOneLevelLooserThanThePipe(t *testing.T) {
	// f >> g |=| h is f >> (g |=| h): the pipe binds first.
	prog := parse(t, "nyan x = f >> g |=| h")
	b, ok := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.BinaryExpr)
	if !ok || b.Op != token.COMPOSE_R {
		t.Fatalf("value = %T, want a >> at the top", prog.Stmts[0].(*ast.VarStmt).Value)
	}
	if _, ok := b.Right.(*ast.PipeExpr); !ok {
		t.Errorf("right = %T, want the pipe", b.Right)
	}
}

func TestComposeIsLeftAssociativeAndLooserThanArithmeticAndTighterThanComparison(t *testing.T) {
	prog := parse(t, "nyan x = f >> g << h")
	b := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.BinaryExpr)
	if b.Op != token.COMPOSE_L {
		t.Fatalf("top = %v, want <<", b.Op)
	}
	if l, ok := b.Left.(*ast.BinaryExpr); !ok || l.Op != token.COMPOSE_R {
		t.Errorf("left = %T, want f >> g", b.Left)
	}
	prog = parse(t, "nyan y = a == f >> g")
	if top := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.BinaryExpr); top.Op != token.EQ {
		t.Errorf("top = %v, want == (composition binds tighter)", top.Op)
	}
}

func TestComparisonOperatorsAreNotComposition(t *testing.T) {
	prog := parse(t, "nyan x = 2 > 1\nnyan y = 8 >= 8\nnyan z = 1 < 2")
	for i, op := range []token.TokenType{token.GT, token.GTE, token.LT} {
		if b := prog.Stmts[i].(*ast.VarStmt).Value.(*ast.BinaryExpr); b.Op != op {
			t.Errorf("statement %d: op = %v, want %v", i, b.Op, op)
		}
	}
}
