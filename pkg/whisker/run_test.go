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
		buf.WriteString("error: " + err.Error())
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
	files, _ := filepath.Glob(filepath.Join("..", "..", "testdata", "whisker", "*.wsk"))
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			first, _, _ := strings.Cut(string(src), "\n")
			ref, ok := strings.CutPrefix(first, "// equivalent: ")
			if !ok {
				t.Skip("names no meow equivalent")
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
	files, _ := filepath.Glob(filepath.Join("..", "..", "testdata", "whisker", "*.wsk"))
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
