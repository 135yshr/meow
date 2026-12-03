package leanexport_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/leanexport"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

var update = flag.Bool("update", false, "update golden files")

// export parses and checks a program, in meow or Whisker, and exports it.
func export(t *testing.T, src string, opts leanexport.Options) *leanexport.Result {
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
	return leanexport.Export(prog, info, opts)
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".lean")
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

func TestAddIsOneLine(t *testing.T) {
	r := export(t, "pure fn add(a int, b int) int { a + b }\n", leanexport.Options{})
	if !strings.Contains(r.Source, "def add (a : Int64) (b : Int64) : Int64 := a + b\n") {
		t.Errorf("got:\n%s", r.Source)
	}
	golden(t, "add", r.Source)
}

func TestSizedTypes(t *testing.T) {
	r := export(t, "pure fn f(a int8, b uint32, c byte, d rune, e uint) uint32 { b }\n", leanexport.Options{})
	if !strings.Contains(r.Source, "(a : Int8) (b : UInt32) (c : UInt8) (d : Int32) (e : UInt64) : UInt32") {
		t.Errorf("got:\n%s", r.Source)
	}
}

func TestIfElseWithEarlyReturnAndLet(t *testing.T) {
	r := export(t, `pure fn classify(x int) int {
  if x < 0 { return -1 }
  let y = x * 2
  if y > 100 {
    return 2
  } else {
    return 1
  }
}
`, leanexport.Options{})
	golden(t, "classify", r.Source)
}

func TestMatchIsALeanMatch(t *testing.T) {
	r := export(t, `pure fn name(n int) int {
  return match n {
    0 => 10,
    1 => 20,
    _ => 30
  }
}
pure fn size(n int) int {
  return match n {
    1..9 => 1,
    _ if n < 0 => 0,
    _ => 2
  }
}
`, leanexport.Options{})
	if !strings.Contains(r.Source, "match n with\n") {
		t.Errorf("a literal peek should be a match:\n%s", r.Source)
	}
	golden(t, "match", r.Source)
}

func TestRecursionAndMutualRecursion(t *testing.T) {
	r := export(t, `pure fn fact(n int) int {
  if n <= 1 { return 1 }
  return n * fact(n - 1)
}
pure fn even(n int) bool {
  if n == 0 { return true }
  return odd(n - 1)
}
pure fn odd(n int) bool {
  if n == 0 { return false }
  return even(n - 1)
}
`, leanexport.Options{})
	if !strings.Contains(r.Source, "supply the termination proof on the Lean side") {
		t.Errorf("a recursive file says termination is Lean's to show:\n%s", r.Source)
	}
	if strings.Count(r.Source, "mutual\n") != 1 || !strings.Contains(r.Source, "end\n") {
		t.Errorf("even and odd are one mutual block:\n%s", r.Source)
	}
	golden(t, "recursion", r.Source)
}

func TestCalleesComeFirst(t *testing.T) {
	r := export(t, `pure fn top(x int) int { mid(x) + 1 }
pure fn mid(x int) int { low(x) + 1 }
pure fn low(x int) int { x }
`, leanexport.Options{})
	i, j, k := strings.Index(r.Source, "def low"), strings.Index(r.Source, "def mid"), strings.Index(r.Source, "def top")
	if i >= j || j >= k {
		t.Errorf("a callee is defined before its caller:\n%s", r.Source)
	}
}

func TestWhatCannotBeExportedSaysWhy(t *testing.T) {
	r := export(t, `pure fn loop(n int) int {
  for i in 0..n { let t = i }
  return n
}
pure fn lst(xs list) int { 1 }
pure fn dict(m dict) int { 1 }
pure fn calls_loop(n int) int { loop(n) }
pure fn fine(n int) int { n }
`, leanexport.Options{})
	reasons := map[string]string{}
	for _, s := range r.Skipped {
		reasons[s.Func] = s.Reason
	}
	for name, want := range map[string]string{"loop": "loop", "lst": "list", "dict": "dict", "calls_loop": "loop"} {
		if !strings.Contains(reasons[name], want) {
			t.Errorf("%s: reason %q should mention %q", name, reasons[name], want)
		}
	}
	if len(r.Exported) != 1 || r.Exported[0] != "fine" {
		t.Errorf("exported %v", r.Exported)
	}
}

func TestLeanReservedWordsAreQuoted(t *testing.T) {
	r := export(t, "pure fn def(fun int) int { fun + 1 }\n", leanexport.Options{})
	if !strings.Contains(r.Source, "def «def» (fun : Int64)") && !strings.Contains(r.Source, "def «def» («fun» : Int64) : Int64 := «fun» + 1") {
		t.Errorf("reserved names are quoted:\n%s", r.Source)
	}
	if !strings.Contains(r.Source, "«fun»") || !strings.Contains(r.Source, "«def»") {
		t.Errorf("got:\n%s", r.Source)
	}
}

func TestDivisionIsFlaggedInTheHeader(t *testing.T) {
	r := export(t, "pure fn half(n int) int { n / 2 }\n", leanexport.Options{})
	head, _, _ := strings.Cut(r.Source, "namespace")
	if !strings.Contains(head, "division returns 0 when it divides by zero") {
		t.Errorf("the header should warn about division:\n%s", head)
	}
	if none := export(t, "pure fn id(n int) int { n }\n", leanexport.Options{}); strings.Contains(none.Source, "divides by zero") {
		t.Errorf("no division, no warning:\n%s", none.Source)
	}
}

// The name the peek's subject is bound to must not be one the function uses.
func TestAPeekBinderDoesNotShadowTheFunctionsNames(t *testing.T) {
	r := export(t, "pure fn f(__s int, n int) int {\n  return match n {\n    1..9 => __s,\n    _ => 0\n  }\n}\n", leanexport.Options{})
	if !strings.Contains(r.Source, "let __s_ := n") || !strings.Contains(r.Source, "then __s else") {
		t.Errorf("the binder should be __s_ and the parameter __s left alone:\n%s", r.Source)
	}
}
