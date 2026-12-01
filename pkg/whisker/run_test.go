package whisker_test

import (
	"bytes"
	"os"
	"path/filepath"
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
			got := interpret(t, dialect.Whisker, string(src))
			want := interpret(t, dialect.Meow, string(meowSrc))
			if got != want {
				t.Errorf("Whisker printed\n%s\nmeow printed\n%s", got, want)
			}
		})
	}
}

func TestPredeclaredNamesCanBeBoundAgain(t *testing.T) {
	for src, want := range map[string]string{
		"print(true, false, nil)\n":                                  "true false catnap\n",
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
		"fn show(s string) { print(s) }\nlet r = show(\"once\")\nprint(r)\n":                                          "once\ncatnap\n",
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
