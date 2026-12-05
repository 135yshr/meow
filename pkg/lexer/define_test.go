package lexer_test

import (
	"slices"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/token"
)

// := is one token, and the colon of a dict literal or a type is still its own.
func TestColonEqualsIsOneToken(t *testing.T) {
	for src, want := range map[string][]token.TokenType{
		"x := 1":        {token.IDENT, token.DEFINE, token.INT, token.EOF},
		"x:=1":          {token.IDENT, token.DEFINE, token.INT, token.EOF},
		"x = 1":         {token.IDENT, token.ASSIGN, token.INT, token.EOF},
		`{"a": 1}`:      {token.LBRACE, token.STRING, token.COLON, token.INT, token.RBRACE, token.EOF},
		"x uint8 := 25": {token.IDENT, token.IDENT, token.DEFINE, token.INT, token.EOF},
	} {
		var got []token.TokenType
		for _, tok := range collect(lexer.NewWithDialect(src, "t.wsk", dialect.Whisker)) {
			got = append(got, tok.Type)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q lexes to %v, want %v", src, got, want)
		}
	}
	if tok := collect(lexer.NewWithDialect("x := 1", "t.wsk", dialect.Whisker))[1]; tok.Literal != ":=" {
		t.Errorf("literal is %q, want :=", tok.Literal)
	}
}

// A lone | is the bar of `int | error`; || and the pipes keep their own tokens.
func TestLoneBarIsOneToken(t *testing.T) {
	type tc struct {
		d    *dialect.Dialect
		src  string
		want []token.TokenType
	}
	for _, c := range []tc{
		{dialect.Whisker, "int | error", []token.TokenType{token.IDENT, token.BAR, token.IDENT, token.EOF}},
		{dialect.Whisker, "int|error", []token.TokenType{token.IDENT, token.BAR, token.IDENT, token.EOF}},
		{dialect.Whisker, "a || b", []token.TokenType{token.IDENT, token.OR, token.IDENT, token.EOF}},
		{dialect.Whisker, "a |> f", []token.TokenType{token.IDENT, token.PIPE, token.IDENT, token.EOF}},
		{dialect.Meow, "a |=| f", []token.TokenType{token.IDENT, token.PIPE, token.IDENT, token.EOF}},
		{dialect.Meow, "int | furball", []token.TokenType{token.TYPE_INT, token.BAR, token.TYPE_ERROR, token.EOF}},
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

// ? is one token, in both dialects (#254).
func TestQuestionMarkIsOneToken(t *testing.T) {
	for _, d := range []*dialect.Dialect{dialect.Meow, dialect.Whisker} {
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
