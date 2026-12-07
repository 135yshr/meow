package parser_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

// nestedParens is a program whose one expression sits inside n pairs of
// parentheses.
func nestedParens(n int) string {
	return "nyan x = " + strings.Repeat("(", n) + "1" + strings.Repeat(")", n)
}

func nestingErrors(src string) []*parser.ParseError {
	_, errs := parser.New(lexer.New(src, "deep.nyan").Tokens()).Parse()
	return errs
}

// Expressions may be nested 1000 deep and no deeper: a person never gets near,
// and the passes that walk the tree one frame per level are safe from the rest.
func TestParserAcceptsNestingUpToTheLimit(t *testing.T) {
	if errs := nestingErrors(nestedParens(parser.MaxNesting)); len(errs) != 0 {
		t.Fatalf("%d levels of parentheses: %v", parser.MaxNesting, errs)
	}
}

func TestParserRefusesNestingPastTheLimit(t *testing.T) {
	errs := nestingErrors(nestedParens(parser.MaxNesting + 1))
	if len(errs) != 1 {
		t.Fatalf("got %d errors, want 1: %v", len(errs), errs)
	}
	e := errs[0]
	if want := "expression nested too deeply (more than 1000 levels)"; e.Message != want {
		t.Errorf("message = %q, want %q", e.Message, want)
	}
	if want := "deep.nyan:1:"; !strings.HasPrefix(e.Error(), want) || !strings.HasSuffix(e.Error(), ", nya~") {
		t.Errorf("error = %q, want a position %q... and the cat's voice", e.Error(), want)
	}
	if e.Pos.Line != 1 || e.Pos.Column == 0 {
		t.Errorf("position = %v, want where the too-deep expression begins", e.Pos)
	}
}
