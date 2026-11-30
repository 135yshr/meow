package dialect_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/builtins"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

func TestMeowReservesItsCatWordsUnderNeutralTokens(t *testing.T) {
	for word, want := range map[string]token.TokenType{
		"nyan":  token.LET,
		"meow":  token.FUNC,
		"bring": token.RETURN,
		"purr":  token.FOR,
		"paw":   token.LAMBDA,
		"trill": token.PURE,
		"int":   token.TYPE_INT,
	} {
		if got := dialect.Meow.Lookup(word); got != want {
			t.Errorf("Lookup(%q) = %v, want %v", word, got, want)
		}
	}
}

func TestMeowDoesNotReserveOtherDialectsWords(t *testing.T) {
	for _, word := range []string{"let", "fn", "return", "type", "match"} {
		if got := dialect.Meow.Lookup(word); got != token.IDENT {
			t.Errorf("Lookup(%q) = %v, want IDENT", word, got)
		}
	}
}

func TestMeowHasThirtyFourKeywords(t *testing.T) {
	if got := len(dialect.Meow.Keywords()); got != 34 {
		t.Errorf("meow reserves %d words, want 34", got)
	}
}

func TestMeowNamesTokensAsItsErrorsAlwaysHave(t *testing.T) {
	for typ, want := range map[token.TokenType]string{
		token.LET:        "NYAN",
		token.FUNC:       "MEOW",
		token.TYPE_ERROR: "TYPE_FURBALL",
		token.IDENT:      "IDENT",
		token.PIPE:       "PIPE",
	} {
		if got := dialect.Meow.TokenName(typ); got != want {
			t.Errorf("TokenName(%v) = %q, want %q", typ, got, want)
		}
	}
}

func TestMeowReachesEveryBuiltinByItsOwnName(t *testing.T) {
	for _, name := range builtins.Names() {
		got, ok := dialect.Meow.Builtin(name)
		if !ok || got != name {
			t.Errorf("Builtin(%q) = %q, %v; want %q, true", name, got, ok, name)
		}
		if back, _ := dialect.Meow.BuiltinName(name); back != name {
			t.Errorf("BuiltinName(%q) = %q, want %q", name, back, name)
		}
	}
	if _, ok := dialect.Meow.Builtin("print"); ok {
		t.Error("print reaches a builtin in meow, want it left to the program")
	}
}

func TestSpellingAnswersTheWordForAToken(t *testing.T) {
	if got, ok := dialect.Meow.Spelling(token.LET); !ok || got != "nyan" {
		t.Errorf("Spelling(LET) = %q, %v; want nyan", got, ok)
	}
	if _, ok := dialect.Meow.Spelling(token.TYPE); ok {
		t.Error("meow spells TYPE, want no spelling")
	}
}
