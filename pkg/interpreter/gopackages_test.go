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
