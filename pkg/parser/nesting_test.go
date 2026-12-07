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

// A million parentheses, which would be a million frames of Go's stack and
// more, is a parse error like any other, and the parser comes back from it.
func TestParserSurvivesAMillionLevels(t *testing.T) {
	errs := nestingErrors(nestedParens(1_000_000))
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "nested too deeply") {
		t.Fatalf("errors = %v, want the one about nesting", errs)
	}
}

// Blocks count as well as expressions: an if inside an if inside an if.
func TestParserCountsBlocks(t *testing.T) {
	nested := func(n int) string {
		return strings.Repeat("sniff (true) {\n", n) + "nya(1)\n" + strings.Repeat("}\n", n)
	}
	if errs := nestingErrors(nested(900)); len(errs) != 0 {
		t.Fatalf("900 blocks: %v", errs)
	}
	errs := nestingErrors(nested(1100))
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "nested too deeply") {
		t.Fatalf("1100 blocks: errors = %v, want the one about nesting", errs)
	}
}

// A chain of operators nests as deep as it is long: `1 + 1 + 1` is a sum of a
// sum, though the parser reads it in a loop. Every node that wraps the one on
// its left counts, so a chain of 1000 terms passes and 1001 does not.
func TestParserCountsChainsOfOperators(t *testing.T) {
	chains := map[string]func(n int) string{
		"sum":    func(n int) string { return "nyan x = 1" + strings.Repeat(" + 1", n-1) },
		"pipe":   func(n int) string { return "nyan x = 1" + strings.Repeat(" |=| f", n-1) },
		"member": func(n int) string { return "nyan x = a" + strings.Repeat(".b", n-1) },
		"call":   func(n int) string { return "nyan x = f" + strings.Repeat("()", n-1) },
		"index":  func(n int) string { return "nyan x = a" + strings.Repeat("[0]", n-1) },
	}
	for name, chain := range chains {
		t.Run(name, func(t *testing.T) {
			if errs := nestingErrors(chain(parser.MaxNesting)); len(errs) != 0 {
				t.Fatalf("%d terms: %v", parser.MaxNesting, errs)
			}
			errs := nestingErrors(chain(parser.MaxNesting + 1))
			if len(errs) != 1 || errs[0].Message != "expression nested too deeply (more than 1000 levels)" {
				t.Fatalf("%d terms: errors = %v, want the one about nesting", parser.MaxNesting+1, errs)
			}
			if errs = nestingErrors(chain(300_000)); len(errs) != 1 {
				t.Fatalf("300000 terms: errors = %v, want one", errs)
			}
		})
	}
}
