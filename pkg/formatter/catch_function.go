package formatter

import (
	"slices"
	"unicode"

	"github.com/135yshr/meow/pkg/token"
)

// The old `recover(x, f)` called f with the error when f was a function; `x
// catch f` returns f itself. The formatter has no types and cannot see another
// file, so a fallback that is a bare name or a member is rewritten only when
// the file itself shows the name holds a plain value: every binding of it is a
// literal. A function declared with the name, a parameter, a binding of a
// function or of anything not a literal, a method value, or a name the file
// does not bind (it may be imported) is left as written. Any other expression
// (a literal, a call, an operator) is rewritten as before.

// mayBeFunction reports whether the fallback v may be a function the old
// recover would have called.
func mayBeFunction(v []token.Token, safe map[string]bool) bool {
	for len(v) >= 3 && v[0].Type == token.LPAREN && matching(v, 0) == len(v)-1 {
		v = v[1 : len(v)-1]
	}
	if len(v) == 0 || v[0].Type != token.IDENT {
		return false
	}
	if len(v) == 1 {
		return !safe[v[0].Literal]
	}
	// A selector, a.b.name: a method value or a field, which cannot be told apart.
	for k := 1; k+1 < len(v); k += 2 {
		if v[k].Type != token.DOT || v[k+1].Type != token.IDENT {
			return false
		}
	}
	return len(v)%2 == 1
}

var basicTypes = []token.TokenType{
	token.TYPE_INT, token.TYPE_FLOAT, token.TYPE_STRING, token.TYPE_BOOL, token.TYPE_ERROR,
}

// isBasicType reports whether toks[i] names a plain type: meow lexes them as
// keywords, Whisker as ordinary names.
func isBasicType(toks []token.Token, i int) bool {
	if i >= len(toks) {
		return false
	}
	if slices.Contains(basicTypes, toks[i].Type) {
		return true
	}
	return toks[i].Type == token.IDENT && slices.Contains([]string{"int", "float", "string", "bool", "error"}, toks[i].Literal)
}

// nonFunctionNames lists the names the file binds, and binds only to literals.
func nonFunctionNames(toks []token.Token) map[string]bool {
	arm := armBindings(toks)
	literal := map[string]bool{}
	unsafe := map[string]bool{}
	at := func(i int) token.TokenType {
		if i >= 0 && i < len(toks) {
			return toks[i].Type
		}
		return token.EOF
	}
	for i, t := range toks {
		if t.Type != token.IDENT || at(i-1) == token.DOT {
			continue
		}
		name := t.Literal
		prev, next := at(i-1), at(i+1)
		switch {
		case prev == token.FUNC || prev == token.FOR || next == token.FUNC:
			unsafe[name] = true
			continue
		case isBasicType(toks, i+1) && (at(i+2) == token.DEFINE || at(i+2) == token.ASSIGN):
			if literalValue(toks, i+3) {
				literal[name] = true
			} else {
				unsafe[name] = true
			}
			continue
		case isBasicType(toks, i+1):
			continue // a parameter of a plain type
		case next == token.DEFINE || next == token.ASSIGN:
			if literalValue(toks, i+2) {
				literal[name] = true
			} else {
				unsafe[name] = true
			}
			continue
		case next == token.IDENT || (next == token.LBRACE && prev == token.IDENT):
			// `name T`, `for name in`, `catch name {`: a binding of unknown kind.
			unsafe[name] = true
			continue
		}
		if (prev == token.LPAREN || prev == token.COMMA) && inParameters(toks, i) || inForHeader(toks, i) || arm[i] {
			unsafe[name] = true
		}
	}
	safe := map[string]bool{"true": true, "false": true, "nil": true}
	for name := range literal {
		if !unsafe[name] {
			safe[name] = true
		}
	}
	return safe
}

// inParameters reports whether toks[i] stands in the parameter list of a
// function declaration or literal.
func inParameters(toks []token.Token, i int) bool {
	depth := 0
	for j := i - 1; j >= 0; j-- {
		switch toks[j].Type {
		case token.RPAREN, token.RBRACKET, token.RBRACE:
			depth++
		case token.LBRACKET, token.LBRACE:
			depth--
		case token.LPAREN:
			if depth > 0 {
				depth--
				continue
			}
			return j > 0 && (toks[j-1].Type == token.FUNC || toks[j-1].Type == token.LAMBDA ||
				(toks[j-1].Type == token.IDENT && j > 1 && toks[j-2].Type == token.FUNC))
		}
	}
	return false
}

// inForHeader reports whether toks[i] is a name a for loop binds: its line
// opens with for and holds the word in after it.
func inForHeader(toks []token.Token, i int) bool {
	start := i
	for start > 0 && toks[start-1].Type != token.NEWLINE {
		start--
	}
	if toks[start].Type != token.FOR {
		return false
	}
	for j := i + 1; j < len(toks) && toks[j].Type != token.NEWLINE; j++ {
		if isWord(toks[j], "in") {
			return true
		}
	}
	return false
}

// literalValue reports whether the value written at toks[i] is a plain literal
// that is the whole of the binding: a number, string, boolean, nil, a list or
// dict, or a capitalised struct constructor.
func literalValue(toks []token.Token, i int) bool {
	at := func(j int) token.TokenType {
		if j >= 0 && j < len(toks) {
			return toks[j].Type
		}
		return token.EOF
	}
	if at(i) == token.MINUS {
		i++
		if at(i) != token.INT && at(i) != token.FLOAT {
			return false
		}
	}
	end := i + 1
	switch at(i) {
	case token.INT, token.FLOAT, token.STRING, token.TRUE, token.FALSE, token.NIL:
	case token.IDENT:
		// Whisker's true, false and nil are names; a capitalised name before a
		// brace is a struct constructor.
		r := []rune(toks[i].Literal)
		switch {
		case slices.Contains([]string{"true", "false", "nil"}, toks[i].Literal):
		case at(i+1) == token.LBRACE && unicode.IsUpper(r[0]):
			m := matching(toks, i+1)
			if m < 0 {
				return false
			}
			end = m + 1
		default:
			return false
		}
	case token.LBRACKET, token.LBRACE:
		m := matching(toks, i)
		if m < 0 {
			return false
		}
		end = m + 1
	default:
		return false
	}
	return cleanEnd(toks, end)
}

// armBindings marks the tokens a match arm binds: the names inside the
// parentheses of a pattern, Some(d) or Pair(a, Some(b)), that is followed by
// `=>`, and a bare binding pattern, `d =>`. One pass, so a long line costs no
// more than its length.
func armBindings(toks []token.Token) []bool {
	marked := make([]bool, len(toks))
	var open []int
	for i, t := range toks {
		switch t.Type {
		case token.LPAREN:
			open = append(open, i)
		case token.RPAREN:
			if len(open) == 0 {
				continue
			}
			start := open[len(open)-1]
			open = open[:len(open)-1]
			if i+1 < len(toks) && toks[i+1].Type == token.ARROW {
				for j := start; j < i; j++ {
					marked[j] = true
				}
			}
		case token.ARROW:
			if i > 0 && toks[i-1].Type == token.IDENT {
				marked[i-1] = true
			}
		}
	}
	return marked
}
