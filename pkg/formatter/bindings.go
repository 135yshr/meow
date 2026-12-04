package formatter

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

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
	// A match arm binds the names in its pattern up to the end of the arm: the
	// depth records how many brackets are open where the arm's body begins.
	var arms []int
	depth := 0
	endArms := func() {
		for len(arms) > 0 && depth <= arms[len(arms)-1] {
			arms = arms[:len(arms)-1]
			scopes = scopes[:len(scopes)-1]
		}
	}

	for i := 0; i < len(toks); i++ {
		tok := toks[i]
		switch tok.Type {
		case token.COMMA:
			endArms()
		case token.NEWLINE:
			if prev != token.ARROW {
				endArms()
			}
		case token.RBRACE, token.RPAREN, token.RBRACKET:
			depth--
			for len(arms) > 0 && depth < arms[len(arms)-1] {
				arms = arms[:len(arms)-1]
				scopes = scopes[:len(scopes)-1]
			}
		case token.LPAREN, token.LBRACKET:
			depth++
		}
		switch tok.Type {
		case token.COMMENT:
			out = append(out, tok)
			continue
		case token.ARROW:
			scope := map[string]bool{}
			for _, n := range patternNames(toks, i) {
				scope[n] = true
			}
			scopes = append(scopes, scope)
			arms = append(arms, depth)
		case token.IMPORT:
			if name := importName(toks, i); name != "" {
				bind(name)
			}
		case token.LBRACE:
			depth++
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
			names, end := paramNames(toks, i)
			if bodyFollows(toks, end) {
				pending = append(pending, names...)
			}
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
func paramNames(toks []token.Token, i int) ([]string, int) {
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
	return names, j
}

// bodyFollows reports whether a `{` follows toks[j], past a result type: a
// lambda written without braces, or a function type, has no block for its
// parameters to be bound in.
func bodyFollows(toks []token.Token, j int) bool {
	for ; j < len(toks); j++ {
		switch toks[j].Type {
		case token.LBRACE:
			return true
		case token.IDENT, token.FUNC, token.LPAREN, token.RPAREN, token.COMMA, token.LBRACKET, token.RBRACKET, token.DOT:
		default:
			return false
		}
	}
	return false
}

// patternNames lists the names the pattern before the `=>` at toks[arrow]
// binds: the lower-case names inside a constructor's parentheses.
func patternNames(toks []token.Token, arrow int) []string {
	start, nest := arrow, 0
	for ; start > 0; start-- {
		t := toks[start-1].Type
		if t == token.NEWLINE || t == token.LBRACE {
			break
		}
		if t == token.RPAREN {
			nest++
		} else if t == token.LPAREN {
			nest--
		} else if t == token.COMMA && nest == 0 {
			break
		}
	}
	var names []string
	for j := start; j < arrow; j++ {
		if toks[j].Type == token.IF {
			break
		}
		if toks[j].Type != token.IDENT || j == start {
			continue
		}
		lit := toks[j].Literal
		before, after := toks[j-1].Type, toks[j+1].Type
		if (before == token.LPAREN || before == token.COMMA) &&
			after != token.LPAREN && after != token.DOT && after != token.LBRACKET &&
			lit != "_" && !unicode.IsUpper([]rune(lit)[0]) {
			names = append(names, lit)
		}
	}
	return names
}

var majorVersion = regexp.MustCompile(`^v[0-9]+$`)

// importName is the name the `import` at toks[i] gives its package: the one
// written before the path, or else the last element of the path.
func importName(toks []token.Token, i int) string {
	var idents []string
	for j := i + 1; j < len(toks); j++ {
		switch toks[j].Type {
		case token.IDENT:
			idents = append(idents, toks[j].Literal)
			continue
		case token.STRING:
			if n := len(idents); n > 0 && !(n == 1 && idents[0] == "go") {
				return idents[n-1]
			}
			path, _, _ := strings.Cut(strings.Trim(toks[j].Literal, `"`), "@")
			parts := strings.Split(path, "/")
			last := parts[len(parts)-1]
			if majorVersion.MatchString(last) && len(parts) > 1 {
				last = parts[len(parts)-2]
			}
			last, _, _ = strings.Cut(last, ".")
			return last
		}
		return ""
	}
	return ""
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
