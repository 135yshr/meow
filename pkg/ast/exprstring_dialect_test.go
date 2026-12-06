package ast_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

// firstRequires parses a program and answers the first clause of its first
// function.
func firstRequires(t *testing.T, d *dialect.Dialect, src string) ast.Expr {
	t.Helper()
	var prog *ast.Program
	var errs []*parser.ParseError
	if d == dialect.Whisker {
		prog, errs = whisker.Parse(src, "t.wsk")
	} else {
		prog, errs = parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
	}
	if len(errs) > 0 {
		t.Fatalf("parse errors: %v", errs)
	}
	fn := prog.Stmts[0].(*ast.FuncStmt)
	if len(fn.Requires) == 0 {
		t.Fatal("no clause")
	}
	return fn.Requires[0]
}

// A clause is quoted in the program's own words, and a builtin has a spelling
// of its own in each dialect: Whisker's filter is meow's picky.
func TestAClauseNamesBuiltinsInTheDialectsSpelling(t *testing.T) {
	tests := []struct {
		d    *dialect.Dialect
		src  string
		want string
	}{
		{dialect.Whisker, "fn f(xs List) Int\n  requires len(filter(xs, fn(x) { x > 0 })) > 1\n{\n  return 1\n}\n",
			"len(filter(xs, …)) > 1"},
		{dialect.Whisker, "fn f(xs List) Int\n  requires contains(xs, 1) && len(map(xs, fn(x) { x })) > 0\n{\n  return 1\n}\n",
			"contains(xs, 1) && len(map(xs, …)) > 0"},
		{dialect.Whisker, "fn f(xs List) Int\n  requires xs |> len > 0\n{\n  return 1\n}\n",
			"(xs |> len) > 0"},
		{dialect.Meow, "meow f(xs litter) int\n  beg len(picky(xs, paw(x) { x > 0 })) > 1\n{\n  bring 1\n}\n",
			"len(picky(xs, …)) > 1"},
		{dialect.Meow, "meow f(xs litter) int\n  beg whiff(xs, 1)\n{\n  bring 1\n}\n",
			"whiff(xs, 1)"},
	}
	for _, tt := range tests {
		if got := ast.ExprStringIn(firstRequires(t, tt.d, tt.src), tt.d); got != tt.want {
			t.Errorf("%s: clause = %q, want %q", tt.d.Name, got, tt.want)
		}
	}
}
