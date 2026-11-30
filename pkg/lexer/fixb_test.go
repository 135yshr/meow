package lexer_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/token"
)

func TestByteOrderMarkIsSkipped(t *testing.T) {
	tokens := collect(lexer.New("\xef\xbb\xbfnya(1)\n", "bom.nyan"))
	if tokens[0].Type != token.PRINT {
		t.Fatalf("first token is %v, want NYA", tokens[0].Type)
	}
	if tokens[0].Pos.Line != 1 || tokens[0].Pos.Column != 1 {
		t.Errorf("first token at %d:%d, want 1:1", tokens[0].Pos.Line, tokens[0].Pos.Column)
	}
}

func TestTrailingDotIsNotPartOfANumber(t *testing.T) {
	tokens := collect(lexer.New("5.", "t.nyan"))
	if tokens[0].Type != token.INT || tokens[0].Literal != "5" {
		t.Fatalf("first token is %v %q, want INT 5", tokens[0].Type, tokens[0].Literal)
	}
	tokens = collect(lexer.New("5.25 1..3", "t.nyan"))
	if tokens[0].Type != token.FLOAT || tokens[0].Literal != "5.25" {
		t.Fatalf("first token is %v %q, want FLOAT 5.25", tokens[0].Type, tokens[0].Literal)
	}
	if tokens[1].Type != token.INT || tokens[2].Type != token.DOTDOT {
		t.Errorf("1..3 lexed as %v %v", tokens[1].Type, tokens[2].Type)
	}
}
