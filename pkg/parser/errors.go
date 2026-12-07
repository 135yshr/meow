package parser

import (
	"fmt"

	"github.com/135yshr/meow/pkg/token"
)

// ParseError represents a parser error with a cat-themed message.
type ParseError struct {
	// Pos is the source location where the error occurred.
	Pos token.Position
	// Message is the error description.
	Message string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("%s: Hiss! %s, nya~", e.Pos, e.Message)
}

func newError(pos token.Position, format string, args ...any) *ParseError {
	return &ParseError{
		Pos:     pos,
		Message: fmt.Sprintf(format, args...),
	}
}

// RetiredPureMessage is what a dialect's parser says of the pure modifier
// (meow: trill), which no longer exists: word is how the program spelled it
// and marker the dialect's word for the effect marker.
func RetiredPureMessage(word, marker string) string {
	return fmt.Sprintf("functions are pure by default; remove %s (mark side effects with %s instead)", word, marker)
}

// RetiredNilMessage is what a dialect's parser says of the nil literal, which
// no longer exists. word is how the program spelled it, and none and unit the
// dialect's spellings of the Option with no value and of the unit value, and
// option how the dialect says an Option ("an Option", "a hunt").
func RetiredNilMessage(word, none, unit, option string) string {
	return fmt.Sprintf("%s is gone: use %s (%s) for a missing value, or %s for unit", word, none, option, unit)
}

// RetiredMessage is what a dialect's parser says of a loop word, which no
// longer begins anything. word is how the program spelled it, and builtins the
// names of what to iterate with, in the dialect's own spelling.
func RetiredMessage(word, builtins string) string {
	switch word {
	case "bolt", "slink", "break", "continue":
		return fmt.Sprintf("%s was removed along with loops; iterate with %s or recursion", word, builtins)
	}
	return fmt.Sprintf("%s loops were removed; iterate with %s or recursion", word, builtins)
}

// RetiredMethodMessage is what a dialect's parser says of a method, which no
// longer exists: every function is a plain function. example is a function
// declaration in the dialect's own spelling, whose first parameter is the
// value, and pipe the dialect's pipe operator.
func RetiredMethodMessage(example, pipe string) string {
	return fmt.Sprintf("methods are gone: write a function that takes the value as its first argument, e.g. %s, and call it as area(s) or s %s area", example, pipe)
}

// RetiredInterfaceMessage is what a dialect's parser says of an interface,
// which no longer exists. fnType is how the dialect writes a function type
// that takes a T and gives an R.
func RetiredInterfaceMessage(fnType string) string {
	return fmt.Sprintf("interfaces are gone: use a sum type for a closed set of cases, or pass the function itself (a parameter of type %s)", fnType)
}

// RetiredReturnMessage is what a dialect's parser says of the return
// statement, which no longer exists: a function gives the value of the last
// expression of its body. word is how the program spelled it, ifElse and match
// the dialect's words for the two ways to give each path its value, and fmtCmd
// the command that rewrites most returns.
func RetiredReturnMessage(word, ifElse, match, fmtCmd string) string {
	return fmt.Sprintf("%s was removed: a function gives the value of the last expression of its body; for an early exit, give each path its value with %s or %s (%s rewrites most of them)", word, ifElse, match, fmtCmd)
}

// MaxNesting is how many expressions and blocks may be written one inside
// another. Both parsers refuse more, as a parse error at the place it passes.
const MaxNesting = 1000

// Nesting counts the expressions and blocks a parser is reading one inside
// another. Each parser holds one, calls Enter as it starts reading an
// expression or a block and Leave as it finishes.
type Nesting struct{ depth int }

// nestingEnd is what a parser panics with, once it has recorded the error for
// a source nested too deeply: reading on would only spend more of Go's stack,
// whose overflow cannot be recovered from, so the parse ends there.
type nestingEnd struct{}

// Enter notes one more level. When that is more than MaxNesting it adds the
// error, at pos where the expression or block begins, to *errs and ends the
// parse; a parser's Parse must call RecoverNesting from a deferred function.
func (n *Nesting) Enter(pos token.Position, errs *[]*ParseError) {
	if n.depth > MaxNesting {
		*errs = append(*errs, newError(pos, "expression nested too deeply (more than %d levels)", MaxNesting))
		panic(nestingEnd{})
	}
	n.depth++
}

// Leave notes one level done.
func (n *Nesting) Leave() { n.depth-- }

// Depth answers how many levels are counted now, for Restore.
func (n *Nesting) Depth() int { return n.depth }

// Restore sets the count back to what Depth answered, which also gives up the
// levels Wrap counted since.
func (n *Nesting) Restore(depth int) { n.depth = depth }

// Wrap notes that the expression read so far has been made the left side of a
// node of the tree (an operator, a pipe, a call, a member, an index): a chain
// `a + b + c` is read in a loop but is a tree as deep as the chain is long.
// The level stays counted until the enclosing expression restores the count,
// and one more than MaxNesting ends the parse as Enter does.
func (n *Nesting) Wrap(pos token.Position, errs *[]*ParseError) {
	if n.depth >= MaxNesting {
		*errs = append(*errs, newError(pos, "expression nested too deeply (more than %d levels)", MaxNesting))
		panic(nestingEnd{})
	}
	n.depth++
}

// RecoverNesting takes what recover returned inside a deferred function in a
// parser's Parse. It reports whether that was the end of a parse nested too
// deeply; any other panic it raises again.
func RecoverNesting(r any) bool {
	if r == nil {
		return false
	}
	if _, ok := r.(nestingEnd); ok {
		return true
	}
	panic(r)
}
