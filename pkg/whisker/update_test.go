package whisker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/whisker"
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
	prog := parseWsk(t, "u3 := { u | age: u.age + 1, name: \"mike\" }\n")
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
}

func TestRecordUpdateAcrossLinesAndWithATrailingComma(t *testing.T) {
	prog := parseWsk(t, "u2 := {\n  u |\n  age: 21,\n  name: \"x\",\n}\n")
	if u := firstUpdate(prog); u == nil || len(u.Fields) != 2 {
		t.Fatalf("update = %+v, want two fields", u)
	}
}

func TestRecordUpdateDoesNotDisturbDictsOrResultTypes(t *testing.T) {
	prog := parseWsk(t, "a := {}\nb := { \"k\": 1 }\nfn f(x Int) Result[Int, String] { Ok(x) }\n")
	if firstUpdate(prog) != nil {
		t.Fatal("something was read as an update")
	}
	if _, ok := prog.Stmts[1].(*ast.VarStmt).Value.(*ast.MapLit); !ok {
		t.Errorf("value = %T, want a dict", prog.Stmts[1].(*ast.VarStmt).Value)
	}
}

func TestRecordUpdateInAMatchArmIsParenthesised(t *testing.T) {
	if firstUpdate(parseWsk(t, "r := match 1 { 1 => ({ u | age: 2 }), _ => u }\n")) == nil {
		t.Fatal("no update in the tree")
	}
	if _, errs := whisker.Parse("r := match 1 { 1 => { u | age: 2 }, _ => u }\n", "p.wsk"); len(errs) == 0 {
		t.Error("an update straight after => parsed; the arm's block rule says it is a block")
	}
}

func TestRecordUpdateNeedsAFieldAndANameForIt(t *testing.T) {
	for _, src := range []string{"x := { u | }\n", "x := { u | 1: 2 }\n"} {
		if _, errs := whisker.Parse(src, "p.wsk"); len(errs) == 0 {
			t.Errorf("%q parsed", src)
		}
	}
}

func TestComposeIsOneLevelLooserThanThePipe(t *testing.T) {
	prog := parseWsk(t, "x := f >> g |> h\n")
	b, ok := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.BinaryExpr)
	if !ok || b.Op != token.COMPOSE_R {
		t.Fatalf("value = %T, want a >> at the top", prog.Stmts[0].(*ast.VarStmt).Value)
	}
	if _, ok := b.Right.(*ast.PipeExpr); !ok {
		t.Errorf("right = %T, want the pipe", b.Right)
	}
}

func TestComposeIsLeftAssociativeAndTighterThanComparison(t *testing.T) {
	prog := parseWsk(t, "x := f >> g << h\ny := a == f >> g\n")
	b := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.BinaryExpr)
	if l, ok := b.Left.(*ast.BinaryExpr); b.Op != token.COMPOSE_L || !ok || l.Op != token.COMPOSE_R {
		t.Errorf("f >> g << h is %v over %T, want (f >> g) << h", b.Op, b.Left)
	}
	if top := prog.Stmts[1].(*ast.VarStmt).Value.(*ast.BinaryExpr); top.Op != token.EQ {
		t.Errorf("top = %v, want ==", top.Op)
	}
}

func TestComparisonOperatorsAreNotComposition(t *testing.T) {
	prog := parseWsk(t, "x := 2 > 1\ny := 8 >= 8\nz := 1 < 2\n")
	for i, op := range []token.TokenType{token.GT, token.GTE, token.LT} {
		if b := prog.Stmts[i].(*ast.VarStmt).Value.(*ast.BinaryExpr); b.Op != op {
			t.Errorf("statement %d: op = %v, want %v", i, b.Op, op)
		}
	}
}
