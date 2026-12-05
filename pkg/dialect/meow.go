package dialect

import "github.com/135yshr/meow/pkg/token"

// Meow is the original dialect: every keyword is a cat word.
var Meow = newDialect(&Dialect{
	Name:        "meow",
	Ext:         ".nyan",
	LineComment: "#",
	BlockOpen:   "-~",
	BlockClose:  "~-",
	Pipe:        "|=|",
	ErrorMethod: "mew",
	Prefixes:    Prefixes{Test: "test_", Prop: "prop_", Fuzz: "fuzz_", Output: "catwalk_"},
	// Whisker's parseInt, parseFloat and truncate have no cat name yet; meow
	// keeps to_int and to_float, which do their work and more.
	without: map[string]string{"parse_int": "", "parse_float": "", "truncate": ""},
	keywords: map[string]token.TokenType{
		"nyan":     token.LET,
		"meow":     token.FUNC,
		"bring":    token.RETURN,
		"sniff":    token.IF,
		"scratch":  token.ELSE,
		"purr":     token.RETIRED, // loops were removed; the parser says so
		"paw":      token.LAMBDA,
		"nya":      token.PRINT,
		"lick":     token.MAP,
		"picky":    token.FILTER,
		"curl":     token.REDUCE,
		"peek":     token.MATCH,
		"hiss":     token.FAIL,
		"nab":      token.IMPORT,
		"flaunt":   token.EXPORT,
		"catnap":   token.RETIRED, // nil was removed; the parser says so
		"yarn":     token.TRUE,
		"hairball": token.FALSE,
		"kitty":    token.STRUCT,
		"breed":    token.ALIAS,
		"collar":   token.NEWTYPE,
		"pose":     token.INTERFACE,
		"groom":    token.IMPL,
		"bolt":     token.RETIRED,
		"slink":    token.RETIRED,
		"self":     token.SELF,
		"int":      token.TYPE_INT,
		"float":    token.TYPE_FLOAT,
		"string":   token.TYPE_STRING,
		"bool":     token.TYPE_BOOL,
		"furball":  token.TYPE_ERROR,
		"litter":   token.TYPE_LIST,
		"basket":   token.TYPE_MAP,
		"unit":     token.TYPE_UNIT,
		"trill":    token.RETIRED, // functions are pure by default; the parser says so
		"pounce":   token.EFFECT,
		"beg":      token.REQUIRES,
		"vow":      token.ENSURES,
		"prey":     token.RESULT,
	},
	// meow's syntax errors have always named a keyword token by the upper-cased
	// cat word (`expected NYAN ...`). The token types were renamed to neutral
	// names; these keep the messages a meow program gets as they were.
	tokenNames: map[token.TokenType]string{
		token.LET:        "NYAN",
		token.FUNC:       "MEOW",
		token.RETURN:     "BRING",
		token.IF:         "SNIFF",
		token.ELSE:       "SCRATCH",
		token.LAMBDA:     "PAW",
		token.PRINT:      "NYA",
		token.MAP:        "LICK",
		token.FILTER:     "PICKY",
		token.REDUCE:     "CURL",
		token.MATCH:      "PEEK",
		token.FAIL:       "HISS",
		token.IMPORT:     "NAB",
		token.EXPORT:     "FLAUNT",
		token.TRUE:       "YARN",
		token.FALSE:      "HAIRBALL",
		token.STRUCT:     "KITTY",
		token.ALIAS:      "BREED",
		token.NEWTYPE:    "COLLAR",
		token.INTERFACE:  "POSE",
		token.IMPL:       "GROOM",
		token.EFFECT:     "POUNCE",
		token.REQUIRES:   "BEG",
		token.ENSURES:    "VOW",
		token.RESULT:     "PREY",
		token.DEFINE:     "COLON_ASSIGN", // := is Whisker's binding; meow reads it as a stray
		token.TYPE_ERROR: "TYPE_FURBALL",
		token.TYPE_LIST:  "TYPE_LITTER",
		token.TYPE_MAP:   "TYPE_BASKET",
		token.TYPE_UNIT:  "TYPE_UNIT",
	},
}, nil)
