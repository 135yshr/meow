package parser_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

// The keyword token types have neutral names now (LET, FUNC, ...). A meow
// program's syntax errors still name them the way they always did.
func TestSyntaxErrorsNameTokensAsMeowAlwaysHas(t *testing.T) {
	for src, want := range map[string]string{
		"trill nyan x = 1\n": "functions are pure by default; remove trill (mark side effects with pounce instead)",
		"nyan meow = 1\n":    "expected IDENT but got MEOW",
		"nyan x = bring\n":   "bring was removed: a function gives the value",
		"nyan x := 1\n":      `expected ASSIGN but got COLON_ASSIGN (":=")`,
	} {
		_, errs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
		var msgs []string
		for _, e := range errs {
			msgs = append(msgs, e.Error())
		}
		if got := strings.Join(msgs, "\n"); !strings.Contains(got, want) {
			t.Errorf("%q: errors\n%s\nwant one containing %q", src, got, want)
		}
	}
}
