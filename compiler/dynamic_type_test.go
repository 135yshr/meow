package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/formatter"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

// checkSource reads and checks src as the dialect, and gives the parse and
// check errors, one string each.
func checkSource(t *testing.T, d *dialect.Dialect, src string) []string {
	t.Helper()
	var prog *ast.Program
	var perrs []*parser.ParseError
	if d == dialect.Whisker {
		prog, perrs = whisker.Parse(src, fileFor(d))
	} else {
		prog, perrs = parser.New(lexer.New(src, fileFor(d)).Tokens()).Parse()
	}
	var out []string
	for _, e := range perrs {
		out = append(out, e.Error())
	}
	if len(perrs) > 0 {
		return out
	}
	_, errs := checker.NewWithDialect(d).Check(prog)
	for _, e := range errs {
		out = append(out, e.Error())
	}
	return out
}

func wantNoErrors(t *testing.T, d *dialect.Dialect, src string) {
	t.Helper()
	if errs := checkSource(t, d, src); len(errs) > 0 {
		t.Fatalf("%s: unexpected errors:\n%s", d.Name, strings.Join(errs, "\n"))
	}
}

func wantError(t *testing.T, d *dialect.Dialect, src, want string) {
	t.Helper()
	errs := checkSource(t, d, src)
	if !strings.Contains(strings.Join(errs, "\n"), want) {
		t.Fatalf("%s: errors %q, want one containing %q", d.Name, errs, want)
	}
}

func TestWhiskerDynamicIsATypeName(t *testing.T) {
	wantNoErrors(t, dialect.Whisker, "fn id(x Dynamic) Dynamic { x }\nprint(id(1))\n")
}

func TestMeowMysteryIsATypeName(t *testing.T) {
	wantNoErrors(t, dialect.Meow, "meow id(x mystery) mystery { x }\nnya(id(1))\n")
}

func TestADynamicParameterIsReadAndConverted(t *testing.T) {
	wantNoErrors(t, dialect.Whisker, `fn nameOf(v Dynamic) Dynamic { v["name"] }
fn first(v Dynamic) Dynamic { v[0] }
fn toDyn(n Int) Dynamic { n }
fn fromDyn(v Dynamic) Int { v }
print(fromDyn(toDyn(3)))
`)
	wantNoErrors(t, dialect.Meow, `meow name_of(v mystery) mystery { v["name"] }
meow first(v mystery) mystery { v[0] }
meow to_dyn(n int) mystery { n }
meow from_dyn(v mystery) int { v }
nya(from_dyn(to_dyn(3)))
`)
}

func TestAMeowVariableCalledMysteryStillWorks(t *testing.T) {
	wantNoErrors(t, dialect.Meow, "nyan mystery = 3\nnya(mystery + 1)\nmeow f(mystery int) int { mystery }\nnya(f(2))\n")
}

func TestAProgramsOwnDynamicTypeWins(t *testing.T) {
	src := "type Dynamic struct { x Int }\nfn f(d Dynamic) Int { d.x }\nprint(f(Dynamic(1)))\n"
	wantNoErrors(t, dialect.Whisker, src)
	wantError(t, dialect.Whisker, src+"print(f(3))\n", "Dynamic")
}

func TestDynamicTakesNoTypeArguments(t *testing.T) {
	wantError(t, dialect.Whisker, "fn f(d Dynamic[Int]) Int { 1 }\n", "Dynamic is not a generic type, so it takes no type arguments")
	wantError(t, dialect.Meow, "meow f(d mystery[int]) int { 1 }\n", "mystery is not a generic type, so it takes no type arguments")
}

func TestMessagesSpellTheDynamicTypeInTheDialectsWord(t *testing.T) {
	wantError(t, dialect.Whisker, "xs List[Dynamic] := 3\n", "List[Dynamic]")
	wantError(t, dialect.Meow, "nyan xs litter[mystery] = 3\n", "list[mystery]")
	wantError(t, dialect.Whisker, "fn f(g fn(Dynamic) Int) Int { 1 }\nprint(f(3))\n", "fn(Dynamic) Int")
	wantError(t, dialect.Meow, "meow f(g paw(mystery) int) int { 1 }\nnya(f(3))\n", "paw(mystery) int")
}

func TestFormatKeepsTheDynamicTypeNamesAndIsIdempotent(t *testing.T) {
	for d, src := range map[*dialect.Dialect]string{
		dialect.Whisker: "fn id(x Dynamic) Dynamic {\n  x\n}\n",
		dialect.Meow:    "meow id(x mystery) mystery {\n  x\n}\n",
	} {
		once := formatter.FormatSourceIn(d, src, fileFor(d))
		if once != src {
			t.Errorf("%s: format changed the source:\n%s", d.Name, once)
		}
		if twice := formatter.FormatSourceIn(d, once, fileFor(d)); twice != once {
			t.Errorf("%s: format is not idempotent:\n%s", d.Name, twice)
		}
	}
}

func TestDynamicSignaturesRunTheSameInBothBackends(t *testing.T) {
	for d, src := range map[*dialect.Dialect]string{
		dialect.Meow: `meow name_of(v mystery) mystery { v["name"] }
meow first(v mystery) mystery { v[0] }
meow as_dynamic(n int) mystery { n }
meow as_int(v mystery) int { v }
nya(name_of({"name": "Tama"}))
nya(first(["a", "b"]))
nya(as_int(as_dynamic(3)) + 1)
`,
		dialect.Whisker: `fn nameOf(v Dynamic) Dynamic { v["name"] }
fn first(v Dynamic) Dynamic { v[0] }
fn asDynamic(n Int) Dynamic { n }
fn asInt(v Dynamic) Int { v }
print(nameOf({"name": "Tama"}))
print(first(["a", "b"]))
print(asInt(asDynamic(3)) + 1)
`,
	} {
		bin, interp := runBinary(t, d, src), runInterp(t, d, src)
		if bin != interp {
			t.Errorf("%s: binary %+v, interpreter %+v", d.Name, bin, interp)
		}
		if bin.stdout != "Tama\na\n4\n" {
			t.Errorf("%s: printed %q", d.Name, bin.stdout)
		}
	}
}

func TestDynamicInAResultReturnedFromJSON(t *testing.T) {
	wantNoErrors(t, dialect.Whisker, `import go "encoding/json"

effect fn load(text String) Result[Dynamic, String] {
  v := json.unmarshal(text, _)?
  Ok(v)
}
`)
	wantNoErrors(t, dialect.Meow, `nab go "encoding/json"

pounce meow load(text string) landing[mystery, string] {
  nyan v = json.unmarshal(text, _)?
  landed(v)
}
`)
}
