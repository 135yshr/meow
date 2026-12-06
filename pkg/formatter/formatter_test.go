package formatter

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

func format(t *testing.T, input string) string {
	t.Helper()
	return plain(input, "test.nyan")
}

func TestFormatBasicIndentation(t *testing.T) {
	input := `meow greet(name string) string {
bring "hello"
}
`
	want := `meow greet(name string) string {
  bring "hello"
}
`
	got := format(t, input)
	if got != want {
		t.Errorf("indentation mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatNestedIndentation(t *testing.T) {
	input := `meow f(n int) int {
sniff (n > 0) {
bring n
}
bring 0
}
`
	want := `meow f(n int) int {
  sniff (n > 0) {
    bring n
  }
  bring 0
}
`
	got := format(t, input)
	if got != want {
		t.Errorf("nested indentation mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatOperatorSpacing(t *testing.T) {
	input := `nyan x=1+2
`
	want := `nyan x = 1 + 2
`
	got := format(t, input)
	if got != want {
		t.Errorf("operator spacing mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatCommentPreservation(t *testing.T) {
	input := `# this is a comment
nyan x = 1
`
	want := `# this is a comment
nyan x = 1
`
	got := format(t, input)
	if got != want {
		t.Errorf("comment mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatBlockCommentPreservation(t *testing.T) {
	input := `-~ block comment ~-
nyan x = 1
`
	want := `-~ block comment ~-
nyan x = 1
`
	got := format(t, input)
	if got != want {
		t.Errorf("block comment mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatScratchSameLine(t *testing.T) {
	input := `sniff (x > 0) {
  nya(x)
}
scratch {
  nya(0)
}
`
	want := `sniff (x > 0) {
  nya(x)
} scratch {
  nya(0)
}
`
	got := format(t, input)
	if got != want {
		t.Errorf("scratch same line mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatBlankLineNormalization(t *testing.T) {
	input := `nyan x = 1



nyan y = 2
`
	want := `nyan x = 1

nyan y = 2
`
	got := format(t, input)
	if got != want {
		t.Errorf("blank line normalization mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatIdempotent(t *testing.T) {
	input := `meow fib(n int) int {
  sniff (n <= 1) {
    bring n
  }
  bring fib(n - 1) + fib(n - 2)
}

prowl(pace(0, 10), paw(i) { nya(fib(i)) })
`
	first := format(t, input)
	second := format(t, first)
	if first != second {
		t.Errorf("not idempotent\nfirst:\n%s\nsecond:\n%s", first, second)
	}
}

func TestFormatCommaSpacing(t *testing.T) {
	input := `nyan xs = [1,2,3]
`
	want := `nyan xs = [1, 2, 3]
`
	got := format(t, input)
	if got != want {
		t.Errorf("comma spacing mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatFunctionCallNoSpaceAfterName(t *testing.T) {
	input := `nya(42)
`
	want := `nya(42)
`
	got := format(t, input)
	if got != want {
		t.Errorf("function call mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// An index belongs to what it follows. Set apart by a space it read as a
// litter standing on its own next to the thing it was meant to look inside,
// and every formatted file that reached into a basket came back changed.
func TestFormatIndexBracketHugsItsSubject(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"basket lookup", "nya(resp[\"body\"])\n", "nya(resp[\"body\"])\n"},
		{"litter index", "nya(xs[0])\n", "nya(xs[0])\n"},
		{"indexing a litter literal", "nya([1, 2][0])\n", "nya([1, 2][0])\n"},
		{"indexing twice", "nya(resp[\"body\"][0])\n", "nya(resp[\"body\"][0])\n"},
		{"indexing a call's result", "nya(f()[0])\n", "nya(f()[0])\n"},
		// The same bracket opening a litter is a value, and keeps the spacing
		// of whatever it follows.
		{"litter after assignment", "nyan xs = [1, 2]\n", "nyan xs = [1, 2]\n"},
		{"litter after a keyword", "bring [1, 2]\n", "bring [1, 2]\n"},
		{"litter as an argument", "nya([1, 2])\n", "nya([1, 2])\n"},
		{"nested litters", "nyan p = [[1, 2], [3, 4]]\n", "nyan p = [[1, 2], [3, 4]]\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := format(t, tt.input); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// A call and a member belong to what they follow, as an index does, and can
// follow any operand now (#153). None of these may come back with a space
// between the operand and its `(`, `.` or `[`.
func TestFormatAPostfixHugsAnyOperand(t *testing.T) {
	for _, src := range []string{
		"nya((c).name)\n",
		"nya((f)(4))\n",
		"nya((5 |=| mk).x)\n",
		"nya(cats[0].name)\n",
		"nya(cats[0].shout())\n",
		"nya(make().older().age)\n",
		"nya(adder(1)(2))\n",
		"nya(handlers[0](3))\n",
		"nya(paw(x) { x * 2 }(5))\n",
		"nya(c.home.x)\n",
	} {
		t.Run(strings.TrimSpace(src), func(t *testing.T) {
			if got := format(t, src); got != src {
				t.Errorf("got %q, want it unchanged", got)
			}
		})
	}
}

// bring is never called, so a parenthesis after it opens an expression and
// keeps its space. Pulled tight, `bring (make()).name` came back as
// `bring(make()).name` — reading as a call of bring whose result has a member
// taken — and `bring (x + 1) * 2` as `bring(x + 1) * 2`. #153 made the first a
// natural thing to write.
func TestFormatBringKeepsTheSpaceBeforeAParenthesis(t *testing.T) {
	for _, src := range []string{
		"meow f() string {\n  bring (make()).name\n}\n",
		"meow g(x int) int {\n  bring (x + 1) * 2\n}\n",
	} {
		t.Run(strings.Fields(src)[4], func(t *testing.T) {
			if got := format(t, src); got != src {
				t.Errorf("got %q, want it unchanged", got)
			}
		})
	}
}

func TestFormatEmptyInput(t *testing.T) {
	got := format(t, "")
	if got != "" {
		t.Errorf("empty input should produce empty output, got: %q", got)
	}
}

func TestFormatUnaryMinus(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "negative literal",
			input: "nyan x = -1\n",
			want:  "nyan x = -1\n",
		},
		{
			name:  "negative in expression",
			input: "nyan x = 1 + -2\n",
			want:  "nyan x = 1 + -2\n",
		},
		{
			name:  "binary minus preserved",
			input: "nyan x = 3 - 1\n",
			want:  "nyan x = 3 - 1\n",
		},
		{
			name:  "negative at line start",
			input: "-1\n",
			want:  "-1\n",
		},
		{
			name:  "negative after assign",
			input: "nyan x = -42\n",
			want:  "nyan x = -42\n",
		},
		{
			name:  "negative after paren",
			input: "nya(-1)\n",
			want:  "nya(-1)\n",
		},
		{
			name:  "binary minus after block comment",
			input: "nyan x = a -~ c ~- - 1\n",
			want:  "nyan x = a -~ c ~- - 1\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := format(t, tt.input)
			if got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestFormatInlineLambdaSingleLine(t *testing.T) {
	input := `nyan result = lick(paw(x int) { x * 2 })
`
	want := `nyan result = lick(paw(x int) { x * 2 })
`
	got := format(t, input)
	if got != want {
		t.Errorf("inline lambda formatting mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatPipeOperator(t *testing.T) {
	input := `nyan result = xs|=|lick(paw(x int) { x * 2 })
`
	got := format(t, input)
	if got == "" {
		t.Fatal("unexpected empty output")
	}
	// Should contain spaces around |=|
	if !strings.Contains(got, "|=|") {
		t.Errorf("expected pipe operator in output, got: %s", got)
	}
}

// A range is one thing. Spaced out as though `..` were an operator between two
// numbers, `1..5` came back as `1 .. 5`, a form in no document and no source
// file here.
func TestFormatRangeStaysTight(t *testing.T) {
	tests := []struct{ input, want string }{
		{"nyan r = 1..10\n", "nyan r = 1..10\n"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := format(t, tt.input); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// A basket literal is a value, not a body. Broken open like a block, a one-line
// `{"body": "hi"}` came back across three lines and an empty `{}` across two.
func TestFormatBasketLiteralKeepsItsShape(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"one line stays one line", "nyan m = {\"a\": 1, \"b\": 2}\n", "nyan m = {\"a\": 1, \"b\": 2}\n"},
		{"empty", "nyan m = {}\n", "nyan m = {}\n"},
		{"as an argument", "nya({\"a\": 1})\n", "nya({\"a\": 1})\n"},
		{"nested", "nyan m = {\"h\": {\"k\": \"v\"}}\n", "nyan m = {\"h\": {\"k\": \"v\"}}\n"},
		// Spread over lines in the source, it keeps that shape and is indented.
		{
			"several lines keep their indent",
			"nyan m = {\n  \"a\": 1,\n  \"b\": 2\n}\n",
			"nyan m = {\n  \"a\": 1,\n  \"b\": 2\n}\n",
		},
		// A block brace is still a block brace.
		{"a body still opens", "meow f() {\n  bring 1\n}\n", "meow f() {\n  bring 1\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := format(t, tt.input); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// A body written on one line is given back on one line. Only a paw was allowed
// to stay, so every other one-line body was opened out into three — a house
// style nobody asked for, applied to something already readable.
func TestFormatKeepsAOneLineBody(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"a sniff", "sniff (n > 0) { bring 1 }\n", "sniff (n > 0) { bring 1 }\n"},
		{"a paw, as before", "nyan g = paw(x int) { x * 2 }\n", "nyan g = paw(x int) { x * 2 }\n"},
		{"a kitty", "kitty Cat { name: string }\n", "kitty Cat { name: string }\n"},
		{"with a scratch", "sniff (c) { nya(\"a\") } scratch { nya(\"b\") }\n", "sniff (c) { nya(\"a\") } scratch { nya(\"b\") }\n"},
		{
			"one inside another",
			"nyan c = paw(n) { sniff (n > 10) { bring \"big\" } scratch { bring \"small\" } }\n",
			"nyan c = paw(n) { sniff (n > 10) { bring \"big\" } scratch { bring \"small\" } }\n",
		},
		{
			"nested in a body that is not",
			"meow f(n int) int {\n  sniff (n > 0) { bring 1 }\n  bring 0\n}\n",
			"meow f(n int) int {\n  sniff (n > 0) { bring 1 }\n  bring 0\n}\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := format(t, tt.input); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// What a single line cannot hold is what opens a body out: a newline the source
// put there, or a comment. Counting braces instead turned a one-line paw
// holding a one-line sniff into five lines.
func TestFormatOpensOutABodyThatWasNotOnOneLine(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			"written over lines, kept over lines",
			"sniff (c) {\n  nya(\"a\")\n}\n",
			"sniff (c) {\n  nya(\"a\")\n}\n",
		},
		// A comment keeps the body open. Where the comment itself lands is the
		// same as it has always been — it moves onto its own line.
		{
			"a comment cannot share the line",
			"sniff (c) { # why\n  nya(\"a\")\n}\n",
			"sniff (c) {\n  # why\n  nya(\"a\")\n}\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := format(t, tt.input); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// A line that opens with |=| carries on the line above it, so it is written
// one step in. Given back at the margin the chain read as a column of
// statements, which is the very thing the indent is there to deny.
func TestFormatIndentsAContinuedPipeLine(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			"a chain at the top level",
			"[1, 2, 3]\n|=| lick(double)\n|=| nya\n",
			"[1, 2, 3]\n  |=| lick(double)\n  |=| nya\n",
		},
		{
			"a chain inside a body",
			"meow f(xs) {\nbring xs\n|=| lick(double)\n}\n",
			"meow f(xs) {\n  bring xs\n    |=| lick(double)\n}\n",
		},
		{
			"already indented, left alone",
			"[1, 2, 3]\n  |=| nya\n",
			"[1, 2, 3]\n  |=| nya\n",
		},
		{
			"a pipe that stays on its line keeps its spacing",
			"xs |=| lick(double) |=| nya\n",
			"xs |=| lick(double) |=| nya\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := format(t, tt.input)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if again := format(t, got); again != got {
				t.Errorf("formatting twice gave %q, want %q", again, got)
			}
		})
	}
}

// TestFormatWhiskerKeepsTheSpaceBeforeAMethodReceiver: `fn (u User) show()`
// declares a method, and is written with a space after fn; a lambda's
// parameters, `fn(x)`, sit tight against it.
func TestFormatWhiskerKeepsTheSpaceBeforeAMethodReceiver(t *testing.T) {
	input := "type U struct { n Int }\nfn (u U) get() Int { u.n }\nf := fn(x) { x }\nfn add(a Int, b Int) Int { a + b }\n"
	got := plainIn(dialect.Whisker, input, "test.wsk")
	if got != input {
		t.Errorf("formatted\n%s\nwant it unchanged:\n%s", got, input)
	}
	if again := plainIn(dialect.Whisker, "fn(u U) get() Int { u.n }\n", "test.wsk"); again != "fn (u U) get() Int { u.n }\n" {
		t.Errorf("formatted a tight receiver as %q, want %q", again, "fn (u U) get() Int { u.n }\n")
	}
	commented := "fn (u /* receiver */ U) get() Int { u.n }\n"
	if got := plainIn(dialect.Whisker, commented, "test.wsk"); got != commented {
		t.Errorf("formatted a receiver holding a comment as %q, want it unchanged", got)
	}
}

// An if written as a value keeps the shape it was written in, on one line or
// over several, and a chain of one-line branches keeps its else lines.
func TestFormatIfExpressions(t *testing.T) {
	cases := []struct {
		name  string
		d     *dialect.Dialect
		input string
		want  string
	}{
		{"whisker one line", dialect.Whisker,
			"x := if c {1} else {2}\n",
			"x := if c { 1 } else { 2 }\n"},
		{"whisker an argument", dialect.Whisker,
			"print(if c {1} else {2}, 3)\n",
			"print(if c { 1 } else { 2 }, 3)\n"},
		{"whisker opened out", dialect.Whisker,
			"x := if c {\nprint(1)\n1\n} else {\n2\n}\n",
			"x := if c {\n  print(1)\n  1\n} else {\n  2\n}\n"},
		{"whisker a chain", dialect.Whisker,
			"fn f(n Int) String {\n  if n == 1 { \"a\" }\n  else if n == 2 { \"b\" }\n  else { \"c\" }\n}\n",
			"fn f(n Int) String {\n  if n == 1 { \"a\" }\n  else if n == 2 { \"b\" }\n  else { \"c\" }\n}\n"},
		{"meow one line", dialect.Meow,
			"nyan x = sniff (c) {1} scratch {2}\n",
			"nyan x = sniff (c) { 1 } scratch { 2 }\n"},
		{"meow a lambda body", dialect.Meow,
			"nyan f = paw(c) { sniff (c) {1} scratch {2} }\n",
			"nyan f = paw(c) { sniff (c) { 1 } scratch { 2 } }\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := plainIn(tc.d, tc.input, "t")
			if got != tc.want {
				t.Errorf("formatted\n%s\nwant\n%s", got, tc.want)
			}
			if again := plainIn(tc.d, got, "t"); again != got {
				t.Errorf("not idempotent:\n%s\nthen\n%s", got, again)
			}
		})
	}
}

func TestFormatListPatterns(t *testing.T) {
	input := `meow f(xs litter[int]) int {
peek(xs) {
[] => 0,
[a,..rest] => a,
[ 0 , .._ ] => 1
}
}
`
	want := `meow f(xs litter[int]) int {
  peek(xs) {
    [] => 0,
    [a, ..rest] => a,
    [0, .._] => 1
  }
}
`
	if got := format(t, input); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatTuples(t *testing.T) {
	input := `nyan   p=(1,"a")
nyan (  a ,b)=p
nyan ((x,y),_ )=((1,2),3)
meow f(p (int,string), q litter[(int,int)]) (string,int) {
peek(p) {
(a,b)=>(b,a),
}
}
nyan xs litter[(int,int)]=[(1,2)]
nyan z (int,bool)=(1,yarn)
`
	want := `nyan p = (1, "a")
nyan (a, b) = p
nyan ((x, y), _) = ((1, 2), 3)
meow f(p (int, string), q litter[(int, int)]) (string, int) {
  peek(p) {
    (a, b) => (b, a),
  }
}
nyan xs litter[(int, int)] = [(1, 2)]
nyan z (int, bool) = (1, yarn)
`
	got := format(t, input)
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if again := format(t, got); again != got {
		t.Errorf("formatting is not stable:\n%s", again)
	}
}

func TestFormatTuplesInWhisker(t *testing.T) {
	input := `(oks,errs):=partition(xs)
x (Int,Bool):=(1,true)
type P struct { at (Int,Int), tag String }
fn f(p (Int,String)) (String,Int) {
  match (p, 1) {
    ((a,b), n) => (b, a),
  }
}
f(1, 2)
`
	want := `(oks, errs) := partition(xs)
x (Int, Bool) := (1, true)
type P struct { at (Int, Int), tag String }
fn f(p (Int, String)) (String, Int) {
  match (p, 1) {
    ((a, b), n) => (b, a),
  }
}
f(1, 2)
`
	got := FormatSourceIn(dialect.Whisker, input, "t.wsk")
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
