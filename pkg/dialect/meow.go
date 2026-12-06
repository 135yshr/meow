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
	Prefixes:    Prefixes{Test: "test_", Prop: "prop_", Fuzz: "fuzz_", Output: "catwalk_"},
	// The core has exactly seven conversions (chew_int, chew_float, voice,
	// fluff, clip, sheathe and unsheathe); finer ones go through Go packages. Go members are
	// written in snake_case, as meow writes every name.
	Retired: map[string]string{
		"to_int":   "chew_int(s) reads text, clip(x) drops the fraction of a float",
		"to_bytes": "a conversion that fine is Go's: nab go \"unicode/utf8\", or write it with shred",
		"to_runes": "a conversion that fine is Go's: nab go \"unicode/utf8\", or write it with shred",
		"round":    "rounding is Go's: nab go \"math\" and write math.round(x)",
	},
	// The file, http and json modules are gone: Go's own packages do their
	// work, in pounce code.
	RetiredPackages: map[string]string{
		"file": `the file module is gone: nab go "os" and call os.read_file / os.write_file in a pounce function`,
		"http": `the http module is gone: nab go "net/http" and call http.get / http.post in a pounce function`,
		"json": `the json module is gone: nab go "encoding/json" and call json.marshal / json.valid`,
	},
	ReturnWord: "bring",
	keywords: map[string]token.TokenType{
		"nyan":     token.LET,
		"meow":     token.FUNC,
		"bring":    token.RETIRED, // the return statement was removed; the parser says so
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
		"pose":     token.RETIRED, // interfaces were removed; the parser says so
		"groom":    token.RETIRED, // methods were removed; the parser says so
		"bolt":     token.RETIRED,
		"slink":    token.RETIRED,
		"int":      token.TYPE_INT,
		"float":    token.TYPE_FLOAT,
		"uint":     token.TYPE_UINT,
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
		// The built-in sum types and their constructors are reserved words,
		// not names a program writes in PascalCase: Whisker's Option, Result,
		// Some, None, Ok and Err.
		"hunt":    token.TYPE_OPTION,
		"landing": token.TYPE_RESULT,
		"caught":  token.SOME,
		"missed":  token.NONE,
		"landed":  token.OK,
		"tumbled": token.ERR,
	},
	// meow's syntax errors have always named a keyword token by the upper-cased
	// cat word (`expected NYAN ...`). The token types were renamed to neutral
	// names; these keep the messages a meow program gets as they were.
	tokenNames: map[token.TokenType]string{
		token.LET:         "NYAN",
		token.FUNC:        "MEOW",
		token.RETURN:      "BRING",
		token.IF:          "SNIFF",
		token.ELSE:        "SCRATCH",
		token.LAMBDA:      "PAW",
		token.PRINT:       "NYA",
		token.MAP:         "LICK",
		token.FILTER:      "PICKY",
		token.REDUCE:      "CURL",
		token.MATCH:       "PEEK",
		token.FAIL:        "HISS",
		token.IMPORT:      "NAB",
		token.EXPORT:      "FLAUNT",
		token.TRUE:        "YARN",
		token.FALSE:       "HAIRBALL",
		token.STRUCT:      "KITTY",
		token.ALIAS:       "BREED",
		token.NEWTYPE:     "COLLAR",
		token.EFFECT:      "POUNCE",
		token.REQUIRES:    "BEG",
		token.ENSURES:     "VOW",
		token.RESULT:      "PREY",
		token.DEFINE:      "COLON_ASSIGN", // := is Whisker's binding; meow reads it as a stray
		token.TYPE_ERROR:  "TYPE_FURBALL",
		token.TYPE_LIST:   "TYPE_LITTER",
		token.TYPE_MAP:    "TYPE_BASKET",
		token.TYPE_UNIT:   "TYPE_UNIT",
		token.TYPE_OPTION: "HUNT",
		token.TYPE_RESULT: "LANDING",
		token.SOME:        "CAUGHT",
		token.NONE:        "MISSED",
		token.OK:          "LANDED",
		token.ERR:         "TUMBLED",
	},
	// The shared runtime and checker name the predeclared sums Option, Result,
	// Some, None, Ok and Err; meow says them with its own words.
	terms: map[string]string{
		"Option": "hunt",
		"Result": "landing",
		"Some":   "caught",
		"None":   "missed",
		"Ok":     "landed",
		"Err":    "tumbled",
	},
}, map[string]string{})
