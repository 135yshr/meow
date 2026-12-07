package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

func nestedParens(n int) string {
	return "x := " + strings.Repeat("(", n) + "1" + strings.Repeat(")", n) + "\n"
}

// Expressions may be nested 1000 deep and no deeper, as in meow.
func TestParserAcceptsNestingUpToTheLimit(t *testing.T) {
	if _, errs := whisker.Parse(nestedParens(parser.MaxNesting), "deep.wsk"); len(errs) != 0 {
		t.Fatalf("%d levels of parentheses: %v", parser.MaxNesting, errs)
	}
}

func TestParserRefusesNestingPastTheLimit(t *testing.T) {
	_, errs := whisker.Parse(nestedParens(parser.MaxNesting+1), "deep.wsk")
	if len(errs) != 1 {
		t.Fatalf("got %d errors, want 1: %v", len(errs), errs)
	}
	e := errs[0]
	if want := "expression nested too deeply (more than 1000 levels)"; e.Message != want {
		t.Errorf("message = %q, want %q", e.Message, want)
	}
	if e.Pos.File != "deep.wsk" || e.Pos.Line != 1 || e.Pos.Column == 0 {
		t.Errorf("position = %v, want where the too-deep expression begins", e.Pos)
	}
}

func TestParserSurvivesAMillionLevels(t *testing.T) {
	_, errs := whisker.Parse(nestedParens(1_000_000), "deep.wsk")
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "nested too deeply") {
		t.Fatalf("errors = %v, want the one about nesting", errs)
	}
}

// Blocks count as well as expressions.
func TestParserCountsBlocks(t *testing.T) {
	nested := func(n int) string {
		return strings.Repeat("if true {\n", n) + "print(1)\n" + strings.Repeat("}\n", n)
	}
	if _, errs := whisker.Parse(nested(900), "deep.wsk"); len(errs) != 0 {
		t.Fatalf("900 blocks: %v", errs)
	}
	_, errs := whisker.Parse(nested(1100), "deep.wsk")
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "nested too deeply") {
		t.Fatalf("1100 blocks: errors = %v, want the one about nesting", errs)
	}
}
