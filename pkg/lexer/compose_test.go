package lexer_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/token"
)

func TestComposeOperatorsAreOneTokenEach(t *testing.T) {
	for _, d := range []*dialect.Dialect{dialect.Meow, dialect.Whisker} {
		var got []token.TokenType
		for _, tok := range collect(lexer.NewWithDialect("a >> b << c > d >= e < f <= g", "t", d)) {
			if tok.Type != token.IDENT && tok.Type != token.EOF {
				got = append(got, tok.Type)
			}
		}
		want := []token.TokenType{token.COMPOSE_R, token.COMPOSE_L, token.GT, token.GTE, token.LT, token.LTE}
		if len(got) != len(want) {
			t.Fatalf("%s: got %v, want %v", d.Name, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s: token %d is %v, want %v", d.Name, i, got[i], want[i])
			}
		}
	}
}

// The bar of an update is a token of its own beside the pipe's, in both
// dialects.
func TestTheBarOfAnUpdateIsNotThePipe(t *testing.T) {
	for _, tc := range []struct {
		d    *dialect.Dialect
		pipe string
	}{{dialect.Meow, "|=|"}, {dialect.Whisker, "|>"}} {
		var got []token.TokenType
		for _, tok := range collect(lexer.NewWithDialect("{ u | a: 1 } "+tc.pipe+" f", "t", tc.d)) {
			if tok.Type == token.BAR || tok.Type == token.PIPE {
				got = append(got, tok.Type)
			}
		}
		if len(got) != 2 || got[0] != token.BAR || got[1] != token.PIPE {
			t.Errorf("%s: got %v, want a bar then the pipe", tc.d.Name, got)
		}
	}
}
