package ast

import (
	"strings"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// Node is the interface for all AST nodes.
type Node interface {
	Pos() token.Position
	nodeTag()
}

// Expr nodes produce a value.
type Expr interface {
	Node
	exprTag()
}

// Stmt nodes perform an action.
type Stmt interface {
	Node
	stmtTag()
}

// Program is the root AST node.
type Program struct {
	// Stmts is the list of top-level statements.
	Stmts []Stmt
}

func (p *Program) Pos() token.Position {
	if len(p.Stmts) > 0 {
		return p.Stmts[0].Pos()
	}
	return token.Position{}
}
func (p *Program) nodeTag() {}

// --- Expressions ---

// IntLit represents an integer literal.
type IntLit struct {
	// Token is the source token.
	Token token.Token
	// Value is the parsed integer value.
	Value int64
}

func (n *IntLit) Pos() token.Position { return n.Token.Pos }
func (n *IntLit) nodeTag()            {}
func (n *IntLit) exprTag()            {}

// FloatLit represents a floating-point literal.
type FloatLit struct {
	// Token is the source token.
	Token token.Token
	// Value is the parsed float value.
	Value float64
}

func (n *FloatLit) Pos() token.Position { return n.Token.Pos }
func (n *FloatLit) nodeTag()            {}
func (n *FloatLit) exprTag()            {}

// StringLit represents a string literal.
type StringLit struct {
	// Token is the source token.
	Token token.Token
	// Value is the string content without quotes.
	Value string
}

func (n *StringLit) Pos() token.Position { return n.Token.Pos }
func (n *StringLit) nodeTag()            {}
func (n *StringLit) exprTag()            {}

// BoolLit represents a boolean literal (yarn/hairball).
type BoolLit struct {
	// Token is the source token.
	Token token.Token
	// Value is true for yarn, false for hairball.
	Value bool
}

func (n *BoolLit) Pos() token.Position { return n.Token.Pos }
func (n *BoolLit) nodeTag()            {}
func (n *BoolLit) exprTag()            {}

// UnitLit represents a nil literal (catnap).
type UnitLit struct {
	// Token is the source token.
	Token token.Token
}

func (n *UnitLit) Pos() token.Position { return n.Token.Pos }
func (n *UnitLit) nodeTag()            {}
func (n *UnitLit) exprTag()            {}

// Ident represents an identifier.
type Ident struct {
	// Token is the source token.
	Token token.Token
	// Name is the identifier name.
	Name string
}

func (n *Ident) Pos() token.Position { return n.Token.Pos }
func (n *Ident) nodeTag()            {}
func (n *Ident) exprTag()            {}

// UnaryExpr represents a unary operation (e.g. -x, !x).
type UnaryExpr struct {
	// Token is the operator token.
	Token token.Token
	// Op is the operator type (MINUS or NOT).
	Op token.TokenType
	// Right is the operand expression.
	Right Expr
}

func (n *UnaryExpr) Pos() token.Position { return n.Token.Pos }
func (n *UnaryExpr) nodeTag()            {}
func (n *UnaryExpr) exprTag()            {}

// BinaryExpr represents a binary operation (e.g. a + b).
type BinaryExpr struct {
	// Token is the operator token.
	Token token.Token
	// Op is the operator type.
	Op token.TokenType
	// Left is the left-hand operand.
	Left Expr
	// Right is the right-hand operand.
	Right Expr
}

func (n *BinaryExpr) Pos() token.Position { return n.Token.Pos }
func (n *BinaryExpr) nodeTag()            {}
func (n *BinaryExpr) exprTag()            {}

// CallExpr represents a function call (e.g. greet(name)).
type CallExpr struct {
	// Token is the opening parenthesis token.
	Token token.Token
	// Fn is the function being called.
	Fn Expr
	// Args is the list of arguments.
	Args []Expr
}

// Pos reports where the call starts — the function being called, not the
// opening parenthesis. It is what an error message about the call should point
// at, and what a reader would call the position of `nya(x)`.
func (n *CallExpr) Pos() token.Position {
	if n.Fn != nil {
		return n.Fn.Pos()
	}
	return n.Token.Pos
}
func (n *CallExpr) nodeTag() {}
func (n *CallExpr) exprTag() {}

// LambdaExpr represents a lambda expression (e.g. paw(x) { x * 2 }).
//
// A lambda body is either a single expression, whose value is the result, or a
// block of statements. Exactly one of Body and Block is set.
type LambdaExpr struct {
	// Token is the paw keyword token.
	Token token.Token
	// Params is the list of parameters with optional type annotations.
	Params []Param
	// Body is the lambda body expression, or nil when Block is set.
	Body Expr
	// Block is the lambda body statement list, or nil when Body is set.
	// A trailing expression statement is the result, matching the way the
	// single-expression form yields its value; otherwise the lambda returns
	// what `bring` returns, or catnap.
	Block []Stmt
	// Effect is true when the lambda was written with the effect marker
	// (meow: pounce paw, whisker: effect fn). A lambda without it is judged
	// from its body when effects are checked.
	Effect bool
}

func (n *LambdaExpr) Pos() token.Position { return n.Token.Pos }
func (n *LambdaExpr) nodeTag()            {}
func (n *LambdaExpr) exprTag()            {}

// ListLit represents a list literal (e.g. [1, 2, 3]).
type ListLit struct {
	// Token is the opening bracket token.
	Token token.Token
	// Items is the list of element expressions.
	Items []Expr
}

func (n *ListLit) Pos() token.Position { return n.Token.Pos }
func (n *ListLit) nodeTag()            {}
func (n *ListLit) exprTag()            {}

// TupleLit represents a tuple value: two or more expressions in parentheses,
// (a, b). Unit, written (), is the tuple of none and is a UnitLit; a
// parenthesised single expression is only grouping, so there is no tuple of
// one. A tuple is immutable and is taken apart by a pattern, never by index.
type TupleLit struct {
	// Token is the opening parenthesis token.
	Token token.Token
	// Elems are the element expressions, at least two.
	Elems []Expr
}

func (n *TupleLit) Pos() token.Position { return n.Token.Pos }
func (n *TupleLit) nodeTag()            {}
func (n *TupleLit) exprTag()            {}

// IndexExpr represents an index access (e.g. list[0]).
type IndexExpr struct {
	// Token is the opening bracket token.
	Token token.Token
	// Left is the expression being indexed.
	Left Expr
	// Index is the index expression.
	Index Expr
}

func (n *IndexExpr) Pos() token.Position { return n.Token.Pos }
func (n *IndexExpr) nodeTag()            {}
func (n *IndexExpr) exprTag()            {}

// PipeExpr represents a pipe operation (e.g. xs |=| lick(f)).
type PipeExpr struct {
	// Token is the pipe operator token.
	Token token.Token
	// Left is the input expression.
	Left Expr
	// Right is the function expression to pipe into.
	Right Expr
}

func (n *PipeExpr) Pos() token.Position { return n.Token.Pos }
func (n *PipeExpr) nodeTag()            {}
func (n *PipeExpr) exprTag()            {}

// SplitTries takes the `?` written after a pipe stage off it: `f()?` is the
// call and one try, `f??` the name and two. A stage with none is itself.
func SplitTries(e Expr) (Expr, []*TryExpr) {
	var tries []*TryExpr
	for {
		t, ok := e.(*TryExpr)
		if !ok {
			return e, tries
		}
		tries = append(tries, t)
		e = t.X
	}
}

// WrapTries puts back the tries SplitTries took off, around something else.
func WrapTries(e Expr, tries []*TryExpr) Expr {
	for i := len(tries) - 1; i >= 0; i-- {
		e = &TryExpr{Token: tries[i].Token, X: e, Map: tries[i].Map}
	}
	return e
}

// TryExpr represents the postfix `expr?` and the infix `expr ? f`: the value
// of X when X is an Ok (or a Some), and when X is an Err (or a None), the
// enclosing function returns the failure in its place, with Map applied to the
// error when there is one. It is spelled the same in both dialects. It is
// sugar: the parsers produce it, and the desugaring pass (pkg/desugar) rewrites
// it to a match before anything is checked, so the checker, the code generator
// and the interpreter never see it.
type TryExpr struct {
	// Token is the ? token.
	Token token.Token
	// X is the expression whose failure is passed on.
	X Expr
	// Map is the f of `x ? f`: a lambda, a function name or a constructor that
	// turns the error into the one the function returns (for a None, which
	// has none, it is called with no arguments and makes it). Nil for a
	// postfix `x?`.
	Map Expr
}

func (n *TryExpr) Pos() token.Position { return n.Token.Pos }
func (n *TryExpr) nodeTag()            {}
func (n *TryExpr) exprTag()            {}

// MatchExpr represents a peek (pattern match) expression.
type MatchExpr struct {
	// Token is the peek keyword token.
	Token token.Token
	// Subject is the expression being matched.
	Subject Expr
	// Arms is the list of match arms.
	Arms []MatchArm
	// Try is set on a match that is the desugaring of `x?`; see TryOrigin.
	Try *TryOrigin
	// Tail is set when the match is the value a function returns, so that
	// each arm's Tail statements, which return it, stand in for its Body. A
	// match written in a function's last position is read this way, so that
	// a call an arm ends with is a tail call like any other.
	Tail bool
}

func (n *MatchExpr) Pos() token.Position { return n.Token.Pos }
func (n *MatchExpr) nodeTag()            {}
func (n *MatchExpr) exprTag()            {}

// TryOrigin marks a match as the desugaring of `x?`:
//
//	match x { Ok(v) => v, Err(e) => return Err(e) }
//
// Code generation writes such a match as the steps it is made of, since Go has
// no way to return from the middle of an expression, and the checker words
// what it finds wrong in terms of the `?` the program wrote.
type TryOrigin struct {
	// Token is the ? token.
	Token token.Token
	// Exit is set where there is no function to return from: the top level of
	// a program, and a test. The Err arm then ends the program (or the test)
	// with the error reported, by a call of a runtime helper, and not by a
	// return.
	Exit bool
	// Map is the f of `x ? f`, or nil: the function that makes the failure
	// the function returns from the error (see TryExpr). It is kept here so
	// that the checker can make the failure arm again when what `?` was
	// applied to turns out to be an Option.
	Map Expr
	// Option is set by the checker once it has made the arms for an Option:
	// Some(v) and None, in place of the Ok(v) and Err(e) the desugaring wrote
	// before it knew what x was.
	Option bool
}

// MatchArm represents a single arm in a peek expression.
type MatchArm struct {
	// Pattern is the pattern to match against.
	Pattern Pattern
	// Guard is the condition written after `sniff`, or nil when the arm has
	// none. It is tested once the pattern has matched, with the pattern's
	// bindings in scope, and the arm is taken only when it holds.
	Guard Expr
	// Body is the expression to evaluate when matched. It is a BlockExpr when
	// the arm is written as a block.
	Body Expr
	// Tail is the arm as statements that return its value, set only on the
	// arms of a match whose Tail is set. It holds what Body holds, so the
	// two are one arm, read in one of two ways.
	Tail []Stmt
}

// BlockExpr is a braced block written where a value is wanted: the arm of a
// match. It runs its statements and is worth the last of them, which is an
// expression.
type BlockExpr struct {
	// Token is the opening brace.
	Token token.Token
	// Stmts is the block's statements; the last is the expression it gives.
	Stmts []Stmt
}

func (n *BlockExpr) Pos() token.Position { return n.Token.Pos }
func (n *BlockExpr) nodeTag()            {}
func (n *BlockExpr) exprTag()            {}

// Pattern is the interface for match patterns.
type Pattern interface {
	Node
	patternTag()
}

// LiteralPattern matches a specific value.
type LiteralPattern struct {
	// Token is the source token.
	Token token.Token
	// Value is the literal value to match.
	Value Expr
}

func (n *LiteralPattern) Pos() token.Position { return n.Token.Pos }
func (n *LiteralPattern) nodeTag()            {}
func (n *LiteralPattern) patternTag()         {}

// RangePattern matches an inclusive range of values (e.g. 1..10).
type RangePattern struct {
	// Token is the dotdot operator token.
	Token token.Token
	// Low is the lower bound (inclusive).
	Low Expr
	// High is the upper bound (inclusive).
	High Expr
}

func (n *RangePattern) Pos() token.Position { return n.Token.Pos }
func (n *RangePattern) nodeTag()            {}
func (n *RangePattern) patternTag()         {}

// WildcardPattern matches any value (_).
type WildcardPattern struct {
	// Token is the underscore token.
	Token token.Token
}

func (n *WildcardPattern) Pos() token.Position { return n.Token.Pos }
func (n *WildcardPattern) nodeTag()            {}
func (n *WildcardPattern) patternTag()         {}

// ConstructorPattern matches a value built by the named constructor — a
// variant of a sum kitty, a kitty, or a collar — and matches each of its
// fields against the pattern written in that position (e.g. Some(x),
// Circle(r), Pair(_, 0)).
type ConstructorPattern struct {
	// Token is the constructor name token.
	Token token.Token
	// Name is the constructor name.
	Name string
	// Args holds one pattern per field, in declaration order.
	Args []Pattern
}

func (n *ConstructorPattern) Pos() token.Position { return n.Token.Pos }
func (n *ConstructorPattern) nodeTag()            {}
func (n *ConstructorPattern) patternTag()         {}

// ListPattern matches a list by its length and its elements: [] is the empty
// list, [a, b] a list of exactly two, and [a, ..rest] a list of at least one
// whose remaining elements rest is bound to. The rest is the last thing in the
// brackets, and a rest nobody reads is written .._.
type ListPattern struct {
	// Token is the opening bracket.
	Token token.Token
	// Elems holds one pattern per element it names, from the front.
	Elems []Pattern
	// Rest is what the elements after Elems are bound to: a BindPattern for
	// ..name, a WildcardPattern for .._, and nil when the pattern has no rest
	// and so matches a list of exactly len(Elems).
	Rest Pattern
}

func (n *ListPattern) Pos() token.Position { return n.Token.Pos }
func (n *ListPattern) nodeTag()            {}
func (n *ListPattern) patternTag()         {}

// TuplePattern matches a tuple of exactly len(Elems) elements and matches each
// element against the pattern written in its position: (x, y), (Ok(a), _),
// ((a, b), c). A binding (DestructStmt) takes one too, where every element
// must be a name, _ or a tuple of them.
type TuplePattern struct {
	// Token is the opening parenthesis.
	Token token.Token
	// Elems holds one pattern per element, at least two.
	Elems []Pattern
}

func (n *TuplePattern) Pos() token.Position { return n.Token.Pos }
func (n *TuplePattern) nodeTag()            {}
func (n *TuplePattern) patternTag()         {}

// BindPattern matches any value and binds it to a name for the guard and the
// body of its arm. It appears only inside a ConstructorPattern, a ListPattern
// or a TuplePattern: a bare name at the top of an arm is still compared by
// value.
type BindPattern struct {
	// Token is the identifier token.
	Token token.Token
	// Name is the name the matched value is bound to.
	Name string
}

func (n *BindPattern) Pos() token.Position { return n.Token.Pos }
func (n *BindPattern) nodeTag()            {}
func (n *BindPattern) patternTag()         {}

// PatternBindings lists the names a pattern binds, in the order they are
// written.
func PatternBindings(p Pattern) []*BindPattern {
	var out []*BindPattern
	var visit func(Pattern)
	visit = func(p Pattern) {
		switch q := p.(type) {
		case *BindPattern:
			out = append(out, q)
		case *ConstructorPattern:
			for _, a := range q.Args {
				visit(a)
			}
		case *ListPattern:
			for _, a := range q.Elems {
				visit(a)
			}
			if q.Rest != nil {
				visit(q.Rest)
			}
		case *TuplePattern:
			for _, a := range q.Elems {
				visit(a)
			}
		}
	}
	visit(p)
	return out
}

// MapLit represents a map literal (e.g. {"key": value}).
type MapLit struct {
	// Token is the opening brace token.
	Token token.Token
	// Keys is the list of key expressions.
	Keys []Expr
	// Vals is the list of value expressions.
	Vals []Expr
}

func (n *MapLit) Pos() token.Position { return n.Token.Pos }
func (n *MapLit) nodeTag()            {}
func (n *MapLit) exprTag()            {}

// FieldInit is one `name: value` of an UpdateExpr.
type FieldInit struct {
	// Name is the field being replaced.
	Name string
	// Pos is where the name is written.
	Pos token.Position
	// Value is the new value of the field.
	Value Expr
}

// UpdateExpr is the non-destructive update of a struct value: a copy of Base
// with the named fields replaced (e.g. { u | age: 21 }). Base is unchanged.
type UpdateExpr struct {
	// Token is the opening brace token.
	Token token.Token
	// Base is the value copied.
	Base Expr
	// Fields are the replaced fields, in the order they are written.
	Fields []FieldInit
}

func (n *UpdateExpr) Pos() token.Position { return n.Token.Pos }
func (n *UpdateExpr) nodeTag()            {}
func (n *UpdateExpr) exprTag()            {}

// MemberExpr represents member access (e.g. file.snoop).
type MemberExpr struct {
	// Token is the DOT token.
	Token token.Token
	// Object is the left-hand expression (e.g. file).
	Object Expr
	// Member is the member name (e.g. snoop).
	Member string
}

func (n *MemberExpr) Pos() token.Position { return n.Object.Pos() }
func (n *MemberExpr) nodeTag()            {}
func (n *MemberExpr) exprTag()            {}

// --- Statements ---

// FetchStmt represents a package import (nab "clock" or nab "clock" tag c).
type FetchStmt struct {
	// Token is the nab keyword token.
	Token token.Token
	// Path is the package name, or the Go import path when Go is set.
	Path string
	// Alias is the import alias (empty if no alias specified).
	Alias string
	// Go marks an import written as `nab go "path"`, naming a Go package by
	// its import path rather than one of Meow's own. Such a package is reached
	// through the bridge: what it hands back that Meow has a shape for is read,
	// and what it does not is held.
	Go bool
	// Version pins the Go module, when the program said which one. Empty
	// leaves the choice to the Go toolchain.
	Version string
}

func (n *FetchStmt) Pos() token.Position { return n.Token.Pos }
func (n *FetchStmt) nodeTag()            {}
func (n *FetchStmt) stmtTag()            {}

// Name is what the program calls the package by: the alias if one was given,
// otherwise the package's own name. It is empty when a Go import path ends in
// something that is not a name a program can write, which is what asking for a
// tag is for.
func (n *FetchStmt) Name() string {
	if n.Alias != "" {
		return n.Alias
	}
	if !n.Go {
		return n.Path
	}
	return GoPackageName(n.Path)
}

// GoPackageName reads the name a Go import path is known by, the way Go itself
// does: the last element, except that a major-version element belongs to the
// module rather than the package.
//
// It gives back nothing when that name is not one a Meow program can write, so
// the program can be asked for a tag instead of being handed a name it cannot
// say.
func GoPackageName(path string) string {
	parts := strings.Split(path, "/")
	last := len(parts) - 1
	if last > 0 && isMajorVersion(parts[last]) {
		last--
	}
	name := parts[last]
	if !isWritableName(name) {
		return ""
	}
	return name
}

// isMajorVersion reports whether an import path element is a major-version
// suffix, as Go means one: "v2" and up, with no leading zero.
//
// Below that there is no suffix — a module at v0 or v1 has none — so "v1" is a
// package in its own right, which is what k8s.io/api/core/v1 is called.
func isMajorVersion(s string) bool {
	if len(s) < 2 || s[0] != 'v' {
		return false
	}
	digits := s[1:]
	if digits[0] == '0' {
		return false
	}
	for _, r := range digits {
		if r < '0' || r > '9' {
			return false
		}
	}
	// From v2 up: a single digit has to be 2 or more, and more than one digit
	// is already past that.
	return len(digits) > 1 || digits[0] >= '2'
}

// isWritableName reports whether a name is one a Meow program could have
// written itself.
//
// A keyword is not: a package called `nyan` could never be said, since `nyan`
// begins a binding wherever it appears. Such a path is asked for a tag rather
// than given a name that cannot be used.
func isWritableName(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
		case i > 0 && r >= '0' && r <= '9':
		default:
			return false
		}
	}
	return dialect.Meow.Lookup(s) == token.IDENT
}

// VarStmt represents a variable declaration (nyan x = ... or nyan x int = ...).
type VarStmt struct {
	// Token is the nyan keyword token, or the name where the dialect binds
	// with `:=` or without a keyword.
	Token token.Token
	// Name is the variable name.
	Name string
	// TypeAnn is the optional type annotation (nil if absent).
	TypeAnn TypeExpr
	// Value is the initial value expression.
	Value Expr
	// Implicit is true when the statement was written without the nyan
	// keyword (x = 42). In meow that form declares a variable just as nyan does;
	// it is tracked so that an attempt to use it as a reassignment can be
	// reported. In Whisker, where a binding is `:=`, it is a name that is
	// already bound being assigned, which the checker refuses.
	Implicit bool
}

func (n *VarStmt) Pos() token.Position { return n.Token.Pos }
func (n *VarStmt) nodeTag()            {}
func (n *VarStmt) stmtTag()            {}

// DestructStmt represents a binding that takes a tuple apart:
// `nyan (oks, errs) = sift(xs)` in meow, `(oks, errs) := partition(xs)` in
// Whisker. The pattern is irrefutable: names, _ and nested tuples only; the
// parser refuses anything else and points to peek.
type DestructStmt struct {
	// Token is the nyan keyword token, or the opening parenthesis where the
	// dialect binds with `:=`.
	Token token.Token
	// Pattern is the tuple pattern the value is taken apart by.
	Pattern *TuplePattern
	// Value is the expression whose value is taken apart.
	Value Expr
}

func (n *DestructStmt) Pos() token.Position { return n.Token.Pos }
func (n *DestructStmt) nodeTag()            {}
func (n *DestructStmt) stmtTag()            {}

// FuncStmt represents a function definition (meow f(x) { ... } or meow f(x int) int { ... }).
type FuncStmt struct {
	// Token is the meow keyword token.
	Token token.Token
	// Name is the function name.
	Name string
	// TypeParams are the type parameters of a generic function, `[A, B]`;
	// empty for an ordinary one. A method has none of its own.
	TypeParams []TypeParam
	// Params is the list of parameters with optional type annotations.
	Params []Param
	// ReturnType is the optional return type annotation (nil if absent).
	ReturnType TypeExpr
	// Body is the list of statements in the function body.
	Body []Stmt
	// Effect is true when the function or method was declared with the effect
	// marker (meow: pounce meow, whisker: effect fn): it may have side
	// effects. Without it the function is pure when effects are checked.
	Effect bool
	// Requires holds the preconditions written between the signature and the
	// body (meow: beg, whisker: requires), in the order they were written.
	Requires []Expr
	// Ensures holds the postconditions (meow: vow, whisker: ensures), in the
	// order they were written. `result` (meow: prey) names the returned value.
	Ensures []Expr
}

func (n *FuncStmt) Pos() token.Position { return n.Token.Pos }
func (n *FuncStmt) nodeTag()            {}
func (n *FuncStmt) stmtTag()            {}

// ReturnStmt represents a return statement (bring ...).
type ReturnStmt struct {
	// Token is the bring keyword token.
	Token token.Token
	// Synthetic is set on a return the desugaring made: the
	// program did not write it, so a rule about writing one does not apply.
	Synthetic bool
	// Value is the return value expression, or nil for bare return.
	Value Expr
}

func (n *ReturnStmt) Pos() token.Position { return n.Token.Pos }
func (n *ReturnStmt) nodeTag()            {}
func (n *ReturnStmt) stmtTag()            {}

// IfStmt represents a conditional (sniff/scratch, whisker: if/else).
//
// It is both a statement and an expression. Written where a statement is, it
// runs for what it does; written where a value is wanted (a binding, an
// argument, a lambda body, a return value, a branch of another if) it is the
// value of the branch taken, which is the value of that branch's last
// expression. Parsers wrap an if that ends a block whose value is wanted in an
// ExprStmt, so that the block's last statement is the expression it gives.
type IfStmt struct {
	// Token is the sniff keyword token.
	Token token.Token
	// Condition is the condition expression.
	Condition Expr
	// Body is the list of statements in the then branch.
	Body []Stmt
	// ElseBody is the list of statements in the else branch.
	ElseBody []Stmt
}

func (n *IfStmt) Pos() token.Position { return n.Token.Pos }
func (n *IfStmt) nodeTag()            {}
func (n *IfStmt) stmtTag()            {}
func (n *IfStmt) exprTag()            {}

// KittyField represents a field in a kitty (struct) definition.
type KittyField struct {
	Name    string
	TypeAnn TypeExpr
}

// KittyVariant is one alternative of a sum kitty: a constructor name and the
// fields that alternative carries (none, for a variant like None).
type KittyVariant struct {
	// Token is the variant name token.
	Token token.Token
	// Name is the variant (constructor) name.
	Name string
	// Fields is the list of fields this variant carries. A field written
	// without a type has a nil TypeAnn.
	Fields []KittyField
}

// KittyStmt represents a kitty definition: a struct (kitty Cat { name: string })
// or, when it lists variants instead of fields, a sum type
// (kitty Option { Some(value), None }).
type KittyStmt struct {
	// Token is the kitty keyword token.
	Token token.Token
	// Name is the struct type name.
	Name string
	// TypeParams are the type parameters of a generic type, `Option[T]`.
	TypeParams []TypeParam
	// Fields is the list of fields. Empty for a sum kitty.
	Fields []KittyField
	// Variants is the list of alternatives of a sum kitty, nil for a struct.
	Variants []KittyVariant
	// Prelude is set on the declarations the language predeclares (Option and
	// Result, see pkg/prelude): the checker puts them before the program, and
	// no one reads them back from source.
	Prelude bool
}

// IsSum reports whether the kitty is a sum type, one of several variants.
func (n *KittyStmt) IsSum() bool { return len(n.Variants) > 0 }

// VariantStmts answers each variant of a sum kitty as the struct kitty it
// builds: its name and its fields. That is all a backend needs to construct
// one, which is why the variants are kept in that shape.
func (n *KittyStmt) VariantStmts() []*KittyStmt {
	out := make([]*KittyStmt, len(n.Variants))
	for i, v := range n.Variants {
		out[i] = &KittyStmt{Token: v.Token, Name: v.Name, Fields: v.Fields}
	}
	return out
}

func (n *KittyStmt) Pos() token.Position { return n.Token.Pos }
func (n *KittyStmt) nodeTag()            {}
func (n *KittyStmt) stmtTag()            {}

// BreedStmt represents a type alias declaration (breed Nickname = string).
type BreedStmt struct {
	// Token is the breed keyword token.
	Token token.Token
	// Name is the alias name.
	Name string
	// TypeParams are the type parameters of a generic alias, `Pred[T]`.
	TypeParams []TypeParam
	// Original is the original type.
	Original TypeExpr
}

func (n *BreedStmt) Pos() token.Position { return n.Token.Pos }
func (n *BreedStmt) nodeTag()            {}
func (n *BreedStmt) stmtTag()            {}

// CollarStmt represents a newtype declaration (collar UserId = int).
type CollarStmt struct {
	// Token is the collar keyword token.
	Token token.Token
	// Name is the newtype name.
	Name string
	// Wrapped is the wrapped type.
	Wrapped TypeExpr
}

func (n *CollarStmt) Pos() token.Position { return n.Token.Pos }
func (n *CollarStmt) nodeTag()            {}
func (n *CollarStmt) stmtTag()            {}

// TrickMethod represents a single method signature in a pose definition.
type TrickMethod struct {
	Name       string
	Params     []Param
	ReturnType TypeExpr
	// Effect is true when the signature was written with the effect marker.
	Effect bool
}

// TrickStmt represents a pose (interface) definition.
type TrickStmt struct {
	// Token is the pose keyword token.
	Token token.Token
	// Name is the pose name.
	Name string
	// Methods is the list of method signatures.
	Methods []TrickMethod
}

func (n *TrickStmt) Pos() token.Position { return n.Token.Pos }
func (n *TrickStmt) nodeTag()            {}
func (n *TrickStmt) stmtTag()            {}

// LearnStmt represents a method implementation block for a type.
type LearnStmt struct {
	// Token is the groom keyword token.
	Token token.Token
	// TypeName is the target type name (kitty/collar).
	TypeName string
	// TypeParams name, in this block, the parameters of a generic target type:
	// `groom Option[T]` calls the first parameter T for its methods.
	TypeParams []TypeParam
	// Methods is the list of method definitions.
	Methods []FuncStmt
}

func (n *LearnStmt) Pos() token.Position { return n.Token.Pos }
func (n *LearnStmt) nodeTag()            {}
func (n *LearnStmt) stmtTag()            {}

// SelfExpr represents a self reference expression.
type SelfExpr struct {
	// Token is the self keyword token.
	Token token.Token
}

func (n *SelfExpr) Pos() token.Position { return n.Token.Pos }
func (n *SelfExpr) nodeTag()            {}
func (n *SelfExpr) exprTag()            {}

// ResultExpr is the value a function returns, written in one of its ensures
// clauses (meow: prey, whisker: result). It is a node of its own, and not an
// Ident named result, so that a binding the program calls result is never
// mistaken for it.
type ResultExpr struct {
	// Token is the prey or result token.
	Token token.Token
}

func (n *ResultExpr) Pos() token.Position { return n.Token.Pos }
func (n *ResultExpr) nodeTag()            {}
func (n *ResultExpr) exprTag()            {}

// ExprStmt represents an expression used as a statement.
type ExprStmt struct {
	// Token is the first token of the expression.
	Token token.Token
	// Expr is the expression.
	Expr Expr
}

func (n *ExprStmt) Pos() token.Position { return n.Token.Pos }
func (n *ExprStmt) nodeTag()            {}
func (n *ExprStmt) stmtTag()            {}
