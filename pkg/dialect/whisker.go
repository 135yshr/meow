package dialect

import "github.com/135yshr/meow/pkg/token"

// Whisker is the plain-spoken dialect: eleven reserved words, `fn` for every
// function and `type` for every type declaration. Its specification is
// docs/whisker/spec.md.
//
// true, false, nil and the type names are not reserved: they are predeclared
// identifiers a program may bind again, so the lexer leaves them as IDENT and
// the parser decides what each one means where it is written.
var Whisker = withAliases(newDialect(&Dialect{
	Name:        "whisker",
	Ext:         ".wsk",
	LineComment: "//",
	BlockOpen:   "/*",
	BlockClose:  "*/",
	Pipe:        "|>",
	ErrorMethod: "message",
	// A binding is `x := 1`; `let` is reserved only to point at it (#242).
	ShortBinding: true,
	Prefixes:     Prefixes{Test: "test_", Prop: "prop_", Fuzz: "fuzz_", Output: "example_"},
	// catch is a contextual word, so it is still a name everywhere else.
	Catch: "catch",
	// catwalk_ was meow's word for the output-comparing test; Whisker took
	// example_ instead and keeps no migration period.
	RetiredPrefixes: map[string]string{"catwalk_": "example_"},
	// Whisker reaches Go's packages directly, so meow's own are not part of it.
	GoInstead: map[string]string{
		"file":    `import go "os"`,
		"env":     `import go "os"`,
		"http":    `import go "net/http"`,
		"clock":   `import go "time"`,
		"random":  `import go "math/rand/v2"`,
		"json":    `import go "encoding/json"`,
		"testing": "assert, assert_eq and assert_not, which need no import",
	},
	keywords: map[string]token.TokenType{
		"let":      token.LET,
		"fn":       token.FUNC,
		"return":   token.RETURN,
		"if":       token.IF,
		"else":     token.ELSE,
		"for":      token.FOR,
		"break":    token.BREAK,
		"continue": token.CONTINUE,
		"match":    token.MATCH,
		"type":     token.TYPE,
		"import":   token.IMPORT,
	},
	terms: map[string]string{
		"beg":     "requires",
		"vow":     "ensures",
		"prey":    "result",
		"nyan":    "let",
		"bring":   "return",
		"nab":     "import",
		"purr":    "for",
		"peek":    "match",
		"bolt":    "break",
		"slink":   "continue",
		"hiss":    "err",
		"paw":     "fn",
		"kitty":   "struct",
		"collar":  "new type",
		"pose":    "interface",
		"groom":   "method",
		"litter":  "list",
		"basket":  "dict",
		"furball": "error",
		"catnap":  "nil",
		// Words only the runtime uses: how a function value prints, and the
		// name of an error value's type.
		"meow":    "fn",
		"Furball": "Error",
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
		token.FOR:      "for",
		token.BREAK:    "break",
		token.CONTINUE: "continue",
		token.MATCH:    "match",
		token.TYPE:     "type",
		token.IMPORT:   "import",
		token.IDENT:    "a name",
		token.INT:      "an integer",
		token.FLOAT:    "a float",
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
	"nya":        "print",
	"hiss":       "err",
	"lick":       "map",
	"picky":      "filter",
	"curl":       "reduce",
	"scram":      "exit",
	"gag":        "try",
	"is_furball": "is_error",
	"whiff":      "contains",
	"track":      "index_of",
	"shred":      "split",
	"tangle":     "join",
	"nibble":     "slice",
	"judge":      "assert",
	"expect":     "assert_eq",
	"refuse":     "assert_not",
	"betray":     "assert_violates",
	// A conversion is the target type's name, as in Go: int(v), float(v),
	// string(v), like uint8(v). A call of int or float is a conversion (see
	// the checker); these renames make the bare names reach the same builtins
	// as values, and leave no to_* spelling.
	"to_int":    "int",
	"to_float":  "float",
	"to_string": "string",
}), map[string]string{
	// fail was Whisker's word for hiss until err replaced it (#254). It is still
	// read, until it is retired.
	"fail": "hiss",
})
