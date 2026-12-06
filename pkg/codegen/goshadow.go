package codegen

import (
	"fmt"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// checkGoImportShadowing refuses a parameter named like a `nab go` package.
//
// A selector on such a name is a call into the package wherever it is written,
// since nothing here tracks what a name is bound to in a given body. A
// parameter called url in a program that imported net/url would have had
// `url.hostname()` read as the package's, and the build failed on a generated
// name nobody wrote. Saying so where the parameter is, and how to get out of
// it, is what a program needs.
func (g *Generator) checkGoImportShadowing(prog *ast.Program) error {
	imported := g.goImportPaths(prog)
	if len(imported) == 0 {
		return nil
	}
	var found error
	check := func(pos token.Position, params []ast.Param) {
		for _, p := range params {
			if path, ok := imported[p.Name]; ok && found == nil {
				if g.dialect != nil && g.dialect != dialect.Meow {
					found = fmt.Errorf("%s: error: parameter '%s' shadows imported package %q; use an alias to rename the import (e.g., import go %s_pkg %q)",
						pos, p.Name, path, p.Name, path)
				} else {
					found = fmt.Errorf("%s: Hiss! parameter '%s' shadows imported package %q; use tag to rename the import (e.g., nab go %q tag %s_pkg), nya~",
						pos, p.Name, path, path, p.Name)
				}
			}
		}
	}
	for n := range ast.Preorder(prog) {
		switch n := n.(type) {
		case *ast.FuncStmt:
			check(n.Token.Pos, n.Params)
		case *ast.LambdaExpr:
			check(n.Token.Pos, n.Params)
		}
	}
	return found
}

// goImportPaths names the program's `nab go` packages, by the name each is
// called, with the path each is imported from.
func (g *Generator) goImportPaths(prog *ast.Program) map[string]string {
	out := make(map[string]string)
	for _, stmt := range prog.Stmts {
		if fs, ok := stmt.(*ast.FetchStmt); ok && fs.Go {
			if name := fs.Name(); name != "" {
				out[name] = fs.Path
			}
		}
	}
	return out
}
