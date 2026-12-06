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
