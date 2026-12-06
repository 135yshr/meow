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
		"print": "nya", "map": "lick", "filter": "picky",
		"fold": "curl", "len": "len", "assertEq": "expect", "unwrapOr": "settle",
		"flatMap": "knead", "indexOf": "track", "parseInt": "chew_int", "parseFloat": "chew_float",
		"toString": "voice", "toFloat": "fluff", "truncate": "clip",
		"range": "pace", "each": "prowl", "keys": "scent", "get": "snag", "find": "stalk",
	} {
		got, ok := dialect.Whisker.Builtin(name)
		if !ok || got != canonical {
			t.Errorf("Builtin(%q) = %q, %v; want %q", name, got, ok, canonical)
		}
	}
	for _, name := range []string{"nya", "lick", "hiss", "judge", "fail", "try", "is_error", "gag", "is_furball",
		// snake_case is not how Whisker spells a builtin, and a conversion that
		// is not one of the five is not there at all.
		"assert_eq", "unwrap_or", "flat_map", "index_of", "to_string", "to_int", "to_float", "to_bytes", "to_runes", "int", "float", "string"} {
		if _, ok := dialect.Whisker.Builtin(name); ok {
			t.Errorf("%s reaches a builtin in Whisker, want it left to the program", name)
		}
	}
	// Every builtin is named.
	for _, canonical := range builtins.Names() {
		if _, ok := dialect.Whisker.BuiltinName(canonical); !ok {
			t.Errorf("Whisker does not name %s", canonical)
		}
	}
}

// The decoders have a Whisker spelling for every canonical (meow) name, and
// neither dialect reaches the other's.
func TestWhiskerSpellsTheDecoderBuiltins(t *testing.T) {
	spelled := map[string]string{
		"asInt": "taste_int", "asFloat": "taste_float", "asString": "taste_string", "asBool": "taste_bool",
		"asList": "taste_litter", "asDict": "taste_basket", "field": "sniff_out", "optionalField": "sniff_maybe",
		"decode": "taste", "decodeMap": "taste_map", "decodeAndThen": "taste_then",
		"decodeSucceed": "taste_serve", "decodeFail": "taste_spit", "decodeOneOf": "taste_any",
		"decodeMap2": "taste_map2", "decodeMap3": "taste_map3", "decodeMap4": "taste_map4",
		"decodeMap5": "taste_map5", "decodeMap6": "taste_map6", "decodeMap7": "taste_map7",
		"decodeMap8": "taste_map8",
	}
	if len(spelled) != 21 {
		t.Fatalf("%d spellings, want 21", len(spelled))
	}
	for name, canonical := range spelled {
		got, ok := dialect.Whisker.Builtin(name)
		if !ok || got != canonical {
			t.Errorf("Whisker: Builtin(%q) = %q, %v; want %q", name, got, ok, canonical)
		}
		if _, ok := dialect.Whisker.Builtin(canonical); ok {
			t.Errorf("Whisker reaches %s by its meow name", canonical)
		}
		if got, ok := dialect.Meow.Builtin(canonical); !ok || got != canonical {
			t.Errorf("meow: Builtin(%q) = %q, %v", canonical, got, ok)
		}
		if _, ok := dialect.Meow.Builtin(name); ok {
			t.Errorf("meow reaches %s, Whisker's spelling", name)
		}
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
		{dialect.Whisker, dialect.Prefixes{Test: "test", Prop: "prop", Fuzz: "fuzz", Output: "example"}},
	} {
		if tc.d.Prefixes != tc.want {
			t.Errorf("%s: Prefixes = %+v, want %+v", tc.d.Name, tc.d.Prefixes, tc.want)
		}
	}
}

// Whisker has no migration period: the prefixes it dropped are named so that a
// function still written with one can be refused with a rename, in camelCase.
func TestRetiredPrefixes(t *testing.T) {
	for old, want := range map[string]string{
		"catwalk_greeting":  "exampleGreeting",
		"example_greeting":  "exampleGreeting",
		"test_add_numbers":  "testAddNumbers",
		"prop_is_symmetric": "propIsSymmetric",
		"fuzz_parse":        "fuzzParse",
	} {
		if got, ok := dialect.Whisker.RenamedPrefix(old); !ok || got != want {
			t.Errorf("Whisker.RenamedPrefix(%s) = %q, %v; want %s, true", old, got, ok, want)
		}
	}
	for _, name := range []string{"exampleGreeting", "testAdd", "testimony"} {
		if got, ok := dialect.Whisker.RenamedPrefix(name); ok {
			t.Errorf("Whisker.RenamedPrefix(%s) = %q, true; want false", name, got)
		}
	}
	// meow has retired nothing; example_ is an ordinary name there.
	for _, name := range []string{"catwalk_greeting", "example_greeting"} {
		if got, ok := dialect.Meow.RenamedPrefix(name); ok {
			t.Errorf("Meow.RenamedPrefix(%s) = %q, true; want false", name, got)
		}
	}
}

// A Whisker test is testXxx: the prefix is followed by a capital or a digit, so
// that testimony is no test. meow's prefixes end in an underscore.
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
	for _, d := range []*dialect.Dialect{dialect.Meow, dialect.Whisker} {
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
