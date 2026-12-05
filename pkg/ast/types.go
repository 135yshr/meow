package ast

import "github.com/135yshr/meow/pkg/token"

// TypeExpr represents a type annotation in the AST.
type TypeExpr interface {
	Node
	typeExprTag()
}

// BasicType represents a type keyword (int, float, string, bool, furball, litter).
type BasicType struct {
	Token token.Token
	Name  string // "int", "float", "string", "bool", "furball", "litter"
	// Args are the type arguments written in brackets after the name: only
	// litter and basket take them, `litter[int]`. Empty for a bare name.
	Args []TypeExpr
}

func (n *BasicType) Pos() token.Position { return n.Token.Pos }
func (n *BasicType) nodeTag()            {}
func (n *BasicType) typeExprTag()        {}

// NamedType represents a user-defined type name (e.g. UserId, Nickname).
type NamedType struct {
	Token token.Token
	Name  string
	// Args are the type arguments of a generic type, `Option[int]`, or empty
	// for a bare name (which is also how a type parameter is named).
	Args []TypeExpr
}

func (n *NamedType) Pos() token.Position { return n.Token.Pos }
func (n *NamedType) nodeTag()            {}
func (n *NamedType) typeExprTag()        {}

// FuncTypeExpr represents a function type, written the way a lambda's head is:
// paw(int, string) bool. The return type may be left out, as it may on a
// lambda, and is then unknown.
type FuncTypeExpr struct {
	// Token is the paw keyword token.
	Token token.Token
	// Params is the list of parameter types.
	Params []TypeExpr
	// Return is the return type, or nil when it is left out.
	Return TypeExpr
	// Effect is true for a function type written with the effect marker
	// (meow: pounce paw(int) int, whisker: effect fn(int) int).
	Effect bool
}

func (n *FuncTypeExpr) Pos() token.Position { return n.Token.Pos }
func (n *FuncTypeExpr) nodeTag()            {}
func (n *FuncTypeExpr) typeExprTag()        {}

// ResultType is the result a function declares when it may fail:
// `int | error` (meow: `int | furball`), or `int | ParseError`. It is written
// only where a function's result type is, and its right-hand side holds
// exactly one error type.
//
// A function that may fail and returns no value on success is written with
// the error type alone, as a BasicType: `fn validate(x int) error`.
type ResultType struct {
	// Token is the | token.
	Token token.Token
	// Value is the type of the value returned on success.
	Value TypeExpr
	// Err is the one error type on the right: error / furball, or a type the
	// program defined. It is a BasicType "furball" or a NamedType; the checker
	// refuses any other.
	Err TypeExpr
}

func (n *ResultType) Pos() token.Position { return n.Token.Pos }
func (n *ResultType) nodeTag()            {}
func (n *ResultType) typeExprTag()        {}

// Param represents a function parameter with optional type annotation.
type Param struct {
	Name    string
	TypeAnn TypeExpr // nil = no type annotation
	// Pos is the position of the parameter name.
	Pos token.Position
}

// TypeParam is one type parameter of a generic declaration: the `T` in
// `meow id[T](x T) T`, or `T ordered` with a constraint.
type TypeParam struct {
	Name string
	// Constraint is "comparable", "ordered", or "" for none. Both words are
	// contextual: they mean something only in this position.
	Constraint string
	// Pos is the position of the parameter's name.
	Pos token.Position
}
