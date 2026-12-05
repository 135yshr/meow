package dialect_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/builtins"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

func TestMeowReservesItsCatWordsUnderNeutralTokens(t *testing.T) {
	for word, want := range map[string]token.TokenType{
		"nyan":   token.LET,
		"meow":   token.FUNC,
		"bring":  token.RETURN,
		"purr":   token.RETIRED,
		"paw":    token.LAMBDA,
		"trill":  token.RETIRED,
		"pounce": token.EFFECT,
		"int":    token.TYPE_INT,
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
	if got := len(dialect.Meow.Keywords()); got != 38 {
		t.Errorf("meow reserves %d words, want 38", got)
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

func TestWhiskerReservesElevenWords(t *testing.T) {
	want := []string{"break", "continue", "else", "fn", "for", "if", "import", "let", "match", "return", "type"}
	got := dialect.Whisker.Keywords()
	if len(got) != len(want) {
		t.Fatalf("Whisker reserves %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Whisker reserves %v, want %v", got, want)
		}
	}
	for _, word := range []string{"nyan", "true", "print", "struct", "in", "pure", "int"} {
		if dialect.Whisker.Lookup(word) != token.IDENT {
			t.Errorf("Whisker reserves %q, want it left a name", word)
		}
	}
}

func TestWhiskerWritesCatNamedBuiltinsInPlainWords(t *testing.T) {
	for name, canonical := range map[string]string{
		"print": "nya", "err": "hiss", "map": "lick", "filter": "picky",
		"fold": "curl", "len": "len", "assert_eq": "expect",
	} {
		got, ok := dialect.Whisker.Builtin(name)
		if !ok || got != canonical {
			t.Errorf("Builtin(%q) = %q, %v; want %q", name, got, ok, canonical)
		}
	}
	for _, name := range []string{"nya", "lick", "hiss", "judge", "fail", "try", "is_error", "gag", "is_furball"} {
		if _, ok := dialect.Whisker.Builtin(name); ok {
			t.Errorf("%s reaches a builtin in Whisker, want it left to the program", name)
		}
	}
	if len(dialect.Whisker.BuiltinNames()) != len(builtins.Names()) {
		t.Error("Whisker does not name every builtin")
	}
}

// The prefixes that mark a test function are part of the dialect's table:
// only the one that compares printed output is spelled differently.
func TestTestFunctionPrefixes(t *testing.T) {
	for _, tc := range []struct {
		d    *dialect.Dialect
		want dialect.Prefixes
	}{
		{dialect.Meow, dialect.Prefixes{Test: "test_", Prop: "prop_", Fuzz: "fuzz_", Output: "catwalk_"}},
		{dialect.Whisker, dialect.Prefixes{Test: "test_", Prop: "prop_", Fuzz: "fuzz_", Output: "example_"}},
	} {
		if tc.d.Prefixes != tc.want {
			t.Errorf("%s: Prefixes = %+v, want %+v", tc.d.Name, tc.d.Prefixes, tc.want)
		}
	}
}

// Whisker has no migration period: the prefix it dropped is named so that a
// function still written with it can be refused with a rename.
func TestRetiredPrefixes(t *testing.T) {
	if got, ok := dialect.Whisker.RenamedPrefix("catwalk_greeting"); !ok || got != "example_greeting" {
		t.Errorf("Whisker.RenamedPrefix(catwalk_greeting) = %q, %v; want example_greeting, true", got, ok)
	}
	if got, ok := dialect.Whisker.RenamedPrefix("example_greeting"); ok {
		t.Errorf("Whisker.RenamedPrefix(example_greeting) = %q, true; want false", got)
	}
	// meow has retired nothing; example_ is an ordinary name there.
	for _, name := range []string{"catwalk_greeting", "example_greeting"} {
		if got, ok := dialect.Meow.RenamedPrefix(name); ok {
			t.Errorf("Meow.RenamedPrefix(%s) = %q, true; want false", name, got)
		}
	}
}
