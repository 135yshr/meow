package formatter

import (
	"slices"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// rewriteCatch moves a program over to the handler spellings of #238.
//
// In a dialect that writes the operator `~>`, `x ~> paw(err) { ... }` becomes
// `x ~> err { ... }`: the function written after the operator is no longer
// called, so the handler is a name and a block.
//
// In a dialect with a catch word, Whisker's retired `recover(x, v)` and
// `x |> recover(v)` become `x catch v`, and a function literal for v,
// `fn(err) { ... }`, becomes the handler form `x catch err { ... }`.
//
// The formatter reads tokens, not a tree, so a form that cannot be moved with
// no risk of changing what it means is left as written, and the compiler's
// error for it says what to write. That is a call spread over several lines
// or holding a comment, a pipe whose left side is not the whole expression,
// and a value that is a variable holding a function (which was called, and is
// not now: only the linter can tell).
func rewriteCatch(toks []token.Token, d *dialect.Dialect) []token.Token {
	if d.Catch == "" {
		return rewriteTailHandlers(toks)
	}
	if declaresOwnRecover(toks) {
		return toks
	}
	return convertRecovers(toks, d.Catch)
}

// rewriteTailHandlers drops the `paw( )` around the name of
// `~> paw(err) { ... }`. It does so only when the function literal is the whole
// of the right side: a call, an operator or a pipe after its closing brace
// would make `~> err { ... }` mean something else. A parameter list that holds
// a comment or a line break is left as written too.
func rewriteTailHandlers(in []token.Token) []token.Token {
	out := make([]token.Token, 0, len(in))
	for i := 0; i < len(in); i++ {
		out = append(out, in[i])
		if in[i].Type != token.TILDEARROW || i+5 >= len(in) {
			continue
		}
		// paw(err) { ... }, or paw(err furball) { ... } with the type written.
		if in[i+1].Type != token.LAMBDA || in[i+2].Type != token.LPAREN || in[i+3].Type != token.IDENT {
			continue
		}
		closeParen := matching(in, i+2)
		if closeParen < 0 || closeParen+1 >= len(in) || in[closeParen+1].Type != token.LBRACE ||
			slices.ContainsFunc(in[i+4:closeParen], func(t token.Token) bool {
				return t.Type == token.COMMA || t.Type == token.COMMENT || t.Type == token.NEWLINE
			}) {
			continue
		}
		closeBrace := matching(in, closeParen+1)
		if closeBrace < 0 || !cleanEnd(in, closeBrace+1, token.TILDEARROW) {
			continue
		}
		out = append(out, in[i+3])
		i = closeParen
	}
	return out
}

// declaresOwnRecover reports whether the program binds the name recover in any
// way: a function or type declared with it, a variable, a parameter, a loop or
// pattern binding. The parser reads every recover as an ordinary call then, so
// the rewrite must not touch one. It is deliberately wider than the parser: any
// use of the word that is not a call, and not a member, counts.
func declaresOwnRecover(toks []token.Token) bool {
	for i, t := range toks {
		if t.Type != token.IDENT || t.Literal != "recover" {
			continue
		}
		prev := token.ILLEGAL
		if i > 0 {
			prev = toks[i-1].Type
		}
		if prev == token.DOT {
			continue
		}
		call := i+1 < len(toks) && toks[i+1].Type == token.LPAREN
		if !call || prev == token.FUNC || prev == token.TYPE {
			return true
		}
	}
	return false
}

// isRecoverAt reports whether toks[i] is a recover call: the name, a
// parenthesis, and nothing before it that makes it a member or a declaration.
func isRecoverAt(toks []token.Token, i int) bool {
	if toks[i].Type != token.IDENT || toks[i].Literal != "recover" || i+1 >= len(toks) || toks[i+1].Type != token.LPAREN {
		return false
	}
	if i > 0 {
		switch toks[i-1].Type {
		case token.DOT, token.FUNC, token.TYPE:
			return false
		}
	}
	return true
}

// matching answers the index of the bracket closing the one at toks[open], or
// -1.
func matching(toks []token.Token, open int) int {
	depth := 0
	for j := open; j < len(toks); j++ {
		switch toks[j].Type {
		case token.LPAREN, token.LBRACKET, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACKET, token.RBRACE:
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

// splitArgs cuts the tokens between a call's parentheses at its top-level
// commas. ok is false when they hold a line break or a comment, which the
// rewrite does not try to carry over.
func splitArgs(toks []token.Token) (args [][]token.Token, ok bool) {
	depth, start := 0, 0
	for j, t := range toks {
		switch t.Type {
		case token.NEWLINE, token.COMMENT:
			return nil, false
		case token.LPAREN, token.LBRACKET, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACKET, token.RBRACE:
			depth--
		case token.COMMA:
			if depth == 0 {
				args = append(args, toks[start:j])
				start = j + 1
			}
		}
	}
	return append(args, toks[start:]), true
}

func isWord(t token.Token, word string) bool {
	return t.Type == token.IDENT && t.Literal == word
}

// hasTopLevelCatch reports whether toks hold the catch word outside any
// bracket: an expression that would need parentheses to be an operand.
func hasTopLevelCatch(toks []token.Token, word string) bool {
	depth := 0
	for _, t := range toks {
		switch t.Type {
		case token.LPAREN, token.LBRACKET, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACKET, token.RBRACE:
			depth--
		default:
			if depth == 0 && isWord(t, word) {
				return true
			}
		}
	}
	return false
}

func parenthesised(toks []token.Token) []token.Token {
	out := []token.Token{{Type: token.LPAREN, Literal: "(", Pos: toks[0].Pos}}
	out = append(out, toks...)
	return append(out, token.Token{Type: token.RPAREN, Literal: ")", Pos: toks[len(toks)-1].Pos})
}

// handlerOf reads v as `fn(name) { ... }` or `fn(name T) { ... }`: a function
// literal of one parameter. It answers the name and the block, braces
// included.
func handlerOf(v []token.Token) (name token.Token, block []token.Token, ok bool) {
	if len(v) < 6 || v[0].Type != token.FUNC || v[1].Type != token.LPAREN || v[2].Type != token.IDENT {
		return name, nil, false
	}
	closeParen := matching(v, 1)
	if closeParen < 0 || closeParen+1 >= len(v) || v[closeParen+1].Type != token.LBRACE {
		return name, nil, false
	}
	for _, t := range v[3:closeParen] {
		if t.Type == token.COMMA {
			return name, nil, false
		}
	}
	if matching(v, closeParen+1) != len(v)-1 {
		return name, nil, false
	}
	return v[2], v[closeParen+1:], true
}

// catchWord is the contextual word as a token.
func catchWord(word string, at token.Position) token.Token {
	return token.Token{Type: token.IDENT, Literal: word, Pos: at}
}

// afterOperand builds what follows an operand once it is caught for:
// ` catch v` or ` catch err { ... }`.
func afterOperand(word string, at token.Position, v []token.Token) []token.Token {
	if name, block, ok := handlerOf(v); ok {
		return slices.Concat([]token.Token{catchWord(word, at), name}, block)
	}
	if hasTopLevelCatch(v, word) {
		v = parenthesised(v)
	}
	return append([]token.Token{catchWord(word, at)}, v...)
}

// cleanBefore lists what may stand before an expression that is the whole of
// a value, so that the lowest-precedence operator inside it cannot capture
// anything outside; cleanAfter, what may follow it.
var cleanBefore = []token.TokenType{
	token.DEFINE, token.ASSIGN, token.RETURN, token.LPAREN, token.COMMA, token.LBRACKET,
	token.NEWLINE, token.LBRACE, token.ARROW, token.COLON,
}

var cleanAfter = []token.TokenType{
	token.NEWLINE, token.RPAREN, token.COMMA, token.RBRACKET, token.RBRACE, token.EOF, token.COMMENT,
}

// cleanEnd reports whether the expression ending just before toks[j] ends the
// value: what follows is one of cleanAfter (or an extra), and a line that
// follows does not open with a pipe, which would carry the expression on. Line
// breaks and comments are looked through, as the parsers differ on them.
func cleanEnd(toks []token.Token, j int, extra ...token.TokenType) bool {
	t := token.EOF
	if j < len(toks) {
		t = toks[j].Type
	}
	if !slices.Contains(cleanAfter, t) && !slices.Contains(extra, t) {
		return false
	}
	if t == token.NEWLINE || t == token.COMMENT {
		for ; j < len(toks) && (toks[j].Type == token.NEWLINE || toks[j].Type == token.COMMENT); j++ {
		}
		if j < len(toks) && toks[j].Type == token.PIPE {
			return false
		}
	}
	return true
}

// maxRecoverDepth is how deeply recover calls are rewritten inside one
// another. Each level reads the tokens again, so a deeper nest is left as
// written whole, which costs no more than a few levels did.
const maxRecoverDepth = 64

// convertRecovers rewrites each recover(x, v) and `|> recover(v)` it can.
func convertRecovers(toks []token.Token, word string) []token.Token {
	out, _ := convertRecoversAt(toks, word, 0, nonFunctionNames(toks))
	return out
}

// convertRecoversAt is convertRecovers at a nesting depth. It answers false
// when a recover inside toks is nested deeper than maxRecoverDepth, so that the
// call holding it can be kept whole as written.
func convertRecoversAt(toks []token.Token, word string, depth int, safe map[string]bool) (_ []token.Token, ok bool) {
	if depth > maxRecoverDepth {
		return nil, false
	}
	out := make([]token.Token, 0, len(toks))
	// prev is the last token written that is not a comment.
	prev := func() token.TokenType {
		for k := len(out) - 1; k >= 0; k-- {
			if out[k].Type != token.COMMENT {
				return out[k].Type
			}
		}
		return token.NEWLINE
	}

	for i := 0; i < len(toks); i++ {
		switch {
		case isRecoverAt(toks, i):
			closeParen := matching(toks, i+1)
			if closeParen < 0 {
				break
			}
			args, ok := splitArgs(toks[i+2 : closeParen])
			if !ok || len(args) != 2 || len(args[0]) == 0 || len(args[1]) == 0 {
				break
			}
			if mayBeFunction(args[1], safe) {
				break
			}
			x, okX := convertRecoversAt(args[0], word, depth+1, safe)
			v, okV := convertRecoversAt(args[1], word, depth+1, safe)
			if !okX || !okV {
				if depth > 0 {
					return nil, false
				}
				// Too deep: the whole call stays as written.
				out = append(out, toks[i:closeParen+1]...)
				i = closeParen
				continue
			}
			if hasTopLevelCatch(x, word) {
				x = parenthesised(x)
			}
			expr := append(slices.Clone(x), afterOperand(word, toks[i].Pos, v)...)
			// A recover call is an operand, so what stood around it must not
			// capture it now that it is a catch: parentheses keep it whole
			// unless the operand is the whole value.
			if !slices.Contains(cleanBefore, prev()) || !cleanEnd(toks, closeParen+1) {
				expr = parenthesised(expr)
			}
			out = append(out, expr...)
			i = closeParen
			continue

		case toks[i].Type == token.PIPE && i+2 < len(toks) && isRecoverAt(toks, i+1):
			closeParen := matching(toks, i+2)
			if closeParen < 0 || !cleanEnd(toks, closeParen+1) {
				break
			}
			args, ok := splitArgs(toks[i+3 : closeParen])
			if !ok || len(args) != 1 || len(args[0]) == 0 {
				break
			}
			if mayBeFunction(args[0], safe) {
				break
			}
			v, okV := convertRecoversAt(args[0], word, depth+1, safe)
			if !okV {
				if depth > 0 {
					return nil, false
				}
				out = append(out, toks[i:closeParen+1]...)
				i = closeParen
				continue
			}
			_, _, isHandler := handlerOf(v)
			if !pipeOperandIsWhole(out, isHandler) {
				break
			}
			// The line break before a |> that continued the chain is dropped,
			// since catch does not continue a line. Nothing may be written
			// after a comment, so a comment on the line above, or a line of
			// its own between, leaves the pipe as written.
			if n := len(out); n > 0 && out[n-1].Type == token.NEWLINE {
				if n > 1 && (out[n-2].Type == token.COMMENT || out[n-2].Type == token.NEWLINE) {
					break
				}
				out = out[:n-1]
			} else if n > 0 && out[n-1].Type == token.COMMENT {
				break
			}
			out = append(out, afterOperand(word, toks[i].Pos, v)...)
			i = closeParen
			continue
		}
		out = append(out, toks[i])
	}
	return out, true
}

// pipeOperandIsWhole reports whether what has been written ends in a pipe
// chain that begins an expression: nothing of lower precedence than the pipe
// stands before it in the same expression, so `catch` in its place takes the
// same operand `|> recover(v)` did. A handler is also refused in the header of
// an if, for or match, where `catch name {` would read the brace as the body.
func pipeOperandIsWhole(out []token.Token, handler bool) bool {
	depth := 0
	for k := len(out) - 1; k >= 0; k-- {
		t := out[k]
		switch t.Type {
		case token.RPAREN, token.RBRACKET, token.RBRACE:
			depth++
			continue
		case token.LPAREN, token.LBRACKET, token.LBRACE:
			if depth == 0 {
				return true
			}
			depth--
			continue
		}
		if depth > 0 {
			continue
		}
		switch t.Type {
		case token.NEWLINE:
			// A line that opens with |> continues the one above.
			if k+1 < len(out) && out[k+1].Type == token.PIPE {
				continue
			}
			return true
		case token.DEFINE, token.ASSIGN, token.RETURN, token.COMMA, token.ARROW, token.COLON:
			return true
		case token.IF, token.FOR, token.MATCH:
			return !handler
		case token.OR, token.AND, token.EQ, token.NEQ, token.LT, token.GT, token.LTE, token.GTE:
			return false
		}
		if t.Type == token.IDENT && t.Literal == "in" && k > 0 {
			// the subject of a for: a header
			return !handler
		}
	}
	return true
}

// followsCatchOperator reports whether toks[idx] comes right after the catch
// operator, a name that has an operand before it: `x catch (y)` is a default
// value in parentheses, where `catch(y)` would be a call of a name.
func followsCatchOperator(toks []token.Token, idx int) bool {
	if idx < 2 || !isWord(toks[idx-1], dialect.Whisker.Catch) {
		return false
	}
	return isExpressionEnd(toks[idx-2].Type)
}
