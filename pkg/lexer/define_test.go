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
