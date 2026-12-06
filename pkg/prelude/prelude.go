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
// The built-in types live under internal names, the shared word with "__" in
// front (__Option, __Some, ...), which no program can declare: the parsers give
// the reserved words of meow (hunt, caught, ...) and the names Whisker's
// program has not declared itself these names, so a program may declare a type
// or a variant called Option, Some or Result of its own, and the built-in one
// is untouched. Messages and printed values say the shared word again (see
// Shared), and a dialect says its own (meow: hunt).
package prelude

import (
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
)

// Prefix opens the internal name of every predeclared type and variant.
const Prefix = "__"

// Names of the predeclared types and variants, as the AST holds them.
const (
	Option = Prefix + "Option"
	Result = Prefix + "Result"
	Some   = Prefix + "Some"
	None   = Prefix + "None"
	Ok     = Prefix + "Ok"
	Err    = Prefix + "Err"
)

// Surface are the words that name the predeclared types and variants in
// Whisker, and the words messages say before a dialect gives its own.
var Surface = []string{"Option", "Result", "Some", "None", "Ok", "Err"}

// Internal is the name the AST holds for a shared word such as Some, or the
// word itself when it names none of the predeclared ones.
func Internal(word string) string {
	for _, w := range Surface {
		if w == word {
			return Prefix + word
		}
	}
	return word
}

// IsInternal reports whether name is the internal name of a predeclared type
// or variant.
func IsInternal(name string) bool {
	word, ok := strings.CutPrefix(name, Prefix)
	return ok && Internal(word) == name
}

// Shared is the shared word for an internal name (__Some is Some), and name
// itself for any other.
func Shared(name string) string {
	if IsInternal(name) {
		return name[len(Prefix):]
	}
	return name
}

func ident(name string) token.Token { return token.Token{Type: token.IDENT, Literal: name} }

func named(name string) ast.TypeExpr { return &ast.NamedType{Token: ident(name), Name: name} }

func param(name string) ast.TypeParam { return ast.TypeParam{Name: name} }

func variant(name string, fields ...ast.KittyField) ast.KittyVariant {
	return ast.KittyVariant{Token: ident(name), Name: name, Fields: fields}
}

func field(name, typ string) ast.KittyField {
	switch typ {
	case "int", "string", "float", "bool":
		return ast.KittyField{Name: name, TypeAnn: &ast.BasicType{Token: ident(typ), Name: typ}}
	}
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

// Inject puts the predeclared types before the statements of prog. It does
// nothing to a program that has had them put in already.
func Inject(prog *ast.Program) {
	if prog == nil {
		return
	}
	decls := []ast.Stmt{option(), result()}
	for _, stmt := range prog.Stmts {
		if s, ok := stmt.(*ast.KittyStmt); ok && s.Prelude {
			return
		}
	}
	prog.Stmts = append(decls, prog.Stmts...)
}

// Declared reports whether a statement is one of the predeclared types.
func Declared(stmt ast.Stmt) bool {
	k, ok := stmt.(*ast.KittyStmt)
	return ok && k.Prelude
}
