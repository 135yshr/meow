package formatter

import (
	"github.com/135yshr/meow/pkg/token"
)

// tupleSpaces finds the parentheses that open a tuple type where a call would
// otherwise be read: the one after a parameter's name, `meow f(p (int, string))`,
// the one that opens a result type, `meow f() (int, int)`, and the type of a
// binding or a struct field, `nyan x (int, int) = v`, `at (Int, Int)`. A name
// followed by parentheses is written tight, as a call is, so these are the
// places a space has to be said. A tuple value or pattern needs no mark: it
// follows an operator, a comma, an open bracket or a keyword, which the
// ordinary rules space already.
func tupleSpaces(toks []token.Token) map[int]bool {
	out := map[int]bool{}
	// sig is the index of the nearest token before i that is not a comment or
	// a line break, or -1.
	sig := func(i int) int {
		for i--; i >= 0; i-- {
			if toks[i].Type != token.NEWLINE && toks[i].Type != token.COMMENT {
				return i
			}
		}
		return -1
	}
	// open[i] is the index of the bracket that closes at i.
	open := map[int]int{}
	var stack []int
	for i, t := range toks {
		switch t.Type {
		case token.LPAREN, token.LBRACKET, token.LBRACE:
			stack = append(stack, i)
		case token.RPAREN, token.RBRACKET, token.RBRACE:
			if len(stack) > 0 {
				open[i] = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
			}
		}
	}
	// closeOf is the inverse.
	closeOf := map[int]int{}
	for c, o := range open {
		closeOf[o] = c
	}
	// header reports whether the parenthesis at o opens the parameters of a
	// function, a lambda, a method or a function type.
	header := func(o int) bool {
		q := sig(o)
		if q < 0 {
			return false
		}
		if toks[q].Type == token.RBRACKET {
			// Type parameters: meow f[A](...).
			bo, ok := open[q]
			if !ok {
				return false
			}
			q = sig(bo)
			if q < 0 || toks[q].Type != token.IDENT {
				return false
			}
		}
		switch toks[q].Type {
		case token.LAMBDA, token.FUNC:
			return true
		case token.IDENT:
			r := sig(q)
			if r < 0 {
				return false
			}
			if toks[r].Type == token.FUNC {
				return true
			}
			// A method: fn (recv T) name(...).
			if toks[r].Type == token.RPAREN {
				if ro, ok := open[r]; ok {
					s := sig(ro)
					return s >= 0 && toks[s].Type == token.FUNC
				}
			}
		}
		return false
	}
	// Which open parentheses are parameter lists, which open braces are
	// struct bodies, innermost last.
	type frame struct {
		kind   token.TokenType
		params bool
		fields bool
	}
	var frames []frame
	for i, t := range toks {
		switch t.Type {
		case token.LPAREN:
			p := sig(i)
			if p >= 0 {
				switch toks[p].Type {
				case token.RPAREN:
					// The result type that follows a parameter list.
					if o, ok := open[p]; ok && header(o) {
						out[i] = true
					}
				case token.IDENT:
					if len(frames) > 0 && frames[len(frames)-1].params {
						out[i] = true
					} else if q := sig(p); q >= 0 && toks[q].Type == token.LET {
						out[i] = true
					} else if atStatementStart(toks, p) && followedByBinding(toks, closeOf, i) {
						out[i] = true
					} else if len(frames) > 0 && frames[len(frames)-1].fields && !isUpper(toks[p].Literal) && atEntryStart(toks, p) {
						out[i] = true
					}
				}
			}
			frames = append(frames, frame{kind: token.LPAREN, params: header(i)})
		case token.LBRACE:
			p := sig(i)
			frames = append(frames, frame{kind: token.LBRACE, fields: p >= 0 && (toks[p].Type == token.STRUCT || (toks[p].Type == token.IDENT && toks[p].Literal == "struct"))})
		case token.RPAREN, token.RBRACE:
			if len(frames) > 0 {
				frames = frames[:len(frames)-1]
			}
		}
	}
	return out
}

func isUpper(s string) bool { return s != "" && s[0] >= 'A' && s[0] <= 'Z' }

// atStatementStart reports whether toks[i] opens a line.
func atStatementStart(toks []token.Token, i int) bool {
	return i == 0 || toks[i-1].Type == token.NEWLINE || toks[i-1].Type == token.LBRACE
}

// atEntryStart reports whether toks[i] opens an entry of a braced list: the
// first on its line, or after a comma.
func atEntryStart(toks []token.Token, i int) bool {
	return atStatementStart(toks, i) || toks[i-1].Type == token.COMMA
}

// followedByBinding reports whether the parenthesis at toks[i] closes on `:=`.
func followedByBinding(toks []token.Token, closeOf map[int]int, i int) bool {
	c, ok := closeOf[i]
	return ok && c+1 < len(toks) && (toks[c+1].Type == token.DEFINE || toks[c+1].Type == token.ASSIGN)
}
