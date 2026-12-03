package verify_test

import (
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/verify"
	"github.com/135yshr/meow/pkg/whisker"
)

var update = flag.Bool("update", false, "update golden files")

// translate parses and checks a program, in meow or Whisker, and translates one
// of its functions.
func translate(t *testing.T, src, fn string) (*verify.Verification, error) {
	t.Helper()
	var (
		prog *ast.Program
		errs []*parser.ParseError
		d    *dialect.Dialect
	)
	if strings.Contains(src, "fn ") {
		prog, errs = whisker.Parse(src, "p.wsk")
		d = dialect.Whisker
	} else {
		prog, errs = parser.New(lexer.New(src, "p.nyan").Tokens()).Parse()
	}
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	info, cerrs := checker.NewWithDialect(d).Check(prog)
	if len(cerrs) > 0 {
		t.Fatalf("check: %v", cerrs)
	}
	for _, s := range prog.Stmts {
		if f, ok := s.(*ast.FuncStmt); ok && f.Name == fn {
			return verify.Translate(prog, info, f)
		}
	}
	t.Fatalf("no function %s", fn)
	return nil, nil
}

func script(v *verify.Verification) string {
	var b strings.Builder
	for _, o := range v.Obligations {
		b.WriteString(o.Script + "\n")
	}
	return b.String()
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".smt2")
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s differs from its golden file:\n%s\nwant:\n%s", name, got, want)
	}
}

const absWhisker = `pure fn abs(x int) int
  requires x > -9223372036854775807
  ensures result >= 0
{
  if x < 0 { return -x }
  return x
}
`

func TestAbsAsksWhetherRequiresAndNotEnsuresIsSatisfiable(t *testing.T) {
	v, err := translate(t, absWhisker, "abs")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Obligations) != 1 || v.Obligations[0].Kind != "ensures" {
		t.Fatalf("obligations: %+v", v.Obligations)
	}
	golden(t, "abs", script(v))
}

func TestSizedIntegersAreBitVectorsOfTheirWidth(t *testing.T) {
	v, err := translate(t, "pure fn f(x int8) int8\n  ensures result >= x\n{\n  return x\n}\n", "f")
	if err != nil {
		t.Fatal(err)
	}
	s := script(v)
	if !strings.Contains(s, "(declare-const x (_ BitVec 8))") || strings.Contains(s, "BitVec 64") {
		t.Errorf("int8 should be 8 bits:\n%s", s)
	}
	golden(t, "int8", s)
}

func TestSignedAndUnsignedComparisonsDiffer(t *testing.T) {
	v, err := translate(t, "pure fn f(a uint, b int) bool\n  ensures result == (a > 1 && b > 1)\n{\n  return a > 1 && b > 1\n}\n", "f")
	if err != nil {
		t.Fatal(err)
	}
	s := script(v)
	if !strings.Contains(s, "bvugt") || !strings.Contains(s, "bvsgt") {
		t.Errorf("want bvugt for uint and bvsgt for int:\n%s", s)
	}
}

func TestEveryPathIsAnIte(t *testing.T) {
	v, err := translate(t, `pure fn sign(x int) int
  ensures result >= -1
  ensures result <= 1
{
  if x < 0 { return -1 }
  let r = match x {
    0 => 0,
    _ => 1,
  }
  return r
}
`, "sign")
	if err != nil {
		t.Fatal(err)
	}
	s := script(v)
	if strings.Count(s, "(ite ") < 2*len(v.Obligations) {
		t.Errorf("want both the if and the peek as ite:\n%s", s)
	}
	golden(t, "sign", s)
}

func TestACalleesContractReplacesItsBody(t *testing.T) {
	v, err := translate(t, `pure fn half(n int) int
  requires n >= 0
  ensures result >= 0
  ensures result <= n
{
  return n / 2
}
pure fn quarter(n int) int
  requires n >= 0
  ensures result <= n
{
  return half(half(n))
}
`, "quarter")
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, o := range v.Obligations {
		kinds = append(kinds, o.Kind)
	}
	// one ensures, and the two calls of half each have a requires to prove
	if strings.Join(kinds, ",") != "ensures,call,call" {
		t.Errorf("obligations: %v", kinds)
	}
	s := script(v)
	if strings.Contains(s, "bvsdiv") {
		t.Errorf("half's body must not be expanded:\n%s", s)
	}
	if !strings.Contains(s, "(=> ") {
		t.Errorf("half's ensures should be assumed of what it returns:\n%s", s)
	}
	golden(t, "quarter", s)
}

func TestDivisionAddsANonZeroDivisorObligation(t *testing.T) {
	v, err := translate(t, "pure fn f(a int, b int) int\n  ensures result == a / b\n{\n  return a / b\n}\n", "f")
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, o := range v.Obligations {
		if o.Kind == "divisor" {
			found = strings.Contains(o.Script, "(= b (_ bv0 64))")
		}
	}
	if !found {
		t.Errorf("no divisor obligation: %+v", v.Obligations)
	}
}

func TestADivisionBehindAGuardOnlyCountsWhereItIsReached(t *testing.T) {
	v, err := translate(t, "pure fn f(a int, b int) int\n  ensures result >= 0 || result < 0\n{\n  if b == 0 { return 0 }\n  return a / b\n}\n", "f")
	if err != nil {
		t.Fatal(err)
	}
	divisors := 0
	for _, o := range v.Obligations {
		if o.Kind != "divisor" {
			continue
		}
		divisors++
		if !strings.Contains(o.Script, "(not (= b (_ bv0 64)))") {
			t.Errorf("the divisor obligation should carry the guard b != 0:\n%s", o.Script)
		}
	}
	if divisors != 1 {
		t.Errorf("want exactly one divisor obligation, got %d", divisors)
	}
}

func TestWhatIsOutOfScopeSaysWhy(t *testing.T) {
	cases := map[string]struct{ src, why string }{
		"loop":      {"pure fn f(n int) int\n  ensures result >= 0\n{\n  for i in 0..n { let t = i }\n  return n\n}\n", "loop"},
		"recursion": {"pure fn f(n int) int\n  requires n >= 0\n  ensures result >= 0\n{\n  if n == 0 { return 0 }\n  return f(n - 1)\n}\n", "recursion"},
		"float":     {"pure fn f(x float) float\n  ensures result >= 0.0\n{\n  return x\n}\n", "float"},
		"string":    {"pure fn f(s string) int\n  ensures result >= 0\n{\n  return 1\n}\n", "string"},
		"list":      {"pure fn f(xs list) int\n  ensures result >= 0\n{\n  return 1\n}\n", "list"},
		"not pure":  {"fn f(x int) int\n  ensures result >= 0\n{\n  return x\n}\n", "not a pure function"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			v, err := translate(t, tc.src, "f")
			var u *verify.Unsupported
			if !errors.As(err, &u) {
				t.Fatalf("want Unsupported, got %v (%v)", err, v)
			}
			if v != nil || !strings.Contains(u.Reason, tc.why) {
				t.Errorf("reason %q should mention %q", u.Reason, tc.why)
			}
		})
	}
}

// With z3 on the path, every script written here has to be one it accepts, and
// the verdicts have to be the right ones.
func TestZ3AcceptsTheScripts(t *testing.T) {
	z3, err := exec.LookPath("z3")
	if err != nil {
		t.Skip("z3 is not installed")
	}
	cases := []struct {
		name, src, fn, want string
	}{
		{"abs holds", absWhisker, "abs", "unsat"},
		{"abs without its requires is broken at the minimum",
			"pure fn abs(x int) int\n  ensures result >= 0\n{\n  if x < 0 { return -x }\n  return x\n}\n", "abs", "sat"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v, err := translate(t, tc.src, tc.fn)
			if err != nil {
				t.Fatal(err)
			}
			for _, o := range v.Obligations {
				cmd := exec.Command(z3, "-in")
				cmd.Stdin = strings.NewReader(o.Script)
				out, err := cmd.CombinedOutput()
				if err != nil && !strings.Contains(string(out), "sat") {
					t.Fatalf("z3 refused the script: %v\n%s\n%s", err, out, o.Script)
				}
				if got := strings.TrimSpace(string(out)); got != tc.want {
					t.Errorf("z3 says %q, want %q for %s\n%s", got, tc.want, o.Description, o.Script)
				}
			}
		})
	}
}
