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
		"bring":  token.RETIRED,
		"purr":   token.RETIRED,
		"paw":    token.LAMBDA,
		"trill":  token.RETIRED,
		"pounce": token.EFFECT,
		"int":    token.TYPE_INT,
		// The built-in sum types and their constructors.
		"hunt":    token.TYPE_OPTION,
		"landing": token.TYPE_RESULT,
		"caught":  token.SOME,
		"missed":  token.NONE,
		"landed":  token.OK,
		"tumbled": token.ERR,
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

func TestMeowHasFortyFiveKeywords(t *testing.T) {
	if got := len(dialect.Meow.Keywords()); got != 45 {
		t.Errorf("meow reserves %d words, want 45", got)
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

// The prefixes that mark a test function are part of the dialect's table.
func TestTestFunctionPrefixes(t *testing.T) {
	for _, tc := range []struct {
		d    *dialect.Dialect
		want dialect.Prefixes
	}{
		{dialect.Meow, dialect.Prefixes{Test: "test_", Prop: "prop_", Fuzz: "fuzz_", Output: "catwalk_"}},
	} {
		if tc.d.Prefixes != tc.want {
			t.Errorf("%s: Prefixes = %+v, want %+v", tc.d.Name, tc.d.Prefixes, tc.want)
		}
	}
}

// meow has retired no test prefix; example_ is an ordinary name there.
func TestRetiredPrefixes(t *testing.T) {
	for _, name := range []string{"catwalk_greeting", "example_greeting"} {
		if got, ok := dialect.Meow.RenamedPrefix(name); ok {
			t.Errorf("Meow.RenamedPrefix(%s) = %q, true; want false", name, got)
		}
	}
}

// A prefix that ends in an underscore marks any name that starts with it; one
// that does not (testXxx) must be followed by a capital or a digit, so that
// testimony is no test.
func TestHasPrefix(t *testing.T) {
	for _, tc := range []struct {
		name, prefix string
		want         bool
	}{
		{"testAdd", "test", true},
		{"test1", "test", true},
		{"test", "test", false},
		{"testimony", "test", false},
		{"attest", "test", false},
		{"test_add", "test_", true},
		{"test_", "test_", true},
		{"testadd", "test_", false},
	} {
		if got := dialect.HasPrefix(tc.name, tc.prefix); got != tc.want {
			t.Errorf("HasPrefix(%q, %q) = %v, want %v", tc.name, tc.prefix, got, tc.want)
		}
	}
}

func TestCamelAndPascal(t *testing.T) {
	for in, want := range map[string]string{"read_file": "readFile", "a": "a", "x_1": "x1", "alreadyCamel": "alreadyCamel", "_hidden": "hidden"} {
		if got := dialect.Camel(in); got != want {
			t.Errorf("Camel(%q) = %q, want %q", in, got, want)
		}
	}
	if got := dialect.Pascal("add_numbers"); got != "AddNumbers" {
		t.Errorf("Pascal(add_numbers) = %q", got)
	}
}

// [決定] bring / return were removed: the word stays reserved, as the loop
// words do, and only a copy of the dialect for the formatter still reads it as
// the return statement.
func TestTheReturnWordIsRetiredAndOnlyWithReturnReadsIt(t *testing.T) {
	for _, d := range []*dialect.Dialect{dialect.Meow} {
		if got := d.Lookup(d.ReturnWord); got != token.RETIRED {
			t.Errorf("%s: Lookup(%q) = %v, want RETIRED", d.Name, d.ReturnWord, got)
		}
		old := d.WithReturn()
		if got := old.Lookup(d.ReturnWord); got != token.RETURN {
			t.Errorf("%s: WithReturn().Lookup(%q) = %v, want RETURN", d.Name, d.ReturnWord, got)
		}
		// The copy leaves the dialect itself alone.
		if got := d.Lookup(d.ReturnWord); got != token.RETIRED {
			t.Errorf("%s: WithReturn changed the dialect: Lookup(%q) = %v", d.Name, d.ReturnWord, got)
		}
		if len(old.Keywords()) != len(d.Keywords()) {
			t.Errorf("%s: WithReturn changed the number of reserved words", d.Name)
		}
	}
}
