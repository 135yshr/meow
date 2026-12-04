package parser_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

func parseErrorText(src string) string {
	_, errs := parser.New(lexer.New(src, "test.nyan").Tokens()).Parse()
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error())
		b.WriteString("\n")
	}
	return b.String()
}

// After a handler block the catch expression ends: only another ~> may follow
// (#238).
func TestTailHandlerEndsTheCatchExpression(t *testing.T) {
	for _, src := range []string{
		"f() ~> err { 1 } + 100",
		"nyan x = f() ~> err { 1 } * 2",
		"f() ~> err { 1 }(\"x\")",
		"f() ~> err { 1 }.f",
		"f() ~> err { 1 }[0]",
		"f() ~> err { 1 } |=| g()",
		"f() ~> err { 1 }\n  |=| g()",
		"f() ~> err { 1 } == 1",
	} {
		if got := parseErrorText(src); !strings.Contains(got, "parenthes") {
			t.Errorf("%q: errors %q should tell the user to parenthesise", src, got)
		}
	}
	for _, src := range []string{
		"(f() ~> err { 1 }) + 100",
		"f() ~> err { 1 } ~> 5",
		"f() ~> err { 1 }\nnya(2)",
		"f() ~> 1 + 100",
	} {
		if got := parseErrorText(src); got != "" {
			t.Errorf("%q: %s", src, got)
		}
	}
	ce := catchOf(t, "f() ~> err { 1 } ~> 5")
	if _, ok := ce.Left.(*ast.CatchExpr); !ok || ce.Right == nil {
		t.Errorf("chain read as %+v", ce)
	}
}

// A contract clause is a header: the brace after the name starts the body.
func TestTailInAContractClauseReadsADefaultValue(t *testing.T) {
	for _, kw := range []string{"beg", "vow"} {
		src := "trill meow f(n int) int " + kw + " n > 0 ~> ok {\n  n\n}"
		prog := parse(t, src)
		fn := prog.Stmts[0].(*ast.FuncStmt)
		clause := fn.Requires
		if kw == "vow" {
			clause = fn.Ensures
		}
		ce, ok := clause[0].(*ast.CatchExpr)
		if !ok || ce.Right == nil || ce.Handler != nil || len(fn.Body) == 0 {
			t.Errorf("%s: read as %+v with body %v", kw, clause[0], fn.Body)
		}
	}
	if got := parseErrorText("trill meow f(n int) int beg (n > 0 ~> ok { true }) {\n  n\n}"); got != "" {
		t.Errorf("parenthesised handler: %s", got)
	}
	if got := parseErrorText("trill meow f(n int) int beg g(n > 0 ~> ok { true }) {\n  n\n}"); got != "" {
		t.Errorf("handler in a call: %s", got)
	}
}
