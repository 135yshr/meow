package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// call builds `name(args...)` as a statement, the way any dialect's parser
// would hand it to the checker.
func call(name string, args ...ast.Expr) (*ast.Ident, ast.Stmt) {
	fn := &ast.Ident{Token: token.Token{Type: token.IDENT, Literal: name, Pos: token.Position{Line: 1, Column: 1}}, Name: name}
	expr := &ast.CallExpr{Fn: fn, Args: args}
	return fn, &ast.ExprStmt{Expr: expr}
}

func intLit(v int64) ast.Expr { return &ast.IntLit{Value: v} }

func TestADialectsBuiltinNameReachesTheCanonicalBuiltin(t *testing.T) {
	fn, stmt := call("print", intLit(1))
	info, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}})
	if len(errs) > 0 {
		t.Fatalf("errors: %v", errs)
	}
	if fn.Name != "nya" {
		t.Errorf("print reached %q, want it rewritten to the canonical nya", fn.Name)
	}
	_ = info
}

func TestADialectsBuiltinIsCheckedUnderItsCanonicalArity(t *testing.T) {
	_, stmt := call("map", intLit(1))
	_, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}})
	if len(errs) == 0 || !strings.Contains(errs[0].Error(), "map requires 2 argument(s), got 1") {
		t.Errorf("errors %v, want map's arity reported under its own name", errs)
	}
}

func TestACanonicalNameIsNotABuiltinInADialectThatRenamesIt(t *testing.T) {
	_, stmt := call("nya", intLit(1))
	_, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}})
	if len(errs) == 0 || !strings.Contains(errs[0].Error(), "undefined variable nya") {
		t.Errorf("errors %v, want nya undefined in Whisker", errs)
	}
}

func TestMeowNamesAreLeftAsTheyAre(t *testing.T) {
	fn, stmt := call("nya", intLit(1))
	if _, errs := checker.NewWithDialect(dialect.Meow).Check(&ast.Program{Stmts: []ast.Stmt{stmt}}); len(errs) > 0 {
		t.Fatalf("errors: %v", errs)
	}
	if fn.Name != "nya" {
		t.Errorf("nya became %q", fn.Name)
	}
}

func TestWhiskerConvertsByATypesNameAndHasNoToStar(t *testing.T) {
	for _, name := range []string{"to_string", "to_int", "to_float"} {
		_, stmt := call(name, intLit(1))
		_, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}})
		want := "undefined variable " + name + "; use " + strings.TrimPrefix(name, "to_")
		if len(errs) == 0 || !strings.Contains(errs[0].Error(), want) {
			t.Errorf("%s: errors %v, want %q", name, errs, want)
		}
	}
	fn, stmt := call("string", intLit(1))
	if _, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}}); len(errs) > 0 {
		t.Fatalf("string(1): %v", errs)
	}
	if fn.Name != "to_string" {
		t.Errorf("string reached %q, want the canonical to_string", fn.Name)
	}
}

func TestAWhiskerNumericConversionTakesAString(t *testing.T) {
	for _, name := range []string{"int", "float", "uint8"} {
		// Text may not be a number, so the conversion is handled.
		_, stmt := call(name, &ast.StringLit{Value: "42"})
		es := stmt.(*ast.ExprStmt)
		es.Expr = &ast.CatchExpr{Left: es.Expr, Right: intLit(0)}
		if _, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}}); len(errs) > 0 {
			t.Errorf("%s(\"42\"): %v", name, errs)
		}
	}
	_, stmt := call("int", &ast.BoolLit{Value: true})
	if _, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}}); len(errs) > 0 {
		t.Errorf("int(true): %v, want 1 as to_int gives", errs)
	}
	_, stmt = call("float", &ast.BoolLit{Value: true})
	if _, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}}); len(errs) == 0 {
		t.Error("float(true) checked, want it refused as to_float refuses it")
	}
}

func TestWhiskerSpellsCurlAsFoldAndPointsReduceAtIt(t *testing.T) {
	fn, stmt := call("fold", intLit(1), intLit(2), intLit(3))
	if _, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}}); len(errs) > 0 {
		t.Fatalf("fold: %v", errs)
	}
	if fn.Name != "curl" {
		t.Errorf("fold reached %q, want the canonical curl", fn.Name)
	}
	_, stmt = call("reduce", intLit(1), intLit(2), intLit(3))
	_, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}})
	if len(errs) == 0 || !strings.Contains(errs[0].Error(), "reduce is now fold") {
		t.Errorf("reduce: errors %v, want a pointer at fold", errs)
	}
}
