package whisker_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/interpreter"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

// interpret runs a program on the playground's backend and answers what it
// printed, with the error it stopped on, if any.
func interpret(t *testing.T, d *dialect.Dialect, source string) string {
	t.Helper()
	prog, errs := parse(d, source)
	if len(errs) > 0 {
		t.Fatalf("%s: parse: %v", d.Name, errs)
	}
	ti, checkErrs := checker.NewWithDialect(d).Check(prog)
	if len(checkErrs) > 0 {
		t.Fatalf("%s: check: %v", d.Name, checkErrs)
	}
	var buf bytes.Buffer
	in := interpreter.New(&buf)
	in.SetTypeInfo(ti)
	in.SetDialect(d)
	if err := in.RunSafe(prog); err != nil {
		t.Fatalf("%s: stopped on an uncaught error after printing\n%s\n%v", d.Name, buf.String(), err)
	}
	return buf.String()
}

func parse(d *dialect.Dialect, source string) (prog *ast.Program, errs []*parser.ParseError) {
	if d == dialect.Whisker {
		return whisker.Parse(source, "prog.wsk")
	}
	return parser.New(lexer.New(source, "prog.nyan").Tokens()).Parse()
}

// TestWhiskerRunsLikeMeowOnTheInterpreter runs each program in
// testdata/whisker and the meow program it names on the interpreter, and
// holds the two outputs to each other.
func TestWhiskerRunsLikeMeowOnTheInterpreter(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "testdata", "whisker", "*.wsk"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no Whisker programs in testdata/whisker (%v)", err)
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			first, _, _ := strings.Cut(string(src), "\n")
			ref, ok := strings.CutPrefix(first, "// equivalent: ")
			if !ok {
				if !unpaired[filepath.Base(file)] {
					t.Fatal("names no meow equivalent: add `// equivalent: <path>` or list it in unpaired")
				}
				t.Skip("has no meow equivalent")
			}
			meowSrc, err := os.ReadFile(filepath.Join("..", "..", strings.TrimSpace(ref)))
			if err != nil {
				t.Fatal(err)
			}
			// The two print the same values; Whisker says them in its own
			// words: nil, and errors without meow's "Hiss!" and "nya~". That
			// is rewriting meow's output, so it holds only while the program
			// prints none of those words as text of its own.
			if spoken.Match(meowSrc) {
				t.Fatal("the meow program has catnap, Hiss! or nya~ in a string; compare it with an explicit expected output instead")
			}
			got := interpret(t, dialect.Whisker, string(src))
			want := dialect.Whisker.Say(catnap.ReplaceAllString(interpret(t, dialect.Meow, string(meowSrc)), "nil"))
			if got != want {
				t.Errorf("Whisker printed\n%s\nmeow printed\n%s", got, want)
			}
		})
	}
}

// spoken finds catnap, Hiss! or nya~ inside a string literal of a meow program,
// and catnap the word nil prints as.
var (
	spoken = regexp.MustCompile(`"[^"\n]*(catnap|Hiss!|nya~)[^"\n]*"`)
	catnap = regexp.MustCompile(`\bcatnap\b`)
)

func TestPredeclaredNamesCanBeBoundAgain(t *testing.T) {
	for src, want := range map[string]string{
		"print(true, false, nil)\n":                                  "true false nil\n",
		"let true = 5\nprint(true)\n":                                "5\n",
		"fn show(nil int) { print(nil) }\nshow(3)\n":                 "3\n",
		"let print = fn(x) { x }\nlet y = print(2)\n":                "",
		"let nyan = \"cat\"\nprint(nyan)\n":                          "cat\n",
		"let xs = [1, 2, 3]\nxs |> map(fn(x) { x * 10 }) |> print\n": "[10, 20, 30]\n",
	} {
		if got := interpret(t, dialect.Whisker, src); got != want {
			t.Errorf("%q printed %q, want %q", src, got, want)
		}
	}
}

// TestABuiltinsMeowNameDoesNotTakeOverItsWhiskerName binds the name meow gives
// a builtin and then reaches the builtin by its Whisker name as a value. The
// checker rewrites print to nya, so the interpreter must not let the binding
// named nya answer for it — the compiled program does not.
func TestABuiltinsMeowNameDoesNotTakeOverItsWhiskerName(t *testing.T) {
	for src, want := range map[string]string{
		"let nya = 0\nlet output = print\noutput(\"Hello\")\n":        "Hello\n",
		"let nya = 0\n[1, 2] |> print\n":                              "[1, 2]\n",
		"let lick = 0\nlet m = map\nprint(m([1], fn(x) { x + 1 }))\n": "[2]\n",
		"let nya = 7\nprint(nya)\n":                                   "7\n",
	} {
		if got := interpret(t, dialect.Whisker, src); got != want {
			t.Errorf("%q printed %q, want %q", src, got, want)
		}
	}
}

// TestABodyOfOneExpressionIsItsResult covers #200: a named function or method
// with a result type and a body of one expression returns that expression,
// as a lambda does. One expression, not one line: a pipe may span lines.
func TestABodyOfOneExpressionIsItsResult(t *testing.T) {
	for src, want := range map[string]string{
		"fn double(x int) int { x * 2 }\nprint(double(4))\n": "8\n",
		"fn total(xs list) int {\n  xs\n    |> filter(fn(x) { x > 0 })\n    |> reduce(0, fn(a, x) { a + x })\n}\nprint(total([1, -2, 3]))\n": "4\n",
		"type User struct { name string }\nfn (u User) greet() string { \"Hi, \" + u.name }\nprint(User(\"Hoge\").greet())\n":                "Hi, Hoge\n",
		"pure fn sq(x int) int { x * x }\nprint(sq(5))\n":                                                             "25\n",
		"fn sign(n int) string { match n { 0 => \"zero\", _ if n < 0 => \"neg\", _ => \"pos\" } }\nprint(sign(-3))\n": "neg\n",
		"fn show(s string) { print(s) }\nlet r = show(\"once\")\nprint(r)\n":                                          "once\nnil\n",
		"fn early(n int) int {\n  if n < 0 {\n    return 0\n  }\n  return n\n}\nprint(early(-1), early(5))\n":         "0 5\n",
	} {
		if got := interpret(t, dialect.Whisker, src); got != want {
			t.Errorf("%q printed %q, want %q", src, got, want)
		}
	}
}

// TestALongerBodyStillNeedsReturn: only a body of exactly one expression
// statement yields its value.
func TestALongerBodyStillNeedsReturn(t *testing.T) {
	src := "fn f(x int) int {\n  let y = x + 1\n  y\n}\nprint(f(1))\n"
	prog, errs := whisker.Parse(src, "p.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	_, checkErrs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	if len(checkErrs) == 0 || !strings.Contains(checkErrs[0].Error(), "does not return on all paths") {
		t.Errorf("checked with %v, want a missing-return error", checkErrs)
	}
}

// TestWhiskerErrorsSpeakWhisker: a Whisker program's compile errors name
// Whisker's words and types, not meow's. The voice — "Hiss! … nya~" — stays.
func TestWhiskerErrorsSpeakWhisker(t *testing.T) {
	meowWords := regexp.MustCompile(`\b(nyan|bring|sniff|scratch|purr|bolt|slink|peek|nab|paw|kitty|pose|trill|breed|collar|groom|litter|basket|furball|catnap|tag)\b`)
	for src, want := range map[string]string{
		"break\n":                                  "break used outside a for loop",
		"continue\n":                               "continue used outside a for loop",
		"fn f(x int) {\n  return x\n}\n":           "Function f has return statements but no return type annotation",
		"return 1\n":                               "return used outside function",
		"for i, x in 3 { print(x) }\n":             "Two-variable form is only allowed for list or dict iteration",
		"let d = {\"a\": 1}\nlet n int = d\n":      "assigned dict[any]",
		"let f = fn(x int) { x }\nlet n int = f\n": "assigned fn(int) int",
		"type T = int\nfn (t T) m() int { 1 }\n":   "method receiver T is not a known struct or new type",
		"import \"file\"\nlet file = 1\n":          "use an alias to rename the import (e.g., import f \"file\")",
		"let n = 0\nfor n < 3 {\n  n = n + 1\n}\n": "use let n to declare a new one",
		"type S struct {\n  A\n  B\n}\nfn f(s S) int {\n  match s {\n    A => 1\n  }\n}\n": "match does not cover B",
	} {
		prog, errs := whisker.Parse(src, "p.wsk")
		if len(errs) > 0 {
			t.Fatalf("%q: parse: %v", src, errs)
		}
		_, checkErrs := checker.NewWithDialect(dialect.Whisker).Check(prog)
		var msgs []string
		for _, e := range checkErrs {
			msgs = append(msgs, e.Error())
		}
		all := strings.Join(msgs, "\n")
		if !strings.Contains(all, want) {
			t.Errorf("%q: errors\n%s\nwant one containing %q", src, all, want)
		}
		if w := meowWords.FindString(all); w != "" {
			t.Errorf("%q: errors\n%s\nuse meow's word %q", src, all, w)
		}
	}
}

// TestAUserTypeKeepsItsNameInErrors: only the built-in types' spellings are
// Whisker's; a type the program declared is named as it was declared, even
// when its name is one of meow's words.
func TestAUserTypeKeepsItsNameInErrors(t *testing.T) {
	for src, want := range map[string]string{
		"type furball struct { n int }\nlet x int = furball(1)\n":                   "assigned furball",
		"type basket struct { n int }\nlet f = fn(b basket) { b }\nlet x int = f\n": "assigned fn(basket) basket",
	} {
		prog, errs := whisker.Parse(src, "p.wsk")
		if len(errs) > 0 {
			t.Fatalf("%q: parse: %v", src, errs)
		}
		_, checkErrs := checker.NewWithDialect(dialect.Whisker).Check(prog)
		var msgs []string
		for _, e := range checkErrs {
			msgs = append(msgs, e.Error())
		}
		if all := strings.Join(msgs, "\n"); !strings.Contains(all, want) {
			t.Errorf("%q: errors\n%s\nwant one containing %q", src, all, want)
		}
	}
}

// TestEachInterpreterRunsWithItsOwnWords: the runtime's word table is the
// process's, so a meow interpreter made after a Whisker one must not inherit
// Whisker's words — each run installs its own interpreter's.
func TestEachInterpreterRunsWithItsOwnWords(t *testing.T) {
	run := func(d *dialect.Dialect, src string) string {
		t.Helper()
		prog, errs := parse(d, src)
		if len(errs) > 0 {
			t.Fatalf("%s: parse: %v", d.Name, errs)
		}
		ti, checkErrs := checker.NewWithDialect(d).Check(prog)
		if len(checkErrs) > 0 {
			t.Fatalf("%s: check: %v", d.Name, checkErrs)
		}
		var buf bytes.Buffer
		in := interpreter.New(&buf)
		in.SetTypeInfo(ti)
		if d == dialect.Whisker {
			in.SetDialect(d)
		}
		if err := in.RunSafe(prog); err != nil {
			t.Fatalf("%s: %v", d.Name, err)
		}
		return buf.String()
	}
	if got := run(dialect.Whisker, "let d = {\"a\": 1}\nprint(recover(map(d[\"a\"], fn(v) { v }), fn(e error) { e }))\n"); !strings.Contains(got, "map requires") {
		t.Errorf("Whisker printed %q, want it to name map", got)
	}
	if got := run(dialect.Meow, "nyan d = {\"a\": 1}\nnya(lick(d[\"a\"], paw(v) { v }) ~> paw(e furball) { e })\n"); !strings.Contains(got, "lick requires") {
		t.Errorf("meow, after a Whisker run, printed %q, want it to name lick", got)
	}
}

// TestThePlaygroundNamesAnImportAsWhiskerWritesIt: the interpreter, told it
// runs Whisker, says back an import the way Whisker wrote it.
func TestThePlaygroundNamesAnImportAsWhiskerWritesIt(t *testing.T) {
	for src, want := range map[string]string{
		"import \"file\"\n":                   `import "file" is not supported in the playground`,
		"import go \"strings\"\n":             `import go "strings" is not supported in the playground`,
		"import go s \"strings\"\nprint(1)\n": `import go s "strings" is not supported in the playground`,
	} {
		prog, errs := whisker.Parse(src, "p.wsk")
		if len(errs) > 0 {
			t.Fatalf("%q: parse: %v", src, errs)
		}
		ti, _ := checker.NewWithDialect(dialect.Whisker).Check(prog)
		var buf bytes.Buffer
		in := interpreter.New(&buf)
		in.SetTypeInfo(ti)
		in.SetDialect(dialect.Whisker)
		err := in.RunSafe(prog)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: stopped with %v, want %q", src, err, want)
		}
	}
}

func TestABlockCommentIsWhitespaceInsideAnExpression(t *testing.T) {
	src := "let n = 1 /* note */ + 2\nprint(n /* end */)\n"
	if got := interpret(t, dialect.Whisker, src); got != "3\n" {
		t.Errorf("printed %q, want %q", got, "3\n")
	}
}

func TestAnImportAliasTakesOverAPredeclaredName(t *testing.T) {
	prog, errs := whisker.Parse("import nil \"file\"\nlet x = nil.snoop\n", "p.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	v := prog.Stmts[1].(*ast.VarStmt).Value
	m, ok := v.(*ast.MemberExpr)
	if !ok {
		t.Fatalf("value is %T, want a member read", v)
	}
	if id, ok := m.Object.(*ast.Ident); !ok || id.Name != "nil" {
		t.Errorf("object is %#v, want the package nil", m.Object)
	}
}

// TestTheInterpreterPrintsWhatTheCompiledProgramPrints runs each program in
// testdata/whisker that has a .golden file — the output of the compiled
// program, which the compiler's own test holds it to — on the interpreter,
// and compares. This is how the playground is kept answering as the CLI does.
func TestTheInterpreterPrintsWhatTheCompiledProgramPrints(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "testdata", "whisker", "*.wsk"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no Whisker programs in testdata/whisker (%v)", err)
	}
	ran := 0
	for _, file := range files {
		// A test file is run by the test runner, which the playground has not.
		if strings.HasSuffix(file, "_test.wsk") {
			continue
		}
		golden, err := os.ReadFile(strings.TrimSuffix(file, ".wsk") + ".golden")
		if err != nil {
			continue
		}
		ran++
		t.Run(filepath.Base(file), func(t *testing.T) {
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if got := interpret(t, dialect.Whisker, string(src)); got != string(golden) {
				t.Errorf("the interpreter printed\n%s\nthe compiled program printed\n%s", got, golden)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no golden files in testdata/whisker")
	}
}

func TestTheLargestUint64KeepsEveryDigitWithoutAType(t *testing.T) {
	src := "let max uint64 = 18446744073709551615\nlet copy = max\nlet xs = [copy]\nprint(copy, xs[0])\n"
	if got, want := interpret(t, dialect.Whisker, src), "18446744073709551615 18446744073709551615\n"; got != want {
		t.Errorf("printed %q, want %q", got, want)
	}
}

// unpaired are the programs in testdata/whisker that have no meow equivalent,
// because they use what only Whisker has.
var unpaired = map[string]bool{
	"integers.wsk":  true,
	"calc.wsk":      true,
	"calc_test.wsk": true,
	// Names Whisker's words at run time, which meow's program would not.
	"runtime_words.wsk": true,
	// Converts by a type's name, which meow spells to_int and to_string.
	"conversions.wsk": true,
	// Writes recover where meow writes ~>, and uses Whisker's conversions.
	"recover.wsk": true,
}

func TestWhiskerParserFixes(t *testing.T) {
	for src, want := range map[string]string{
		"let x = 1 /*\n*/ let y = 2\nprint(x + y)\n": "3\n",
		"true = 1\nprint(true)\n":                    "1\n",
		"type Box struct { n int }\nfn (true Box) get() int { return true.n }\nprint(Box(3).get())\n": "3\n",
		"type int = string\nlet x int = \"cat\"\nprint(x)\n":                                          "cat\n",
	} {
		if got := interpret(t, dialect.Whisker, src); got != want {
			t.Errorf("%q printed %q, want %q", src, got, want)
		}
	}
	for src, want := range map[string]string{
		"let x = 1 let y = 2\n": "expected end of line but got let",
		"import \"fi\\qle\"\n":  "unknown escape",
	} {
		_, errs := whisker.Parse(src, "p.wsk")
		if len(errs) == 0 || !strings.Contains(errs[0].Error(), want) {
			t.Errorf("%q: errors %v, want one containing %q", src, errs, want)
		}
	}
	prog, errs := whisker.Parse("import go \"example.com/nyan\"\n", "p.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if name := prog.Stmts[0].(*ast.FetchStmt).Name(); name != "nyan" {
		t.Errorf("a Go package at example.com/nyan is named %q, want nyan", name)
	}
}

// TestRecoverIsWhiskersCatch reads recover(x, fallback) and x |> recover(y) as
// Meow's x ~> fallback: the same tree, so the same Go and the same output.
func TestRecoverIsWhiskersCatch(t *testing.T) {
	for _, src := range []string{"recover(int(\"x\"), 0)\n", "int(\"x\") |> recover(0)\n"} {
		prog, errs := whisker.Parse(src, "prog.wsk")
		if len(errs) > 0 {
			t.Fatalf("%q: %v", src, errs)
		}
		stmt, ok := prog.Stmts[0].(*ast.ExprStmt)
		if !ok {
			t.Fatalf("%q: got %T", src, prog.Stmts[0])
		}
		if _, ok := stmt.Expr.(*ast.CatchExpr); !ok {
			t.Errorf("%q read as %T, want a catch expression", src, stmt.Expr)
		}
	}
	for src, want := range map[string]string{
		"print(recover(int(\"x\"), 0))\n":                                                      "0\n",
		"print(int(\"x\") |> recover(-1))\n":                                                   "-1\n",
		"print(recover(1 / 0, fn(e error) { \"caught\" }))\n":                                  "caught\n",
		"fn whole(x float) int { int(x) }\nprint(recover(whole(99999999999999999999.0), 7))\n": "7\n",
		// A program's own recover is called, not read as Whisker's.
		"fn recover(a int, b int) int { a + b }\nprint(recover(1, 2))\n": "3\n",
		// Declared below its use, as a top-level function may be.
		"print(recover(1, 2))\nfn recover(a int, b int) int { a + b }\n": "3\n",
		// A nested function its sibling calls before it is declared.
		"fn run() int {\n  fn call() int { recover(1, 2) }\n  fn recover(a int, b int) int { a + b }\n  return call()\n}\nprint(run())\n": "3\n",
		// A type's constructor.
		"type recover struct { a int\n b int }\nlet pair = recover(1, 2)\nprint(pair.b)\n": "2\n",
	} {
		if got := interpret(t, dialect.Whisker, src); got != want {
			t.Errorf("%q printed %q, want %q", src, got, want)
		}
	}
}

func TestWhiskerHasNoCatchArrow(t *testing.T) {
	_, errs := whisker.Parse("print(int(\"x\") ~> 0)\n", "prog.wsk")
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "write recover(x, fallback)") {
		t.Errorf("errors %v, want ~> refused with recover named", errs)
	}
}
