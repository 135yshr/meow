package formatter

import (
	"strings"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/token"
)

// oldSums are the names meow wrote the built-in sum types and their
// constructors with before they were cat words, each with the word that
// replaced it.
var oldSums = map[string]string{
	"Option": "hunt",
	"Result": "landing",
	"Some":   "caught",
	"None":   "missed",
	"Ok":     "landed",
	"Err":    "tumbled",
}

// oldBuiltins are the names meow gave a builtin before it had a cat word, each
// with the word that replaced it.
var oldBuiltins = map[string]string{
	"range":       "pace",
	"each":        "prowl",
	"flat_map":    "knead",
	"keys":        "scent",
	"get":         "snag",
	"find":        "stalk",
	"unwrap_or":   "settle",
	"parse_int":   "chew_int",
	"parse_float": "chew_float",
	"to_string":   "voice",
	"to_float":    "fluff",
	"truncate":    "clip",
}

// migrateSums writes meow's Option, Result, Some, None, Ok and Err as hunt,
// landing, caught, missed, landed and tumbled, where the program does not
// declare a type or variant of the name for itself: that one is its own, and
// stays as it is. It reads tokens only, so that it works on a source the parser
// refuses for the old names. Strings and comments are never touched.
func migrateSums(d *dialect.Dialect, toks []token.Token) []token.Token {
	declared := declaredNames(toks)
	out := make([]token.Token, len(toks))
	copy(out, toks)
	for i, t := range toks {
		word, ok := oldSums[t.Literal]
		if t.Type != token.IDENT || !ok || declared[t.Literal] {
			continue
		}
		if i > 0 && toks[i-1].Type == token.DOT {
			continue
		}
		out[i].Type = d.Lookup(word)
		out[i].Literal = word
	}
	return out
}

// declaredNames are the type and variant names a program declares with kitty,
// breed or collar, read from tokens alone.
func declaredNames(toks []token.Token) map[string]bool {
	declared := map[string]bool{}
	next := func(from int) int {
		for j := from; j < len(toks); j++ {
			if toks[j].Type != token.NEWLINE && toks[j].Type != token.COMMENT {
				return j
			}
		}
		return len(toks) - 1
	}
	for i, t := range toks {
		switch t.Type {
		case token.STRUCT, token.ALIAS, token.NEWTYPE:
		default:
			continue
		}
		n := next(i + 1)
		if toks[n].Type != token.IDENT {
			continue
		}
		declared[toks[n].Literal] = true
		if t.Type != token.STRUCT {
			continue
		}
		// The variants of a sum kitty: the names that begin an entry of its body.
		open := n
		for open < len(toks) && toks[open].Type != token.LBRACE && toks[open].Type != token.NEWLINE {
			if toks[open].Type == token.LBRACKET {
				open = matching(toks, open)
				if open < 0 {
					break
				}
			}
			open++
		}
		if open < 0 || open >= len(toks) || toks[open].Type != token.LBRACE {
			continue
		}
		closing := matching(toks, open)
		if closing < 0 {
			continue
		}
		depth := 0
		start := true
		for j := open; j <= closing; j++ {
			switch toks[j].Type {
			case token.LPAREN, token.LBRACKET, token.LBRACE:
				depth++
				start = j == open
			case token.RPAREN, token.RBRACKET, token.RBRACE:
				depth--
			case token.NEWLINE, token.COMMA:
				start = depth == 1
			case token.COMMENT:
			case token.IDENT:
				if depth == 1 && start {
					declared[toks[j].Literal] = true
				}
				start = false
			default:
				start = false
			}
		}
	}
	return declared
}

// renameBuiltins is the one step of the meow migration that needs to know what
// the program binds: a builtin of the old name is the cat word, unless the
// program declares or binds the old name itself. bound answers that. A name that
// is a member (`x.get`) or a label (`get:`) is not the builtin either.
func renameBuiltins(toks []token.Token, bound func(string) bool) map[int]string {
	renames := map[int]string{}
	for i, t := range toks {
		word, ok := oldBuiltins[t.Literal]
		if t.Type != token.IDENT || !ok || bound(t.Literal) {
			continue
		}
		// A member (`x.get`) and a function being declared (`meow get(`)
		// are not the builtin.
		if i > 0 && (toks[i-1].Type == token.DOT || toks[i-1].Type == token.FUNC) {
			continue
		}
		if i+1 < len(toks) && toks[i+1].Type == token.COLON {
			continue
		}
		renames[i] = word
	}
	return renames
}

// renameCatBuiltins puts the cat words in place of meow's old builtin names.
func renameCatBuiltins(m *migration) {
	bound := func(name string) bool { return m.bound[name] || m.funcDeclared(name) }
	for i, word := range renameBuiltins(m.toks, bound) {
		m.replaces[i] = []token.Token{{Type: token.IDENT, Literal: word, Pos: m.toks[i].Pos}}
	}
}

// RewriteNames applies the name migration to source and changes nothing else
// in it: no whitespace is reformatted and no comment touched, which is what a
// caller that holds a source inside another text (an example in a test, a code
// block in a document) needs. It is the move to the cat words for the old
// builtin names and for Option, Result, Some, None, Ok and Err.
func RewriteNames(d *dialect.Dialect, source, filename string) string {
	return rewriteMeow(d, source, filename)
}

// rewriteMeow is RewriteNames for meow: the old builtin and sum names are the
// cat words, in the source as written and nothing else changed.
func rewriteMeow(d *dialect.Dialect, source, filename string) string {
	lex := func(src string) []token.Token {
		var toks []token.Token
		for tok := range lexer.NewWithDialect(src, filename, d).Tokens() {
			toks = append(toks, tok)
			if tok.Type == token.EOF {
				break
			}
		}
		return toks
	}
	toks := lex(source)
	source = editSource(source, toks, migrateSums(d, toks))
	toks = lex(source)

	bound := tokenBound(toks)
	if prog := parseSource(d, source, filename); prog != nil {
		m := &migration{d: d, toks: toks, at: map[token.Position]int{}, funcs: map[string]funcInfo{}}
		m.survey(prog)
		bound = func(name string) bool { return m.bound[name] || m.funcDeclared(name) }
	}
	moved := make([]token.Token, len(toks))
	copy(moved, toks)
	for i, word := range renameBuiltins(toks, bound) {
		moved[i].Literal = word
	}
	return editSource(source, toks, moved)
}

// tokenBound is what can be told of the names a program binds when it does not
// parse: a name after a binding keyword or `meow`, or one that is a parameter
// (a name followed by a type, inside the parentheses after a function's name).
func tokenBound(toks []token.Token) func(string) bool {
	names := map[string]bool{}
	for i, t := range toks {
		if (t.Type == token.LET || t.Type == token.FUNC) && i+1 < len(toks) && toks[i+1].Type == token.IDENT {
			names[toks[i+1].Literal] = true
		}
	}
	return func(name string) bool { return names[name] }
}

// editSource writes into source each token of moved that differs from the one
// of toks at its place, and changes nothing else: no whitespace is
// reformatted and no comment touched. Edits go from the last token to the
// first, so an earlier column is still where it was read.
func editSource(source string, toks, moved []token.Token) string {
	lines := strings.Split(source, "\n")
	for i := len(toks) - 1; i >= 0; i-- {
		if toks[i].Literal == moved[i].Literal {
			continue
		}
		line := []rune(lines[toks[i].Pos.Line-1])
		col := toks[i].Pos.Column - 1
		n := len([]rune(toks[i].Literal))
		if col < 0 || col+n > len(line) || string(line[col:col+n]) != toks[i].Literal {
			continue
		}
		lines[toks[i].Pos.Line-1] = string(line[:col]) + moved[i].Literal + string(line[col+n:])
	}
	return strings.Join(lines, "\n")
}
