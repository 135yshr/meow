package parser_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

// := is Whisker's binding, not meow's: meow binds with nyan (or a bare name)
// and has no :=, and the two forms it has still read as they did (#242).
func TestMeowHasNoColonEquals(t *testing.T) {
	_, errs := parser.New(lexer.New("x := 1\n", "t.nyan").Tokens()).Parse()
	if len(errs) == 0 {
		t.Fatal("accepted x := 1 in meow")
	}
	for _, src := range []string{"nyan x = 1\n", "x = 5\n", "nyan x int = 1\n"} {
		if _, errs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse(); len(errs) > 0 {
			t.Errorf("%q: %v", src, errs)
		}
	}
}
