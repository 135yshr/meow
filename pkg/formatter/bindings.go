package formatter

import (
	"slices"

	"github.com/135yshr/meow/pkg/token"
)

// rewriteBindings gives a binding the spelling of a dialect that writes one
// `name := value`: `let x = 1` becomes `x := 1`, `let x int = 1` becomes
// `x int := 1`, and a statement `x = 1` that binds a name nothing has bound
// yet becomes `x := 1`. That is how a program written before `:=` is moved
// over by `whisker fmt`.
//
// The formatter reads tokens, not a tree, so the scopes are followed here by
// their braces, and a name counts as bound once a `let`, a `:=`, a function,
// a parameter or a loop variable has taken it. A `x = 1` for a name that is
// bound is a reassignment the compiler refuses; it is left as written rather
// than turned into a binding that quietly hides the name.
func rewriteBindings(in []token.Token) []token.Token {
	toks := slices.Clone(in)
	out := make([]token.Token, 0, len(toks))
	scopes := []map[string]bool{{}}
	var pending []string // parameters and loop variables, for the next brace
	bound := func(name string) bool {
		for _, s := range scopes {
			if s[name] {
				return true
			}
		}
		return false
	}
	bind := func(name string) { scopes[len(scopes)-1][name] = true }
	prev := token.NEWLINE // the last token that is not a comment

	for i := 0; i < len(toks); i++ {
		tok := toks[i]
		switch tok.Type {
		case token.COMMENT:
			out = append(out, tok)
			continue
		case token.LBRACE:
			scope := map[string]bool{}
			for _, n := range pending {
				scope[n] = true
			}
			pending = nil
			scopes = append(scopes, scope)
		case token.RBRACE:
			if len(scopes) > 1 {
				scopes = scopes[:len(scopes)-1]
			}
		case token.FUNC:
			pending = append(pending, paramNames(toks, i)...)
			if i+2 < len(toks) && toks[i+1].Type == token.IDENT && toks[i+2].Type == token.LPAREN {
				bind(toks[i+1].Literal)
			}
		case token.FOR:
			pending = append(pending, loopVars(toks, i)...)
		case token.LET:
			if i+1 < len(toks) && toks[i+1].Type == token.IDENT {
				if j := bindingEnd(toks, i+2); j >= 0 && toks[j].Type == token.ASSIGN {
					toks[j] = token.Token{Type: token.DEFINE, Literal: ":=", Pos: toks[j].Pos}
					bind(toks[i+1].Literal)
					// The name takes the place of let.
					prev = token.LET
					continue
				}
			}
		case token.IDENT:
			if prev == token.NEWLINE || prev == token.LBRACE || prev == token.RBRACE {
				if j := bindingEnd(toks, i+1); j >= 0 {
					switch toks[j].Type {
					case token.DEFINE:
						bind(tok.Literal)
					case token.ASSIGN:
						if !bound(tok.Literal) {
							toks[j] = token.Token{Type: token.DEFINE, Literal: ":=", Pos: toks[j].Pos}
							bind(tok.Literal)
						}
					}
				}
			}
		}
		out = append(out, tok)
		prev = tok.Type
	}
	return out
}

// bindingEnd answers the index of the `=` or `:=` that ends the head of a
// binding whose name is just before from: right there, or after a type, which
// is a name or fn(...) and can hold nothing else. It answers -1 when the line
// is not such a head.
func bindingEnd(toks []token.Token, from int) int {
	if from >= len(toks) {
		return -1
	}
	if t := toks[from].Type; t != token.ASSIGN && t != token.DEFINE && t != token.IDENT && t != token.FUNC {
		return -1
	}
	for j := from; j < len(toks); j++ {
		switch toks[j].Type {
		case token.ASSIGN, token.DEFINE:
			return j
		case token.IDENT, token.FUNC, token.LPAREN, token.RPAREN, token.COMMA:
		default:
			return -1
		}
	}
	return -1
}

// paramNames lists the names in the parameter lists of the function that
// begins at toks[i]: its own, and a method's receiver before them.
func paramNames(toks []token.Token, i int) []string {
	var names []string
	j := i + 1
	for range 2 {
		if j < len(toks) && toks[j].Type == token.IDENT {
			j++
		}
		if j >= len(toks) || toks[j].Type != token.LPAREN {
			break
		}
		depth := 0
		for ; j < len(toks); j++ {
			switch toks[j].Type {
			case token.LPAREN:
				depth++
			case token.RPAREN:
				depth--
			case token.IDENT:
				if depth == 1 && (toks[j-1].Type == token.LPAREN || toks[j-1].Type == token.COMMA) {
					names = append(names, toks[j].Literal)
				}
			}
			if depth == 0 {
				j++
				break
			}
		}
	}
	return names
}

// loopVars lists the variables a `for` at toks[i] binds: the names before in.
func loopVars(toks []token.Token, i int) []string {
	var names []string
	for j := i + 1; j < len(toks); j++ {
		switch toks[j].Type {
		case token.IDENT:
			if toks[j].Literal == "in" {
				return names
			}
			names = append(names, toks[j].Literal)
		case token.COMMA:
		default:
			return nil
		}
	}
	return nil
}
