package interpreter

import (
	"bytes"
	"encoding/json"
	"math"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

// handTable is a small table of Go names, made by hand, so these tests do not
// depend on the generated one.
func handTable() GoPackages {
	return GoPackages{
		"strings": {
			"ToUpper": reflect.ValueOf(strings.ToUpper),
			"Repeat":  reflect.ValueOf(strings.Repeat),
			"Foo":     reflect.ValueOf(func() string { return "Foo" }),
			"FOO":     reflect.ValueOf(func() string { return "FOO" }),
			"Bar":     reflect.ValueOf(func() string { return "Bar" }),
		},
		"math":    {"Pi": reflect.ValueOf(math.Pi)},
		"strconv": {"Atoi": reflect.ValueOf(strconv.Atoi)},
		"encoding/json": {
			"Unmarshal": reflect.ValueOf(json.Unmarshal),
		},
		"regexp": {"MustCompile": reflect.ValueOf(regexp.MustCompile)},
	}
}

// runGo runs source, written in d, with table as the Go packages it may reach.
// It answers what was printed and the error the run ended with, if any.
func runGo(t *testing.T, d *dialect.Dialect, table GoPackages, source string) (string, error) {
	t.Helper()
	var buf bytes.Buffer
	prog, ti := parseAndCheck(t, d, source)
	interp := New(&buf)
	interp.SetTypeInfo(ti)
	interp.SetDialect(d)
	interp.SetGoPackages(table)
	err := interp.RunSafe(prog)
	return buf.String(), err
}

func runMeowGo(t *testing.T, source string) string {
	t.Helper()
	out, err := runGo(t, dialect.Meow, handTable(), source)
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	return out
}

func TestGoPackageFunctionCall(t *testing.T) {
	got := runMeowGo(t, `
nab go "strings"
nya(strings.to_upper("nyan"))
`)
	if got != "NYAN\n" {
		t.Errorf("got %q", got)
	}
}

func TestGoPackageConstant(t *testing.T) {
	got := runMeowGo(t, `
nab go "math"
nya(math.pi)
`)
	if got != "3.141592653589793\n" {
		t.Errorf("got %q", got)
	}
}

// A name is found however the program spells it: in Meow's snake_case, in
// Whisker's camelCase, in Go's own, or in capitals.
func TestGoMemberSpellings(t *testing.T) {
	for _, name := range []string{"to_upper", "toUpper", "ToUpper", "TOUPPER"} {
		t.Run(name, func(t *testing.T) {
			got := runMeowGo(t, "nab go \"strings\"\nnya(strings."+name+"(\"nyan\"))\n")
			if got != "NYAN\n" {
				t.Errorf("got %q", got)
			}
		})
	}
	t.Run("whisker", func(t *testing.T) {
		out, err := runGo(t, dialect.Whisker, handTable(), "import go \"strings\"\nprint(strings.toUpper(\"nyan\"))\n")
		if err != nil || out != "NYAN\n" {
			t.Errorf("got %q, %v", out, err)
		}
	})
}

// A name written exactly as Go spells it wins over one that merely looks like
// it; when only looking alike is left and it names several, the program is
// told which.
func TestGoMemberExactWinsAndAmbiguityIsRefused(t *testing.T) {
	pick := func(name string) (string, error) {
		return runGo(t, dialect.Meow, handTable(), "nab go \"strings\"\nnya(strings."+name+"())\n")
	}
	if out, err := pick("foo"); err != nil || out != "Foo\n" {
		t.Errorf("foo: %q, %v", out, err)
	}
	if out, err := pick("FOO"); err != nil || out != "FOO\n" {
		t.Errorf("FOO: %q, %v", out, err)
	}
	if out, err := pick("bar"); err != nil || out != "Bar\n" {
		t.Errorf("bar: %q, %v", out, err)
	}
	_, err := pick("fOo")
	if err == nil || !strings.Contains(err.Error(), "FOO or Foo") {
		t.Errorf("fOo: want a defect listing FOO and Foo, got %v", err)
	}
}

func TestGoUnknownMember(t *testing.T) {
	_, err := runGo(t, dialect.Meow, handTable(), "nab go \"strings\"\nnya(strings.nope())\n")
	if err == nil {
		t.Fatal("expected a defect")
	}
	for _, want := range []string{"strings has no nope", "test.nyan:2:"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}

// A Go function that can fail answers a landing, as it does compiled.
func TestGoErrorBecomesLanding(t *testing.T) {
	got := runMeowGo(t, `
nab go "strconv"
nya(settle(strconv.atoi("x"), -1))
nya(settle(strconv.atoi("5"), -1))
peek(strconv.atoi("x")) {
  landed(n) => nya("landed"),
  tumbled(e) => nya("tumbled")
}
`)
	if got != "-1\n5\ntumbled\n" {
		t.Errorf("got %q", got)
	}
}

// _ marks the out-parameter: json.unmarshal(text, _) answers what it wrote.
func TestGoOutParameter(t *testing.T) {
	got := runMeowGo(t, `
nab go "encoding/json"
pounce meow name_of(text string) landing[string, string] {
  nyan cat = json.unmarshal(text, _)?
  landed(cat["name"])
}
pounce meow show(text string) string {
  peek(json.unmarshal(text, _)) {
    landed(cat) => cat["name"] + " is " + voice(cat["age"]),
    tumbled(e) => "bad json"
  }
}
nya(show("{\"name\": \"Tama\", \"age\": 3}"))
nya(show("{"))
nya(name_of("{\"name\": \"Mochi\"}"))
`)
	if got != "Tama is 3\nbad json\nlanded(Mochi)\n" {
		t.Errorf("got %q", got)
	}
}

// An alias is the only name the package has.
func TestGoImportAlias(t *testing.T) {
	got := runMeowGo(t, `
nab go "encoding/json" tag j
nya(j.unmarshal("[1]", _)?)
`)
	if got != "[1]\n" {
		t.Errorf("got %q", got)
	}
	prog, perrs := parser.New(lexer.New("nab go \"strings\" tag s\nnya(strings.to_upper(\"a\"))\n", "t.nyan").Tokens()).Parse()
	if len(perrs) > 0 {
		t.Fatal(perrs)
	}
	if _, errs := checker.New().Check(prog); len(errs) == 0 {
		t.Error("the package's own name is still usable beside its alias")
	}
	out, err := runGo(t, dialect.Whisker, handTable(), "import go j \"encoding/json\"\nprint(j.unmarshal(\"[1]\", _))\n")
	if err != nil {
		t.Fatalf("whisker: %v\n%s", err, out)
	}
}

// A handle a Go function gives back is held, and its methods are called.
func TestGoHandleMethods(t *testing.T) {
	got := runMeowGo(t, `
nab go "regexp"
nyan re = regexp.must_compile("[0-9]+")
nya(re.find_string("a12b"))
nya(re.string())
`)
	if got != "12\n[0-9]+\n" {
		t.Errorf("got %q", got)
	}
}

func TestGoWrongArgumentCount(t *testing.T) {
	_, err := runGo(t, dialect.Meow, handTable(), "nab go \"strings\"\nnya(strings.repeat(\"a\"))\n")
	if err == nil || !strings.Contains(err.Error(), "wants 2 arguments") {
		t.Errorf("got %v", err)
	}
}

// A program that imports what the playground cannot reach is refused before it
// runs: nothing is printed, and the refusal names the import as written, the
// packages that are available and how to run it with the command line.
func TestRefusalComesBeforeAnyOutput(t *testing.T) {
	out, err := runGo(t, dialect.Meow, handTable(), "nya(\"before\")\nnab go \"net/http\"\n")
	if out != "" {
		t.Errorf("printed %q before refusing", out)
	}
	if err == nil {
		t.Fatal("expected a refusal")
	}
	for _, want := range []string{
		`nab go "net/http"`, "not supported in the playground",
		"encoding/json, math, regexp, strconv, strings",
		"meow run file.nyan", "test.nyan:2:1",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal %q lacks %q", err, want)
		}
	}
}

func TestRefusalSpeaksTheDialect(t *testing.T) {
	out, err := runGo(t, dialect.Whisker, handTable(), "print(\"before\")\nimport go \"os\"\n")
	if out != "" || err == nil {
		t.Fatalf("out %q, err %v", out, err)
	}
	msg := dialect.Whisker.Say(err.Error())
	for _, want := range []string{`import go "os"`, "whisker run file.wsk", "test.wsk:2:1"} {
		if !strings.Contains(msg, want) {
			t.Errorf("refusal %q lacks %q", msg, want)
		}
	}
	for _, unwanted := range []string{"meow run", "nab "} {
		if strings.Contains(msg, unwanted) {
			t.Errorf("refusal %q speaks meow: %q", msg, unwanted)
		}
	}
}

// A pinned import is out of reach too, even when the package without the pin
// is not, and is named as it was written.
func TestRefusalOfPinnedImports(t *testing.T) {
	for _, path := range []string{"strings@v1.2.3", "net/url@v1.2.3"} {
		out, err := runGo(t, dialect.Meow, handTable(), "nya(\"before\")\nnab go \""+path+"\"\n")
		if out != "" || err == nil || !strings.Contains(err.Error(), `nab go "`+path+`"`) {
			t.Errorf("%s: out %q, err %v", path, out, err)
		}
	}
}

// With no table every Go import is refused, and says so without a list.
func TestRefusalWithNoPackages(t *testing.T) {
	out, err := runGo(t, dialect.Meow, nil, "nya(\"before\")\nnab go \"strings\"\n")
	if out != "" || err == nil {
		t.Fatalf("out %q, err %v", out, err)
	}
	for _, want := range []string{`nab go "strings"`, "no Go packages", "meow run file.nyan"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal %q lacks %q", err, want)
		}
	}
}

// Meow's own packages are refused before the run too, in the words they always
// were.
func TestRefusalOfMeowPackageComesBeforeAnyOutput(t *testing.T) {
	out, err := runGo(t, dialect.Meow, handTable(), "nya(\"before\")\nnab \"clock\"\n")
	if out != "" || err == nil {
		t.Fatalf("out %q, err %v", out, err)
	}
	if !strings.Contains(err.Error(), `Hiss! nab "clock" is not supported in the playground, nya~`) {
		t.Errorf("got %q", err)
	}
	if strings.Contains(err.Error(), "run file") {
		t.Errorf("a Meow package has no Go list or CLI hint: %q", err)
	}
}

// Effects are as they are compiled: a call to Go makes a function impure, so a
// pure function may not make one. (Starts green: the checker already says so.)
func TestGoCallNeedsAnEffect(t *testing.T) {
	check := func(src string) []*checker.TypeError {
		prog, perrs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
		if len(perrs) > 0 {
			t.Fatal(perrs)
		}
		_, errs := checker.New().Check(prog)
		return errs
	}
	if errs := check("nab go \"strings\"\nmeow up(s string) string {\n  strings.to_upper(s)\n}\n"); len(errs) == 0 {
		t.Error("a pure function called Go")
	}
	if errs := check("nab go \"strings\"\npounce meow up(s string) string {\n  strings.to_upper(s)\n}\n"); len(errs) != 0 {
		t.Errorf("a pounce function was refused: %v", errs)
	}
}

// parseAndCheck reads and checks source in d, failing the test on any error.
func parseAndCheck(t *testing.T, d *dialect.Dialect, source string) (*ast.Program, *checker.TypeInfo) {
	t.Helper()
	var prog *ast.Program
	var perrs []*parser.ParseError
	if d == dialect.Whisker {
		prog, perrs = whisker.Parse(source, "test.wsk")
	} else {
		prog, perrs = parser.New(lexer.New(source, "test.nyan").Tokens()).Parse()
	}
	if len(perrs) > 0 {
		t.Fatalf("parse errors: %v", perrs)
	}
	ti, errs := checker.NewWithDialect(d).Check(prog)
	if len(errs) > 0 {
		t.Fatalf("checker errors: %v", errs)
	}
	return prog, ti
}
