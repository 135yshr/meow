package whisker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

func wantQualified(t *testing.T, where string, te ast.TypeExpr, pkg, name string) {
	t.Helper()
	nt, ok := te.(*ast.NamedType)
	if !ok {
		t.Errorf("%s: got %T, want a NamedType", where, te)
		return
	}
	if nt.Pkg != pkg || nt.Name != name {
		t.Errorf("%s: got %q . %q, want %q . %q", where, nt.Pkg, nt.Name, pkg, name)
	}
}

func TestParsePackageQualifiedTypeEverywhere(t *testing.T) {
	prog := parseOK(t, `import go "net/url"
type Link struct { target url.URL }
fn hostOf(u url.URL, n Int) url.URL { u }
xs List[url.URL] := []
deep Dict[List[url.URL]] := {}
`)
	link := prog.Stmts[1].(*ast.KittyStmt)
	wantQualified(t, "struct field", link.Fields[0].TypeAnn, "url", "URL")
	f := prog.Stmts[2].(*ast.FuncStmt)
	wantQualified(t, "parameter", f.Params[0].TypeAnn, "url", "URL")
	wantQualified(t, "result", f.ReturnType, "url", "URL")
	xs := prog.Stmts[3].(*ast.VarStmt).TypeAnn.(*ast.BasicType)
	wantQualified(t, "type argument", xs.Args[0], "url", "URL")
	deep := prog.Stmts[4].(*ast.VarStmt).TypeAnn.(*ast.BasicType)
	wantQualified(t, "nested type argument", deep.Args[0].(*ast.BasicType).Args[0], "url", "URL")
}

func TestParseDottedTypeKeepsEveryQualifier(t *testing.T) {
	prog := parseOK(t, "fn f(x a.b.C) C { x }\n")
	wantQualified(t, "a.b.C", prog.Stmts[0].(*ast.FuncStmt).Params[0].TypeAnn, "a.b", "C")
}
