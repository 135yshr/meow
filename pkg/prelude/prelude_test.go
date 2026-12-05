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
	if got, want := names(prog), []string{"Option", "Result", "Shape"}; !slices.Equal(got, want) {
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

func TestAProgramTakesANameOverByDeclaringTheTypeOrAVariant(t *testing.T) {
	for _, tt := range []struct {
		name string
		decl *ast.KittyStmt
		want []string
	}{
		{"own Option", sum("Option", "Some", "None"), []string{"Result", "Option"}},
		{"own Result", sum("Result", "Fine", "Bad"), []string{"Option", "Result"}},
		{"a None elsewhere", sum("Maybe", "Just", "None"), []string{"Result", "Maybe"}},
		{"an Ok elsewhere", sum("Status", "Ok", "Down"), []string{"Option", "Status"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			prog := &ast.Program{Stmts: []ast.Stmt{tt.decl}}
			prelude.Inject(prog)
			if got := names(prog); !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
