package dialect

import "github.com/135yshr/meow/pkg/token"

// Whisker is the plain-spoken dialect: eleven reserved words, `fn` for every
// function and `type` for every type declaration. Its specification is
// docs/whisker/spec.md.
//
// true, false, nil and the type names are not reserved: they are predeclared
// identifiers a program may bind again, so the lexer leaves them as IDENT and
// the parser decides what each one means where it is written.
var Whisker = newDialect(&Dialect{
	Name:        "whisker",
	Ext:         ".wsk",
	LineComment: "//",
	BlockOpen:   "/*",
	BlockClose:  "*/",
	Pipe:        "|>",
	// A binding is `x := 1`; `let` is reserved only to point at it (#242).
	ShortBinding: true,
	// A test function is testXxx: the prefix is followed by a capital.
	Prefixes: Prefixes{Test: "test", Prop: "prop", Fuzz: "fuzz", Output: "example"},
	// catwalk_ was meow's word for the output-comparing test, and test_,
	// prop_, fuzz_ and example_ were Whisker's own: a function still written
	// with one is refused with the name to write instead.
	RetiredPrefixes: map[string]string{"catwalk_": "example", "test_": "test", "prop_": "prop", "fuzz_": "fuzz", "example_": "example"},
	// meow's to_int, to_bytes, to_runes and round are not in the core: the core has
	// exactly seven conversions, and finer ones go through Go packages.
	Retired: map[string]string{
		"to_int":   "parseInt(s) reads text, truncate(x) drops the fraction of a Float",
		"to_bytes": "a conversion that fine is Go's: import go \"unicode/utf8\", or write it with split",
		"to_runes": "a conversion that fine is Go's: import go \"unicode/utf8\", or write it with split",
		"round":    "rounding is Go's: import go \"math\" and write math.round(x)",
	},
	// Whisker reaches Go's packages directly, so meow's own are not part of it.
	GoInstead: map[string]string{
		"file":    `import go "os"`,
		"env":     `import go "os"`,
		"http":    `import go "net/http"`,
		"clock":   `import go "time"`,
		"random":  `import go "math/rand/v2"`,
		"json":    `import go "encoding/json"`,
		"testing": "assert, assertEq and assertNot, which need no import",
	},
	ReturnWord: "return",
	keywords: map[string]token.TokenType{
		"let":    token.LET,
		"fn":     token.FUNC,
		"return": token.RETIRED, // the return statement was removed; the parser says so
		"if":     token.IF,
		"else":   token.ELSE,
		// Loops were removed; the words stay reserved so the parser can say so.
		"for":      token.RETIRED,
		"break":    token.RETIRED,
		"continue": token.RETIRED,
		"match":    token.MATCH,
		"type":     token.TYPE,
		"import":   token.IMPORT,
	},
	terms: map[string]string{
		"beg":     "requires",
		"vow":     "ensures",
		"prey":    "result",
		"nyan":    "let",
		"sniff":   "if",
		"scratch": "else",
		"nab":     "import",
		"peek":    "match",
		"hiss":    "err",
		"paw":     "fn",
		"pounce":  "effect",
		"kitty":   "struct",
		"collar":  "new type",
		"litter":  "List",
		"basket":  "Dict",
		// The built-in types are PascalCase.
		"list":   "List",
		"int":    "Int",
		"float":  "Float",
		"uint":   "UInt",
		"string": "String",
		"bool":   "Bool",
		"unit":   "Unit",
		// The type of what is not known until it runs.
		"mystery": "Dynamic",
		// The type of a decoder.
		"palate": "Decoder",
		// A word only the runtime uses: how a function value prints.
		"meow": "fn",
		// The voice of every message: meow opens one with "Hiss!" and closes
		// it with "nya~"; Whisker says "error:" and closes with nothing.
		"Hiss!": "error:",
		"nya~":  "",
		// A broken contract is not an error and has a voice of its own: meow
		// says Yowl!, and Whisker names what happened.
		"Yowl!": "contract violated:",
	},
	tokenNames: map[token.TokenType]string{
		token.LET:      "let",
		token.FUNC:     "fn",
		token.RETURN:   "return",
		token.IF:       "if",
		token.ELSE:     "else",
		token.MATCH:    "match",
		token.TYPE:     "type",
		token.IMPORT:   "import",
		token.IDENT:    "a name",
		token.INT:      "an integer",
		token.FLOAT:    "a float",
		token.UINT:     "an unsigned integer",
		token.STRING:   "a string",
		token.NEWLINE:  "end of line",
		token.EOF:      "end of file",
		token.ASSIGN:   "=",
		token.DEFINE:   ":=",
		token.LPAREN:   "(",
		token.RPAREN:   ")",
		token.LBRACE:   "{",
		token.RBRACE:   "}",
		token.LBRACKET: "[",
		token.RBRACKET: "]",
		token.COMMA:    ",",
		token.COLON:    ":",
		token.ARROW:    "=>",
		token.PIPE:     "|>",
		token.BAR:      "|",
		token.DOTDOT:   "..",
		token.DOT:      ".",
	},
}, map[string]string{
	"nya":    "print",
	"lick":   "map",
	"picky":  "filter",
	"curl":   "fold",
	"scram":  "exit",
	"whiff":  "contains",
	"track":  "indexOf",
	"shred":  "split",
	"tangle": "join",
	"nibble": "slice",
	"judge":  "assert",
	"expect": "assertEq",
	"refuse": "assertNot",
	"betray": "assertViolates",
	"settle": "unwrapOr",
	"knead":  "flatMap",
	"pace":   "range",
	"prowl":  "each",
	"scent":  "keys",
	"snag":   "get",
	"stalk":  "find",
	"sift":   "partition",
	// The core has exactly seven conversions, and each is a camelCase word.
	"chew_int":   "parseInt",
	"chew_float": "parseFloat",
	"voice":      "toString",
	"fluff":      "toFloat",
	"clip":       "truncate",
	"sheathe":    "toUInt",
	"unsheathe":  "toInt",
	// The decoders: a decoder is read with as, a field with field, and a
	// whole is built with the decode words.
	"taste_int":    "asInt",
	"taste_float":  "asFloat",
	"taste_string": "asString",
	"taste_bool":   "asBool",
	"taste_litter": "asList",
	"taste_basket": "asDict",
	"sniff_out":    "field",
	"sniff_maybe":  "optionalField",
	"taste":        "decode",
	"taste_map":    "decodeMap",
	"taste_map2":   "decodeMap2",
	"taste_map3":   "decodeMap3",
	"taste_map4":   "decodeMap4",
	"taste_map5":   "decodeMap5",
	"taste_map6":   "decodeMap6",
	"taste_map7":   "decodeMap7",
	"taste_map8":   "decodeMap8",
	"taste_then":   "decodeAndThen",
	"taste_serve":  "decodeSucceed",
	"taste_spit":   "decodeFail",
	"taste_any":    "decodeOneOf",
})
