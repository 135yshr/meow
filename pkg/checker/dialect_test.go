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

func TestWhiskerHasExactlyFiveConversionsAndSpellsThemCamelCase(t *testing.T) {
	// A snake_case name is pointed at its camelCase spelling, and a conversion
	// that is not one of the five says what to write.
	for name, want := range map[string]string{
		"to_string": "undefined variable to_string; use toString",
		"to_float":  "undefined variable to_float; use toFloat",
		"to_int":    "to_int is not part of Whisker: parseInt(s) reads text, truncate(x) drops the fraction of a Float",
		"to_bytes":  "to_bytes is not part of Whisker",
		"to_runes":  "to_runes is not part of Whisker",
		"int":       "int(v) is gone: write parseInt(s) to read text",
		"float":     "float(v) is gone: write parseFloat(s) to read text",
		"string":    "string(v) is gone: write toString(v)",
	} {
		_, stmt := call(name, intLit(1))
		_, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}})
		if len(errs) == 0 || !strings.Contains(errs[0].Error(), want) {
			t.Errorf("%s: errors %v, want %q", name, errs, want)
		}
	}
	for name, canonical := range map[string]string{
		"toString": "voice", "parseInt": "chew_int", "parseFloat": "chew_float", "truncate": "clip",
	} {
		arg := ast.Expr(&ast.StringLit{Value: "1"})
		switch name {
		case "toString":
			arg = intLit(1)
		case "truncate":
			arg = &ast.FloatLit{Value: 1.5}
		}
		fn, stmt := call(name, arg)
		bound := &ast.VarStmt{Name: "n", Value: stmt.(*ast.ExprStmt).Expr}
		if _, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{bound}}); len(errs) > 0 {
			t.Fatalf("%s: %v", name, errs)
		}
		if fn.Name != canonical {
			t.Errorf("%s reached %q, want the canonical %s", name, fn.Name, canonical)
		}
	}
}

func TestTheSevenConversionsTakeWhatTheyAreFor(t *testing.T) {
	for _, tc := range []struct {
		name string
		arg  ast.Expr
		want string
	}{
		{"parseInt", intLit(1), "parseInt takes a String, but this is Int"},
		{"parseFloat", &ast.FloatLit{Value: 1}, "parseFloat takes a String, but this is Float"},
		{"toFloat", &ast.StringLit{Value: "1"}, "toFloat takes an Int or a UInt, but this is String: to read text, write parseFloat"},
		{"toFloat", &ast.FloatLit{Value: 1}, "toFloat takes an Int or a UInt, but this is Float"},
		{"truncate", intLit(1), "truncate takes a Float, but this is Int"},
	} {
		_, stmt := call(tc.name, tc.arg)
		_, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}})
		if len(errs) == 0 || !strings.Contains(errs[0].Error(), tc.want) {
			t.Errorf("%s: errors %v, want %q", tc.name, errs, tc.want)
		}
	}
	// What they are for is accepted.
	for name, arg := range map[string]ast.Expr{
		"toFloat": intLit(1), "truncate": &ast.FloatLit{Value: 2.5}, "parseInt": &ast.StringLit{Value: "4"}, "parseFloat": &ast.StringLit{Value: "4"},
	} {
		_, stmt := call(name, arg)
		stmt = &ast.VarStmt{Name: "n", Value: stmt.(*ast.ExprStmt).Expr}
		if _, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{stmt}}); len(errs) > 0 {
			t.Errorf("%s: %v", name, errs)
		}
	}
}

func TestWhiskerSpellsCurlAsFoldAndPointsReduceAtIt(t *testing.T) {
	fn, stmt := call("fold", intLit(1), intLit(2), intLit(3))
	stmt = &ast.VarStmt{Name: "_", Value: stmt.(*ast.ExprStmt).Expr}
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
