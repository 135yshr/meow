package token

import "fmt"

// TokenType represents the type of a lexical token.
//
//go:generate stringer -type=TokenType
type TokenType int

const (
	// Special
	ILLEGAL TokenType = iota
	EOF
	COMMENT

	// Literals
	IDENT
	INT
	FLOAT
	STRING

	// Operators
	PLUS       // +
	MINUS      // -
	STAR       // *
	SLASH      // /
	PERCENT    // %
	ASSIGN     // =
	EQ         // ==
	NEQ        // !=
	LT         // <
	GT         // >
	LTE        // <=
	GTE        // >=
	AND        // &&
	OR         // ||
	NOT        // !
	PIPE       // |=|
	COMPOSE_R  // >> (f >> g is g after f)
	COMPOSE_L  // << (f << g is f after g)
	TILDEARROW // ~>
	DOT        // .
	DOTDOT     // ..
	ARROW      // =>
	DEFINE     // :=
	BAR        // | (the bar of `int | error`)
	QUESTION   // ? (the postfix that passes a failure on)

	// Delimiters
	LPAREN   // (
	RPAREN   // )
	LBRACE   // {
	RBRACE   // }
	LBRACKET // [
	RBRACKET // ]
	COMMA    // ,
	COLON    // :
	NEWLINE  // \n

	// Keywords
	//
	// The names are neutral: they say what the token does, not how a dialect
	// spells it. Which word lexes to which token is each dialect's own table, in
	// pkg/dialect — meow spells LET `nyan` and Whisker spells it `let`, which
	// it keeps reserved though a binding there is `:=` (DEFINE).
	keywordsStart
	LET       // binding (meow: nyan, whisker: let, reserved only to refuse it)
	FUNC      // function (meow: meow, whisker: fn)
	RETURN    // return (meow: bring, whisker: return)
	IF        // if (meow: sniff, whisker: if)
	ELSE      // else (meow: scratch, whisker: else)
	LAMBDA    // lambda (meow: paw; whisker writes fn)
	PRINT     // print (meow: nya)
	MAP       // map (meow: lick)
	FILTER    // filter (meow: picky)
	REDUCE    // reduce (meow: curl)
	MATCH     // match (meow: peek, whisker: match)
	FAIL      // raise an error (meow: hiss)
	IMPORT    // import (meow: nab, whisker: import)
	EXPORT    // export, reserved (meow: flaunt)
	TRUE      // true literal (meow: yarn)
	FALSE     // false literal (meow: hairball)
	STRUCT    // struct (meow: kitty)
	ALIAS     // type alias (meow: breed)
	NEWTYPE   // newtype (meow: collar)
	INTERFACE // interface (meow: pose)
	IMPL      // method impl (meow: groom)
	SELF      // self reference (meow: self)
	RETIRED   // a word whose construct was removed, kept reserved so the parser can say so (meow: purr, bolt, slink, trill; whisker: for, break, continue)
	TYPE      // type declaration (whisker: type)

	// Type keywords
	TYPE_INT    // int
	TYPE_FLOAT  // float
	TYPE_STRING // string
	TYPE_BOOL   // bool
	TYPE_ERROR  // error value type (meow: furball)
	TYPE_LIST   // list type (meow: litter)
	TYPE_MAP    // map type (meow: basket)
	TYPE_UNIT   // unit: the type of what has no value

	// The built-in sum types and their constructors. Only meow reserves a word
	// for each (hunt, landing, caught, missed, landed, tumbled); Whisker writes
	// Option, Result, Some, None, Ok and Err as ordinary names. The parser
	// reads each as the name the sum has in the shared AST.
	TYPE_OPTION // Option[T] (meow: hunt)
	TYPE_RESULT // Result[T, E] (meow: landing)
	SOME        // Some(x) (meow: caught)
	NONE        // None (meow: missed)
	OK          // Ok(v) (meow: landed)
	ERR         // Err(e) (meow: tumbled)

	// Function modifiers
	// EFFECT marks a function, method, lambda or function type as one that may
	// have side effects (meow: pounce). Whisker reads `effect` as a contextual
	// word before `fn`, so only meow's lexer makes this token.
	EFFECT

	// Contract clauses, written between a signature and its body. Whisker
	// reads requires, ensures and result as contextual words, so only meow's
	// lexer makes these tokens.
	REQUIRES // precondition clause (meow: beg, whisker: requires)
	ENSURES  // postcondition clause (meow: vow, whisker: ensures)
	RESULT   // the returned value, inside an ensures clause (meow: prey, whisker: result)
	keywordsEnd
)

// IsKeyword reports whether the token type is a keyword.
func (t TokenType) IsKeyword() bool {
	return t > keywordsStart && t < keywordsEnd
}

// Position represents a source location.
type Position struct {
	// File is the source file name.
	File string
	// Line is the 1-based line number.
	Line int
	// Column is the 1-based column number.
	Column int
}

func (p Position) String() string {
	if p.File != "" {
		return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Column)
	}
	return fmt.Sprintf("%d:%d", p.Line, p.Column)
}

// AsToken creates a zero-value Token with this position.
func (p Position) AsToken() Token {
	return Token{Pos: p}
}

// Token represents a lexical token with its position.
type Token struct {
	// Type is the token type.
	Type TokenType
	// Literal is the raw text of the token.
	Literal string
	// Pos is the source location of the token.
	Pos Position
	// BlockComment is true when Type is COMMENT and the comment uses -~ ~- delimiters.
	BlockComment bool
}
