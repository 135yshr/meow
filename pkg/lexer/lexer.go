package lexer

import (
	"iter"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// Lexer tokenizes source code of one dialect.
type Lexer struct {
	input   string
	file    string
	pos     int
	line    int
	col     int
	dialect *dialect.Dialect
}

// New creates a new Lexer for meow source.
func New(input, file string) *Lexer {
	return NewWithDialect(input, file, dialect.Meow)
}

// NewWithDialect creates a new Lexer that reads the source as the given
// dialect: its keywords, its comments and its pipe.
func NewWithDialect(input, file string, d *dialect.Dialect) *Lexer {
	// A byte order mark is how some editors mark a UTF-8 file; it is not source.
	input = strings.TrimPrefix(input, "\uFEFF")
	return &Lexer{
		input:   input,
		file:    file,
		pos:     0,
		line:    1,
		col:     1,
		dialect: d,
	}
}

// at reports whether the input continues with s from the current position.
func (l *Lexer) at(s string) bool {
	return s != "" && strings.HasPrefix(l.input[l.pos:], s)
}

// skip advances past n runes.
func (l *Lexer) skip(n int) {
	for range n {
		l.advance()
	}
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.input[l.pos:])
	return r
}

func (l *Lexer) advance() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	r, size := utf8.DecodeRuneInString(l.input[l.pos:])
	l.pos += size
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

func (l *Lexer) peekAt(offset int) rune {
	p := l.pos + offset
	if p >= len(l.input) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.input[p:])
	return r
}

func (l *Lexer) makeToken(typ token.TokenType, lit string, pos token.Position) token.Token {
	return token.Token{Type: typ, Literal: lit, Pos: pos}
}

func (l *Lexer) currentPos() token.Position {
	return token.Position{File: l.file, Line: l.line, Column: l.col}
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) {
		r := l.peek()
		if r == ' ' || r == '\t' || r == '\r' {
			l.advance()
		} else {
			break
		}
	}
}

func (l *Lexer) readString() token.Token {
	pos := l.currentPos()
	l.advance() // skip opening quote
	start := l.pos
	for l.pos < len(l.input) {
		r := l.peek()
		if r == '"' {
			lit := l.input[start:l.pos]
			l.advance() // skip closing quote
			return l.makeToken(token.STRING, lit, pos)
		}
		if r == '\\' {
			l.advance() // skip backslash
		}
		l.advance()
	}
	return l.makeToken(token.ILLEGAL, l.input[start:l.pos], pos)
}

func (l *Lexer) readNumber() token.Token {
	pos := l.currentPos()
	start := l.pos
	isFloat := false
	for l.pos < len(l.input) {
		r := l.peek()
		if r == '.' && unicode.IsDigit(l.peekAt(1)) {
			if isFloat {
				break
			}
			isFloat = true
			l.advance()
			continue
		}
		if !unicode.IsDigit(r) {
			break
		}
		l.advance()
	}
	lit := l.input[start:l.pos]
	if isFloat {
		return l.makeToken(token.FLOAT, lit, pos)
	}
	return l.makeToken(token.INT, lit, pos)
}

func (l *Lexer) readIdent() token.Token {
	pos := l.currentPos()
	start := l.pos
	for l.pos < len(l.input) {
		r := l.peek()
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			break
		}
		l.advance()
	}
	lit := l.input[start:l.pos]
	return l.makeToken(l.dialect.Lookup(lit), lit, pos)
}

func (l *Lexer) readLineComment() token.Token {
	pos := l.currentPos()
	start := l.pos
	for l.pos < len(l.input) && l.peek() != '\n' {
		l.advance()
	}
	return l.makeToken(token.COMMENT, l.input[start:l.pos], pos)
}

func (l *Lexer) readBlockComment() token.Token {
	pos := l.currentPos()
	l.skip(utf8.RuneCountInString(l.dialect.BlockOpen))
	start := l.pos
	for l.pos < len(l.input) {
		if l.at(l.dialect.BlockClose) {
			lit := l.input[start:l.pos]
			l.skip(utf8.RuneCountInString(l.dialect.BlockClose))
			tok := l.makeToken(token.COMMENT, lit, pos)
			tok.BlockComment = true
			return tok
		}
		l.advance()
	}
	return l.makeToken(token.ILLEGAL, l.input[start:l.pos], pos)
}

// Tokens returns an iterator over all tokens in the source.
func (l *Lexer) Tokens() iter.Seq[token.Token] {
	return func(yield func(token.Token) bool) {
		for {
			l.skipWhitespace()
			if l.pos >= len(l.input) {
				yield(l.makeToken(token.EOF, "", l.currentPos()))
				return
			}
			pos := l.currentPos()
			r := l.peek()

			// Comments and the pipe are spelled by the dialect, and each opens
			// with a character that is also an operator of its own, so they are
			// tried first.
			switch {
			case l.at(l.dialect.BlockOpen):
				if !yield(l.readBlockComment()) {
					return
				}
				continue
			case l.at(l.dialect.LineComment):
				if !yield(l.readLineComment()) {
					return
				}
				continue
			case l.at(l.dialect.Pipe):
				l.skip(utf8.RuneCountInString(l.dialect.Pipe))
				if !yield(l.makeToken(token.PIPE, l.dialect.Pipe, pos)) {
					return
				}
				continue
			}

			switch {
			case r == '\n':
				l.advance()
				if !yield(l.makeToken(token.NEWLINE, "\n", pos)) {
					return
				}
			case r == '"':
				if !yield(l.readString()) {
					return
				}
			case unicode.IsDigit(r):
				if !yield(l.readNumber()) {
					return
				}
			case unicode.IsLetter(r) || r == '_':
				if !yield(l.readIdent()) {
					return
				}
			case r == '+':
				l.advance()
				if !yield(l.makeToken(token.PLUS, "+", pos)) {
					return
				}
			case r == '*':
				l.advance()
				if !yield(l.makeToken(token.STAR, "*", pos)) {
					return
				}
			case r == '/':
				l.advance()
				if !yield(l.makeToken(token.SLASH, "/", pos)) {
					return
				}
			case r == '%':
				l.advance()
				if !yield(l.makeToken(token.PERCENT, "%", pos)) {
					return
				}
			case r == '(':
				l.advance()
				if !yield(l.makeToken(token.LPAREN, "(", pos)) {
					return
				}
			case r == ')':
				l.advance()
				if !yield(l.makeToken(token.RPAREN, ")", pos)) {
					return
				}
			case r == '{':
				l.advance()
				if !yield(l.makeToken(token.LBRACE, "{", pos)) {
					return
				}
			case r == '}':
				l.advance()
				if !yield(l.makeToken(token.RBRACE, "}", pos)) {
					return
				}
			case r == '[':
				l.advance()
				if !yield(l.makeToken(token.LBRACKET, "[", pos)) {
					return
				}
			case r == ']':
				l.advance()
				if !yield(l.makeToken(token.RBRACKET, "]", pos)) {
					return
				}
			case r == ',':
				l.advance()
				if !yield(l.makeToken(token.COMMA, ",", pos)) {
					return
				}
			case r == ':':
				l.advance()
				if !yield(l.makeToken(token.COLON, ":", pos)) {
					return
				}
			case r == '-':
				l.advance()
				if !yield(l.makeToken(token.MINUS, "-", pos)) {
					return
				}
			case r == '=':
				l.advance()
				if l.peek() == '=' {
					l.advance()
					if !yield(l.makeToken(token.EQ, "==", pos)) {
						return
					}
				} else if l.peek() == '>' {
					l.advance()
					if !yield(l.makeToken(token.ARROW, "=>", pos)) {
						return
					}
				} else {
					if !yield(l.makeToken(token.ASSIGN, "=", pos)) {
						return
					}
				}
			case r == '!':
				l.advance()
				if l.peek() == '=' {
					l.advance()
					if !yield(l.makeToken(token.NEQ, "!=", pos)) {
						return
					}
				} else {
					if !yield(l.makeToken(token.NOT, "!", pos)) {
						return
					}
				}
			case r == '<':
				l.advance()
				if l.peek() == '=' {
					l.advance()
					if !yield(l.makeToken(token.LTE, "<=", pos)) {
						return
					}
				} else {
					if !yield(l.makeToken(token.LT, "<", pos)) {
						return
					}
				}
			case r == '>':
				l.advance()
				if l.peek() == '=' {
					l.advance()
					if !yield(l.makeToken(token.GTE, ">=", pos)) {
						return
					}
				} else {
					if !yield(l.makeToken(token.GT, ">", pos)) {
						return
					}
				}
			case r == '&':
				l.advance()
				if l.peek() == '&' {
					l.advance()
					if !yield(l.makeToken(token.AND, "&&", pos)) {
						return
					}
				} else {
					if !yield(l.makeToken(token.ILLEGAL, "&", pos)) {
						return
					}
				}
			case r == '|':
				l.advance()
				if l.peek() == '|' {
					l.advance()
					if !yield(l.makeToken(token.OR, "||", pos)) {
						return
					}
				} else {
					if !yield(l.makeToken(token.ILLEGAL, "|", pos)) {
						return
					}
				}
			case r == '.':
				l.advance()
				if l.peek() == '.' {
					l.advance()
					if !yield(l.makeToken(token.DOTDOT, "..", pos)) {
						return
					}
				} else {
					if !yield(l.makeToken(token.DOT, ".", pos)) {
						return
					}
				}
			case r == '~':
				l.advance()
				if l.peek() == '>' {
					l.advance()
					if !yield(l.makeToken(token.TILDEARROW, "~>", pos)) {
						return
					}
				} else {
					if !yield(l.makeToken(token.ILLEGAL, "~", pos)) {
						return
					}
				}
			default:
				l.advance()
				if !yield(l.makeToken(token.ILLEGAL, string(r), pos)) {
					return
				}
			}
		}
	}
}
