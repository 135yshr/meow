package checker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

func fetch(path string, isGo bool) *ast.FetchStmt {
	return &ast.FetchStmt{Token: token.Token{Pos: token.Position{Line: 1, Column: 1}}, Path: path, Go: isGo}
}

// meow's own packages are imported without errors.
func TestMeowImportsItsOwnPackages(t *testing.T) {
	if _, errs := checker.NewWithDialect(dialect.Meow).Check(&ast.Program{Stmts: []ast.Stmt{fetch("clock", false)}}); len(errs) > 0 {
		t.Errorf("meow's nab \"clock\": %v", errs)
	}
}
