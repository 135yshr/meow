package whisker_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// shape writes a node as text, leaving out the tokens and positions that say
// where and in which dialect it was written, so that two programs that mean
// the same thing compare equal.
func shape(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return "nil"
		}
		return shape(v.Elem())
	case reflect.Slice:
		parts := make([]string, v.Len())
		for i := range parts {
			parts[i] = shape(v.Index(i))
		}
		return "[" + strings.Join(parts, " ") + "]"
	case reflect.Struct:
		var b strings.Builder
		b.WriteString(v.Type().Name() + "{")
		for i := 0; i < v.NumField(); i++ {
			f := v.Type().Field(i)
			if f.Type == reflect.TypeOf(token.Token{}) || f.Type == reflect.TypeOf(token.Position{}) {
				continue
			}
			fmt.Fprintf(&b, "%s:%s ", f.Name, shape(v.Field(i)))
		}
		b.WriteString("}")
		return b.String()
	}
	return fmt.Sprint(v.Interface())
}

func funcs(t *testing.T, d *dialect.Dialect, src string) []*ast.FuncStmt {
	t.Helper()
	prog, errs := parse(d, src)
	if len(errs) > 0 {
		t.Fatalf("%s: parse errors: %v\n%s", d.Name, errs, src)
	}
	var out []*ast.FuncStmt
	for _, s := range prog.Stmts {
		switch s := s.(type) {
		case *ast.FuncStmt:
			out = append(out, s)
		case *ast.LearnStmt:
			for i := range s.Methods {
				out = append(out, &s.Methods[i])
			}
		}
	}
	return out
}

const absWhisker = `pure fn abs(x int) int
  requires x > -9223372036854775807
  ensures result >= 0
{
  if x < 0 { return -x }
  return x
}
`

const absMeow = `trill meow abs(x int) int
  beg x > -9223372036854775807
  vow prey >= 0
{
  sniff (x < 0) { bring -x }
  bring x
}
`

func TestContractsAreKeptOnTheFunction(t *testing.T) {
	fn := funcs(t, dialect.Whisker, absWhisker)[0]
	if len(fn.Requires) != 1 || len(fn.Ensures) != 1 || !fn.Pure {
		t.Fatalf("requires=%d ensures=%d pure=%v", len(fn.Requires), len(fn.Ensures), fn.Pure)
	}
}

func TestContractsInMeowSpellingGiveTheSameAST(t *testing.T) {
	w := funcs(t, dialect.Whisker, absWhisker)[0]
	m := funcs(t, dialect.Meow, absMeow)[0]
	for name, pair := range map[string][2][]ast.Expr{
		"requires": {w.Requires, m.Requires},
		"ensures":  {w.Ensures, m.Ensures},
	} {
		if a, b := shape(reflect.ValueOf(pair[0])), shape(reflect.ValueOf(pair[1])); a != b {
			t.Errorf("%s differ:\n  whisker: %s\n  meow:    %s", name, a, b)
		}
	}
}

func TestContractClausesKeepTheirOrder(t *testing.T) {
	fn := funcs(t, dialect.Whisker, `fn f(x int) int
  requires x > 1
  ensures result > 2
  requires x > 3
  ensures result > 4
{
  return x
}
`)[0]
	if len(fn.Requires) != 2 || len(fn.Ensures) != 2 {
		t.Fatalf("requires=%d ensures=%d", len(fn.Requires), len(fn.Ensures))
	}
	for i, want := range []int64{1, 3} {
		if got := fn.Requires[i].(*ast.BinaryExpr).Right.(*ast.IntLit).Value; got != want {
			t.Errorf("requires[%d] = %d, want %d", i, got, want)
		}
	}
	for i, want := range []int64{2, 4} {
		if got := fn.Ensures[i].(*ast.BinaryExpr).Right.(*ast.IntLit).Value; got != want {
			t.Errorf("ensures[%d] = %d, want %d", i, got, want)
		}
	}
}

func TestContractOnOneLineIsTheSameAsOnSeveral(t *testing.T) {
	one := funcs(t, dialect.Whisker, "fn f(x int) int requires x > 0 ensures result > 0 {\n  return x\n}\n")[0]
	many := funcs(t, dialect.Whisker, "fn f(x int) int\n  requires x > 0\n  ensures result > 0\n{\n  return x\n}\n")[0]
	if a, b := shape(reflect.ValueOf(one)), shape(reflect.ValueOf(many)); a != b {
		t.Errorf("differ:\n%s\n%s", a, b)
	}
	// And with no result type: the clause is not read as a type.
	noRet := funcs(t, dialect.Whisker, "fn g(x int) requires x > 0 {\n  print(x)\n}\n")[0]
	if len(noRet.Requires) != 1 || noRet.ReturnType != nil {
		t.Errorf("requires=%d returnType=%v", len(noRet.Requires), noRet.ReturnType)
	}
}

func TestContractsOnMethods(t *testing.T) {
	w := funcs(t, dialect.Whisker, "type T struct { n int }\nfn (t T) get() int\n  requires t.n > 0\n  ensures result > 0\n{\n  return t.n\n}\n")
	m := funcs(t, dialect.Meow, "kitty T { n: int }\ngroom T {\n  meow get() int\n    beg self.n > 0\n    vow prey > 0\n  {\n    bring self.n\n  }\n}\n")
	if len(w) != 1 || len(m) != 1 {
		t.Fatalf("methods: whisker %d, meow %d", len(w), len(m))
	}
	if len(w[0].Requires) != 1 || len(w[0].Ensures) != 1 || len(m[0].Requires) != 1 || len(m[0].Ensures) != 1 {
		t.Errorf("a method keeps its clauses like a function: %+v %+v", w[0], m[0])
	}
	if a, b := shape(reflect.ValueOf(w[0].Ensures)), shape(reflect.ValueOf(m[0].Ensures)); a != b {
		t.Errorf("ensures differ:\n%s\n%s", a, b)
	}
}

func TestRequiresAndEnsuresAreNamesInWhisker(t *testing.T) {
	prog, errs := parse(dialect.Whisker, "let requires = 1\nlet ensures = 2\nprint(requires + ensures)\n")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	for i := 0; i < 2; i++ {
		if _, ok := prog.Stmts[i].(*ast.VarStmt); !ok {
			t.Errorf("stmt %d is %T, want an ordinary binding", i, prog.Stmts[i])
		}
	}
}

func TestBegIsReservedInMeow(t *testing.T) {
	_, errs := parse(dialect.Meow, "nyan beg = 1\n")
	if len(errs) == 0 {
		t.Fatal("beg is a reserved word in meow, like every other keyword")
	}
}

func TestContractNeedsAnExpression(t *testing.T) {
	for name, tc := range map[string]struct {
		d   *dialect.Dialect
		src string
	}{
		"whisker": {dialect.Whisker, "fn f(x int) int\n  requires\n{\n  return x\n}\n"},
		"meow":    {dialect.Meow, "meow f(x int) int\n  beg\n{\n  bring x\n}\n"},
	} {
		t.Run(name, func(t *testing.T) {
			_, errs := parse(tc.d, tc.src)
			if len(errs) == 0 {
				t.Fatal("expected a syntax error")
			}
			if errs[0].Pos.Line != 2 || !strings.Contains(errs[0].Message, "expected an expression after") {
				t.Errorf("error = %v", errs[0])
			}
		})
	}
}

func TestContractOnALambdaIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		d   *dialect.Dialect
		src string
	}{
		"whisker": {dialect.Whisker, "let f = fn(x int) requires x > 0 { x }\n"},
		"meow":    {dialect.Meow, "nyan f = paw(x int) beg x > 0 { x }\n"},
	} {
		t.Run(name, func(t *testing.T) {
			_, errs := parse(tc.d, tc.src)
			if len(errs) != 1 || !strings.Contains(errs[0].Message, "only be written on a named function or a method") {
				t.Errorf("errors = %v", errs)
			}
		})
	}
}

func TestPreyOnlyMeansSomethingInAVowClause(t *testing.T) {
	_, errs := parse(dialect.Meow, "meow f(x int) int {\n  bring prey\n}\n")
	if len(errs) == 0 {
		t.Error("prey outside a vow clause should be a syntax error")
	}
}
