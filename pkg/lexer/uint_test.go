package lexer_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/token"
)

func TestUIntLiteral(t *testing.T) {
	tokens := collect(lexer.New("1024u 0u 7 3user", "test.nyan"))
	want := []struct {
		typ token.TokenType
		lit string
	}{
		{token.UINT, "1024u"}, {token.UINT, "0u"}, {token.INT, "7"},
		{token.INT, "3"}, {token.IDENT, "user"}, {token.EOF, ""},
	}
	if len(tokens) != len(want) {
		t.Fatalf("got %d tokens, want %d: %v", len(tokens), len(want), tokens)
	}
	for i, w := range want {
		if tokens[i].Type != w.typ || tokens[i].Literal != w.lit {
			t.Errorf("token[%d] = %v %q, want %v %q", i, tokens[i].Type, tokens[i].Literal, w.typ, w.lit)
		}
	}
}

// A float has no suffix: 1.5u is a float and a name.
func TestUIntNotAfterFloat(t *testing.T) {
	tokens := collect(lexer.New("1.5u", "test.nyan"))
	if tokens[0].Type != token.FLOAT || tokens[1].Type != token.IDENT {
		t.Fatalf("1.5u should be FLOAT then IDENT, got %v", tokens)
	}
}
