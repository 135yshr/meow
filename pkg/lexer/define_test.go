package lexer_test

import (
	"slices"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/token"
)

// A lone | is the bar of `int | error`; || and the pipes keep their own tokens.
func TestLoneBarIsOneToken(t *testing.T) {
	type tc struct {
		d    *dialect.Dialect
		src  string
		want []token.TokenType
	}
	for _, c := range []tc{
		{dialect.Meow, "a |=| f", []token.TokenType{token.IDENT, token.PIPE, token.IDENT, token.EOF}},
		{dialect.Meow, "int | furball", []token.TokenType{token.TYPE_INT, token.BAR, token.TYPE_ERROR, token.EOF}},
		{dialect.Meow, "int|furball", []token.TokenType{token.TYPE_INT, token.BAR, token.TYPE_ERROR, token.EOF}},
		{dialect.Meow, "a || b", []token.TokenType{token.IDENT, token.OR, token.IDENT, token.EOF}},
	} {
		var got []token.TokenType
		for _, tok := range collect(lexer.NewWithDialect(c.src, "t", c.d)) {
			got = append(got, tok.Type)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q lexes to %v, want %v", c.src, got, c.want)
		}
	}
}

// ? is one token (#254).
func TestQuestionMarkIsOneToken(t *testing.T) {
	for _, d := range []*dialect.Dialect{dialect.Meow} {
		var got []token.TokenType
		for _, tok := range collect(lexer.NewWithDialect("f()?", "t", d)) {
			got = append(got, tok.Type)
		}
		want := []token.TokenType{token.IDENT, token.LPAREN, token.RPAREN, token.QUESTION, token.EOF}
		if !slices.Equal(got, want) {
			t.Errorf("%s: f()? lexes to %v, want %v", d.Name, got, want)
		}
	}
}
