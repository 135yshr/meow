package whisker_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/135yshr/meow/internal/gotable"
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
	return interpretIn(t, d, d, source)
}

// interpretIn runs source, written in d, with the runtime speaking in heard's
// words.
func interpretIn(t *testing.T, d, heard *dialect.Dialect, source string) string {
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
	in.SetDialect(heard)
	in.SetGoPackages(gotable.Packages)
	if err := in.RunSafe(prog); err != nil {
		t.Fatalf("%s: stopped on an uncaught error after printing\n%s\n%v", d.Name, buf.String(), err)
	}
	return buf.String()
}

var goImport = regexp.MustCompile(`(?m)^import go (?:\w+ )?"([^"]+)"`)

// unreachableGo says whether a program imports a Go package the playground
// cannot reach, and which.
func unreachableGo(source string) (string, bool) {
	for _, m := range goImport.FindAllStringSubmatch(source, -1) {
		if _, ok := gotable.Packages[m[1]]; !ok {
			return m[1], true
		}
	}
	return "", false
}

var fnNames = regexp.MustCompile(`<fn ([A-Za-z0-9_]+)>`)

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
			if path, ok := unreachableGo(string(src)); ok {
				t.Skip("calls Go's " + path + ", which the playground cannot reach")
			}
			// More turns than the interpreter's step limit allows: it is
			// checked against the compiled program only.
			if strings.HasSuffix(file, "_deep.wsk") {
				t.Skip("runs more turns than the interpreter allows")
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
			// The two print the same values, and Whisker says them in its own
			// words: the meow program runs with Whisker's runtime words, so
			// its nil, its errors and the names in them are Whisker's.
			got := interpret(t, dialect.Whisker, string(src))
			want := interpretIn(t, dialect.Meow, dialect.Whisker, string(meowSrc))
			// A function prints under its name, and Whisker spells a name in
			// camelCase where meow writes it snake_case.
			want = fnNames.ReplaceAllStringFunc(want, func(m string) string {
				return "<fn " + dialect.Camel(fnNames.FindStringSubmatch(m)[1]) + ">"
			})
			if got != want {
				t.Errorf("Whisker printed\n%s\nmeow printed\n%s", got, want)
			}
		})
	}
}

func TestPredeclaredNamesCanBeBoundAgain(t *testing.T) {
	for src, want := range map[string]string{
		"print(true, false)\n":                                    "true false\n",
		"true := 5\nprint(true)\n":                                "5\n",
		"effect fn show(nil Int) { print(nil) }\nshow(3)\n":       "3\n",
		"print := fn(x) { x }\ny := print(2)\n":                   "",
		"nyan := \"cat\"\nprint(nyan)\n":                          "cat\n",
		"xs := [1, 2, 3]\nxs |> map(fn(x) { x * 10 }) |> print\n": "[10, 20, 30]\n",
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
		"nya := 0\noutput := print\noutput(\"Hello\")\n":        "Hello\n",
		"nya := 0\n[1, 2] |> print\n":                           "[1, 2]\n",
		"lick := 0\nm := map\nprint(m([1], fn(x) { x + 1 }))\n": "[2]\n",
		"nya := 7\nprint(nya)\n":                                "7\n",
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
	for _, tc := range []struct{ src, want string }{
		{"fn double(x Int) Int { x * 2 }\nprint(double(4))\n", "8\n"},
		{"fn total(xs List) Int {\n  xs\n    |> filter(fn(x) { x > 0 })\n    |> fold(0, fn(a, x) { a + x })\n}\nprint(total([1, -2, 3]))\n", "4\n"},
		{"fn sq(x Int) Int { x * x }\nprint(sq(5))\n", "25\n"},
		{"fn sign(n Int) String { match n { 0 => \"zero\", _ if n < 0 => \"neg\", _ => \"pos\" } }\nprint(sign(-3))\n", "neg\n"},
		{"effect fn show(s String) { print(s) }\nr := show(\"once\")\nprint(r)\n", "once\n()\n"},
		{"fn early(n Int) Int {\n  if n < 0 {\n    return 0\n  }\n  return n\n}\nprint(early(-1), early(5))\n", "0 5\n"},
	} {
		src, want := tc.src, tc.want
		if got := interpret(t, dialect.Whisker, src); got != want {
			t.Errorf("%q printed %q, want %q", src, got, want)
		}
	}
}

// TestALongerBodyYieldsItsLastExpression: the value of a body is its last
// expression, however many statements come before it.
func TestALongerBodyYieldsItsLastExpression(t *testing.T) {
	src := "fn f(x Int) Int {\n  y := x + 1\n  y\n}\nprint(f(1))\n"
	prog, errs := whisker.Parse(src, "p.wsk")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if _, checkErrs := checker.NewWithDialect(dialect.Whisker).Check(prog); len(checkErrs) != 0 {
		t.Errorf("checked with %v, want none", checkErrs)
	}
}

// TestABodyThatEndsInABindingStillNeedsReturn: a body whose last statement is
// not an expression has no value to give.
func TestABodyThatEndsInABindingStillNeedsReturn(t *testing.T) {
	src := "fn f(x Int) Int {\n  y := x + 1\n}\nprint(f(1))\n"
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
		"fn f(x Int) {\n  return x\n}\n":      "Function f has return statements but no return type annotation",
		"return 1\n":                          "return used outside function",
		"d := {\"a\": 1}\nn Int := d\n":       "assigned Dict[Dynamic]",
		"f := fn(x Int) { x }\nn Int := f\n":  "assigned fn(Int) Int",
		"import \"file\"\nfile := 1\n":        "use an alias to rename the import (e.g., import f \"file\")",
		"n := 0\nif true {\n  n = n + 1\n}\n": "use n := ... to declare a new one",
		"type S struct {\n  A\n  B\n}\nfn f(s S) Int {\n  match s {\n    A => 1\n  }\n}\n": "match does not cover B",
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
		"type furball struct { n Int }\nx Int := furball(1)\n":                "assigned furball",
		"type basket struct { n Int }\nf := fn(b basket) { b }\nx Int := f\n": "assigned fn(basket) basket",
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
		// Misuse of a builtin is a defect, which ends the run with its message.
		if err := in.RunSafe(prog); err != nil {
			return err.Error()
		}
		return buf.String()
	}
	if got := run(dialect.Whisker, "d := {\"a\": 1}\nprint(map(d[\"a\"], fn(v) { v }))\n"); !strings.Contains(got, "map requires") {
		t.Errorf("Whisker printed %q, want it to name map", got)
	}
	if got := run(dialect.Meow, "nyan d = {\"a\": 1}\nnya(lick(d[\"a\"], paw(v) { v }))\n"); !strings.Contains(got, "lick requires") {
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
	src := "n := 1 /* note */ + 2\nprint(n /* end */)\n"
	if got := interpret(t, dialect.Whisker, src); got != "3\n" {
		t.Errorf("printed %q, want %q", got, "3\n")
	}
}

func TestAnImportAliasTakesOverAPredeclaredName(t *testing.T) {
	prog, errs := whisker.Parse("import nil \"file\"\nx := nil.snoop\n", "p.wsk")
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
		// A program that runs more turns than the interpreter's step limit
		// allows is checked against the compiled program only.
		if strings.HasSuffix(file, "_deep.wsk") {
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
			if path, ok := unreachableGo(string(src)); ok {
				t.Skip("calls Go's " + path + ", which the playground cannot reach")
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

// unpaired are the programs in testdata/whisker that have no meow equivalent,
// because they use what only Whisker has.
var unpaired = map[string]bool{
	"integers.wsk":  true,
	"calc.wsk":      true,
	"calc_test.wsk": true,
	// Ten million turns of a loop: the compiled program only.
	"tail_match_deep.wsk": true,
	// Names Whisker's words at run time, which meow's program would not.
	// Names the error method in its own words, mew in meow and message here.
	"message_error.wsk": true,
	"runtime_words.wsk": true,
	// Converts by a type's name, which meow spells to_int and to_string.
	"conversions.wsk": true,
	// Uses Whisker's conversions, which meow spells to_int and to_string.
	"catch.wsk": true,
	// Quotes its clauses in the program's words: result, where meow's has prey.
	"contract.wsk": true,
}

func TestWhiskerParserFixes(t *testing.T) {
	for src, want := range map[string]string{
		"x := 1 /*\n*/ y := 2\nprint(x + y)\n": "3\n",
		"true := 1\nprint(true)\n":             "1\n",
		"type Box struct { n Int }\nfn get(true Box) Int { return true.n }\nprint(get(Box(3)))\n": "3\n",
		"type Int = String\nx Int := \"cat\"\nprint(x)\n":                                         "cat\n",
	} {
		if got := interpret(t, dialect.Whisker, src); got != want {
			t.Errorf("%q printed %q, want %q", src, got, want)
		}
	}
	for src, want := range map[string]string{
		"x := 1 let y = 2\n":   "expected end of line but got let",
		"import \"fi\\qle\"\n": "unknown escape",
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
