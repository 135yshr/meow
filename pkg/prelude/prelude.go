// Package prelude holds the types every program has without declaring them:
//
//	Option[T]    = Some(value T) | None
//	Result[T, E] = Ok(value T) | Err(error E)
//
// They are written as the sum types a program could declare itself, and the
// checker puts them before the program (see Inject), so the checker, the code
// generator and the interpreter know them as they know any other sum, with no
// special case. Generated code defines no Go type for a sum: a value is built
// at run time by the variant's name, which is all the prelude needs too.
//
// A program that declares a type of the same name, or a variant of the same
// name, takes the name over: the predeclared type of that name is left out.
// Both dialects share the one set of declarations, since they are the AST and
// have no spelling of their own.
package prelude

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
)

// Names of the predeclared types and variants.
const (
	Option = "Option"
	Result = "Result"
	Some   = "Some"
	None   = "None"
	Ok     = "Ok"
	Err    = "Err"
)

func ident(name string) token.Token { return token.Token{Type: token.IDENT, Literal: name} }

func named(name string) ast.TypeExpr { return &ast.NamedType{Token: ident(name), Name: name} }

func param(name string) ast.TypeParam { return ast.TypeParam{Name: name} }

func variant(name string, fields ...ast.KittyField) ast.KittyVariant {
	return ast.KittyVariant{Token: ident(name), Name: name, Fields: fields}
}

func field(name, typ string) ast.KittyField {
	return ast.KittyField{Name: name, TypeAnn: named(typ)}
}

func option() *ast.KittyStmt {
	return &ast.KittyStmt{
		Token:      ident(Option),
		Name:       Option,
		TypeParams: []ast.TypeParam{param("T")},
		Variants:   []ast.KittyVariant{variant(Some, field("value", "T")), variant(None)},
		Prelude:    true,
	}
}

func result() *ast.KittyStmt {
	return &ast.KittyStmt{
		Token:      ident(Result),
		Name:       Result,
		TypeParams: []ast.TypeParam{param("T"), param("E")},
		Variants:   []ast.KittyVariant{variant(Ok, field("value", "T")), variant(Err, field("error", "E"))},
		Prelude:    true,
	}
}

// Inject puts the predeclared types before the statements of prog, leaving out
// any that the program takes over by declaring a type or a variant of one of
// their names. It does nothing to a program that has had them put in already.
func Inject(prog *ast.Program) {
	if prog == nil {
		return
	}
	declared := map[string]bool{}
	for _, stmt := range prog.Stmts {
		switch s := stmt.(type) {
		case *ast.KittyStmt:
			if s.Prelude {
				return
			}
			declared[s.Name] = true
			for _, v := range s.Variants {
				declared[v.Name] = true
			}
		case *ast.BreedStmt:
			declared[s.Name] = true
		case *ast.CollarStmt:
			declared[s.Name] = true
		case *ast.TrickStmt:
			declared[s.Name] = true
		}
	}
	var decls []ast.Stmt
	for _, k := range []*ast.KittyStmt{option(), result()} {
		taken := declared[k.Name]
		for _, v := range k.Variants {
			taken = taken || declared[v.Name]
		}
		if !taken {
			decls = append(decls, k)
		}
	}
	if len(decls) > 0 {
		prog.Stmts = append(decls, prog.Stmts...)
	}
}

// Declared reports whether a statement is one of the predeclared types.
func Declared(stmt ast.Stmt) bool {
	k, ok := stmt.(*ast.KittyStmt)
	return ok && k.Prelude
}
