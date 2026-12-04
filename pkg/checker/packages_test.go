package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

func fetch(path string, isGo bool) *ast.FetchStmt {
	return &ast.FetchStmt{Token: token.Token{Pos: token.Position{Line: 1, Column: 1}}, Path: path, Go: isGo}
}

// Whisker reaches Go's packages directly and has none of meow's own: importing
// one is refused with what to write instead.
func TestWhiskerHasNoneOfMeowsPackages(t *testing.T) {
	for path, want := range map[string]string{
		"file":    `use import go "os"`,
		"http":    `use import go "net/http"`,
		"env":     `use import go "os"`,
		"clock":   `use import go "time"`,
		"random":  `use import go "math/rand/v2"`,
		"json":    `use import go "encoding/json"`,
		"testing": "use assert, assert_eq and assert_not",
		"nope":    `a Go package is imported by its path`,
	} {
		_, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{fetch(path, false)}})
		if len(errs) != 1 || !strings.Contains(errs[0].Error(), `"`+path+`" is not a Whisker package`) || !strings.Contains(errs[0].Error(), want) {
			t.Errorf("import %q: errors %v, want one saying %q", path, errs, want)
		}
	}
	// A Go package is fine, and so is meow's own package in meow.
	if _, errs := checker.NewWithDialect(dialect.Whisker).Check(&ast.Program{Stmts: []ast.Stmt{fetch("os", true)}}); len(errs) > 0 {
		t.Errorf("import go \"os\": %v", errs)
	}
	if _, errs := checker.NewWithDialect(dialect.Meow).Check(&ast.Program{Stmts: []ast.Stmt{fetch("file", false)}}); len(errs) > 0 {
		t.Errorf("meow's nab \"file\": %v", errs)
	}
}
