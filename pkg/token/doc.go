// Package token defines the lexical token types, keywords, and source positions
// used throughout the Meow language compiler.
//
// # Keywords
//
// The keyword token types have neutral names (LET, FUNC, RETURN, ...). The
// words that spell them are a dialect's to choose and live in pkg/dialect:
// meow writes LET as `nyan` and Whisker writes it as `let`, which it only
// refuses; a Whisker binding is `:=`.
//
// # Operators
//
//   - -   *   /   %          arithmetic
//     ==  !=                     equality
//     <   >   <=  >=             comparison
//     &&  ||  !                  logical
//     |=|                        pipe (meow; Whisker writes |>)
//     ..                         range (used in peek arms)
//     =>                         match arm separator
//     =                          assignment
//
// # Delimiters
//
//	( )    parentheses   — function calls, grouping
//	{ }    braces        — blocks
//	[ ]    brackets      — list literals, index access
//	,      comma         — separator
//
// # Comments
//
// Comment syntax is a dialect's too: meow uses # and -~ ... ~-, Whisker uses
// // and /* ... */.
//
// # Literals
//
//	42           integer
//	3.14         float
//	"hello"      string
package token
