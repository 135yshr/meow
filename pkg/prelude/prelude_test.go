package prelude_test

import (
	"slices"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/token"
)

func names(prog *ast.Program) []string {
	var out []string
	for _, s := range prog.Stmts {
		if k, ok := s.(*ast.KittyStmt); ok {
			out = append(out, k.Name)
		}
	}
	return out
}

func sum(name string, variants ...string) *ast.KittyStmt {
	k := &ast.KittyStmt{Token: token.Token{Literal: name}, Name: name}
	for _, v := range variants {
		k.Variants = append(k.Variants, ast.KittyVariant{Name: v})
	}
	return k
}

func TestInjectPutsOptionAndResultBeforeTheProgram(t *testing.T) {
	prog := &ast.Program{Stmts: []ast.Stmt{sum("Shape", "Dot")}}
	prelude.Inject(prog)
	if got, want := names(prog), []string{"__Option", "__Result", "Shape"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if !prelude.Declared(prog.Stmts[0]) || prelude.Declared(prog.Stmts[2]) {
		t.Errorf("only the predeclared statements are marked")
	}
}

func TestInjectIsIdempotent(t *testing.T) {
	prog := &ast.Program{}
	prelude.Inject(prog)
	prelude.Inject(prog)
	if got := names(prog); len(got) != 2 {
		t.Fatalf("got %v, want each once", got)
	}
}

// The built-in types have names no program can declare, so a program that
// declares an Option, a Result or a variant called Some leaves them alone.
func TestAProgramMayDeclareTheWordsTheBuiltinsAreSpelledWith(t *testing.T) {
	prog := &ast.Program{Stmts: []ast.Stmt{sum("Option", "Some", "None"), sum("Result", "Ok", "Err")}}
	prelude.Inject(prog)
	want := []string{"__Option", "__Result", "Option", "Result"}
	if got := names(prog); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestInternalAndSharedNames(t *testing.T) {
	for _, w := range prelude.Surface {
		in := prelude.Internal(w)
		if in == w || !prelude.IsInternal(in) || prelude.Shared(in) != w {
			t.Errorf("%s: internal %q, shared %q", w, in, prelude.Shared(in))
		}
	}
	for _, name := range []string{"Shape", "__Other", "Option"} {
		if prelude.IsInternal(name) || prelude.Shared(name) != name || prelude.Internal(name) != name && name != "Option" {
			t.Errorf("%s is not an internal name", name)
		}
	}
}

func TestInjectDeclaresOnlyOptionAndResult(t *testing.T) {
	prog := &ast.Program{Stmts: []ast.Stmt{
		&ast.FetchStmt{Path: "clock"},
		&ast.FetchStmt{Path: "os", Go: true},
		sum("Shape", "Dot"),
	}}
	prelude.Inject(prog)
	want := []string{"__Option", "__Result", "Shape"}
	if got := names(prog); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
