package parser_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

// () is the unit value, and a call with no arguments is still a call.
func TestUnitLiteral(t *testing.T) {
	prog := parse(t, "nyan u = ()\nnyan f = paw() { 1 }\nnya(f())\nmeow g() {\n  bring ()\n}\n")
	if _, ok := prog.Stmts[0].(*ast.VarStmt).Value.(*ast.UnitLit); !ok {
		t.Errorf("() is %#v, want a unit literal", prog.Stmts[0].(*ast.VarStmt).Value)
	}
	lam, ok := prog.Stmts[1].(*ast.VarStmt).Value.(*ast.LambdaExpr)
	if !ok || len(lam.Params) != 0 {
		t.Errorf("paw() is %#v, want a lambda with no parameters", prog.Stmts[1].(*ast.VarStmt).Value)
	}
	call := prog.Stmts[2].(*ast.ExprStmt).Expr.(*ast.CallExpr).Args[0]
	if c, ok := call.(*ast.CallExpr); !ok || len(c.Args) != 0 {
		t.Errorf("f() is %#v, want a call with no arguments", call)
	}
}

// catnap is reserved so that writing it is told what replaced it.
func TestCatnapIsRetired(t *testing.T) {
	for _, src := range []string{"nyan x = catnap\n", "catnap\n", "nya(catnap)\n", "meow f() furball {\n  bring catnap\n}\n"} {
		got := parseErrorText(src)
		if !strings.Contains(got, "catnap is gone: use missed (a hunt) for a missing value, or () for unit") {
			t.Errorf("%q: got %q", src, got)
		}
	}
}

// The cat words for the built-in sums parse, and the old spellings name the
// word that replaced them.
func TestCatWordSums(t *testing.T) {
	for _, src := range []string{
		"nyan a = landed(3)\nnyan b = missed\nnyan c = caught(1)\nnyan d = tumbled(\"x\")\n",
		"meow f() landing[int, string] {\n  landed(1)\n}\nmeow g() hunt[int] {\n  missed\n}\n",
		"nya(peek(caught(1)) { caught(n) => n, missed => 0 })\n",
	} {
		if got := parseErrorText(src); got != "" {
			t.Errorf("%q: unexpected errors %q", src, got)
		}
	}
	for old, want := range map[string]string{
		"nyan a = Ok(1)\n":   "write landed",
		"nyan a = Err(1)\n":  "write tumbled",
		"nyan a = Some(1)\n": "write caught",
		"nyan a = None\n":    "write missed",
	} {
		if got := parseErrorText(old); !strings.Contains(got, want) {
			t.Errorf("%q: got %q, want it to say %q", old, got, want)
		}
	}
}
