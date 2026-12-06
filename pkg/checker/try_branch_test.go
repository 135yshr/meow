package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/whisker"
)

// wskInfo checks Whisker source and answers the type info and the errors, one
// to a line.
func wskInfo(t *testing.T, src string) (typeInfo *checker.TypeInfo, messages string) {
	t.Helper()
	prog, perrs := whisker.Parse(src, "t.wsk")
	if len(perrs) > 0 {
		t.Fatalf("parse: %v\n%s", perrs, src)
	}
	info, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error() + "\n")
	}
	return info, b.String()
}

const meowIssue = `meow half(n int) landing[int, string] {
  sniff (n % 2 == 0) { landed(n / 2) } scratch { tumbled("odd") }
}
meow f(n int) landing[int, string] {
  nyan k = sniff (n > 0) { half(n)? } scratch { 0 }
  landed(k + 1)
}
`

const wskIssue = `fn half(n Int) Result[Int, String] {
  if n % 2 == 0 { Ok(n / 2) } else { Err("odd") }
}
fn f(n Int) Result[Int, String] {
  k := if n > 0 { half(n)? } else { 0 }
  Ok(k + 1)
}
`

func TestTheExampleOfTheIssueChecksInMeowAndWhisker(t *testing.T) {
	info, errs := check(t, meowIssue)
	if len(errs) > 0 {
		t.Fatalf("meow: unexpected errors: %v", errs)
	}
	if got := info.VarTypes["k"]; got == nil || got.String() != "int" {
		t.Errorf("meow: k has type %v, want int", got)
	}
	winfo, werrs := wskInfo(t, wskIssue)
	if werrs != "" {
		t.Fatalf("whisker: unexpected errors:\n%s", werrs)
	}
	if got := winfo.VarTypes["k"]; got == nil || got.String() != "int" {
		t.Errorf("whisker: k has type %v, want Int", got)
	}
}

func funcNamed(t *testing.T, prog *ast.Program, name string) *ast.FuncStmt {
	t.Helper()
	for _, s := range prog.Stmts {
		if f, ok := s.(*ast.FuncStmt); ok && f.Name == name {
			return f
		}
	}
	t.Fatalf("no function %s", name)
	return nil
}

// The Ok(…) the desugaring wrapped the branches in are Some(…) in a function
// that returns an Option, with the Some(()) of a branch that has no value.
func TestTheWrappersOfAnOptionFunctionAreSome(t *testing.T) {
	src := `fn ping(n Int) Option[Unit] {
  if n > 0 { Some(()) } else { None }
}
fn first(n Int) Option[Int] {
  if n > 0 { Some(n) } else { None }
}
fn f(n Int) Option[Int] {
  if n > 0 { ping(n)? }
  k := if n > 1 { first(n)? } else { 0 }
  Some(k)
}
`
	prog, perrs := whisker.Parse(src, "t.wsk")
	if len(perrs) > 0 {
		t.Fatalf("parse: %v", perrs)
	}
	if _, errs := checker.NewWithDialect(dialect.Whisker).Check(prog); len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	var some, unitSome int
	for n := range ast.Preorder(funcNamed(t, prog, "f")) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			continue
		}
		id, ok := call.Fn.(*ast.Ident)
		if !ok {
			continue
		}
		if id.Name == prelude.Ok {
			t.Errorf("an Ok(…) is left in an Option function at %v", call.Pos())
		}
		if id.Name == prelude.Some {
			some++
			if _, isUnit := call.Args[0].(*ast.UnitLit); isUnit {
				unitSome++
			}
		}
	}
	if some < 3 || unitSome != 2 {
		t.Errorf("%d Some calls and %d Some(()), want at least 3 and 2 (the then rest and the added else)", some, unitSome)
	}
}

func TestAnInfixTryInABranchChecksForAnOptionAndAResult(t *testing.T) {
	src := `fn find(n Int) Option[Int] {
  if n > 0 { Some(n) } else { None }
}
fn lookup(n Int) Result[Int, Int] {
  if n > 0 { Ok(n) } else { Err(n) }
}
fn missing() String { "missing" }
fn describe(e Int) String { "bad" }
fn f(n Int) Result[Int, String] {
  a := if n > 0 { find(n) ? missing } else { 0 }
  b := if n > 1 { lookup(n) ? describe } else { 0 }
  Ok(a + b)
}
`
	if _, errs := wskInfo(t, src); errs != "" {
		t.Errorf("unexpected errors:\n%s", errs)
	}
}

// The rules for how a ? meets the function around it hold in a branch, and say
// what they say elsewhere.
func TestTheRulesOfTryApplyInABranch(t *testing.T) {
	pre := `fn half(n Int) Result[Int, String] {
  if n % 2 == 0 { Ok(n / 2) } else { Err("odd") }
}
fn find(n Int) Option[Int] {
  if n > 0 { Some(n) } else { None }
}
`
	for name, tt := range map[string]struct{ src, want string }{
		"another error type":                 {pre + "fn g(n Int) Result[Int, Int] {\n  k := if n > 0 { half(n)? } else { 0 }\n  Ok(k)\n}\n", "has to be assignable to the error type"},
		"a Result in an Option function":     {pre + "fn g(n Int) Option[Int] {\n  k := if n > 0 { half(n)? } else { 0 }\n  Some(k)\n}\n", "returns an Option"},
		"a bare Option in a Result function": {pre + "fn g(n Int) Result[Int, String] {\n  k := if n > 0 { find(n)? } else { 0 }\n  Ok(k)\n}\n", "an Option has no error to pass on"},
		"no declared result":                 {pre + "fn g(n Int) {\n  k := if n > 0 { half(n)? } else { 0 }\n  k\n}\n", "declares no result type"},
	} {
		got := wskErrs(t, tt.src)
		if !strings.Contains(got, tt.want) {
			t.Errorf("%s: errors = %q, want %q", name, got, tt.want)
		}
	}
}

func TestBranchesThatDisagreeAreSaidInTheTypesTheyGive(t *testing.T) {
	src := `fn half(n Int) Result[Int, String] {
  if n % 2 == 0 { Ok(n / 2) } else { Err("odd") }
}
fn g(n Int) Result[Int, String] {
  k := if n > 0 { half(n)? } else { "x" }
  Ok(0)
}
`
	got := wskErrs(t, src)
	if !strings.Contains(got, "inconsistent types: Int vs String") {
		t.Errorf("errors = %q, want the branches named by Int and String", got)
	}
}

func TestArmsThatDisagreeAreSaidInTheTypesTheyGive(t *testing.T) {
	src := meowIssue + `meow g(n int) landing[int, string] {
  nyan k = peek(n) {
    0 => half(n)?,
    _ => "x"
  }
  landed(0)
}
`
	got := checkErrors(t, src)
	if !strings.Contains(got, "Match arms have inconsistent types: int vs string") {
		t.Errorf("errors = %q, want the arms named by int and string", got)
	}
}

func TestWhatTryCannotBeNoLongerSaysABlockThatSomethingFollows(t *testing.T) {
	pre := "fn ok(b Bool) Result[Bool, String] {\n  return Ok(b)\n}\n"
	got := wskErrs(t, pre+"fn g(a Bool) Result[Bool, String] {\n  return Ok(a && ok(true)?)\n}\n")
	if !strings.Contains(got, "? cannot be used here") {
		t.Fatalf("errors = %q", got)
	}
	if strings.Contains(got, "something follows") {
		t.Errorf("errors = %q, a block that something follows is allowed now", got)
	}
	for _, place := range []string{"&&", "guard", "contract"} {
		if !strings.Contains(got, place) {
			t.Errorf("errors = %q, want %q named as a place it cannot be", got, place)
		}
	}
}

// A call of the function itself that the rest of the function ends in is still
// a tail call; one in a branch, which a `?` binds, is not.
func TestTheRestAfterATryInABranchKeepsItsTailCall(t *testing.T) {
	src := meowIssue + `meow loop(n int, acc int) landing[int, string] {
  nyan k = sniff (n > 1) { loop(n - 1, acc)? } scratch { half(n)? }
  sniff (n == 0) { bring landed(acc) }
  bring loop(n - 2, acc + k)
}
`
	lines := tailCallLines(t, src)
	if len(lines) != 1 || !lines[11] {
		t.Errorf("tail calls on lines %v, want only line 11", lines)
	}
}

func TestAStatementIfWithBothBringAndATryIsStillRefused(t *testing.T) {
	src := meowIssue + `meow g(n int) landing[int, string] {
  sniff (n > 0) {
    half(n)?
    bring landed(1)
  }
  landed(n)
}
`
	if got := checkErrors(t, src); !strings.Contains(got, "? cannot be used here") {
		t.Errorf("errors = %q, want ? refused", got)
	}
}

func TestATryInABranchOfALambdaWithNoResultTypeChecks(t *testing.T) {
	src := `fn first(n Int) Option[Int] {
  if n > 0 { Some(n) } else { None }
}
fn half(n Int) Result[Int, String] {
  if n % 2 == 0 { Ok(n / 2) } else { Err("odd") }
}
fn f() Option[Int] {
  g := fn(n Int) { k := if n > 0 { first(n)? } else { 0 }
    Some(k) }
  g(1)
}
fn h() Result[Int, String] {
  g := fn(n Int) { k := if n > 0 { half(n)? } else { 0 }
    Ok(k) }
  g(1)
}
`
	if _, errs := wskInfo(t, src); errs != "" {
		t.Errorf("unexpected errors:\n%s", errs)
	}
}

func TestAMappedErrorOfTheWrongTypeIsRefusedInABranch(t *testing.T) {
	src := `fn half(n Int) Result[Int, String] {
  if n % 2 == 0 { Ok(n / 2) } else { Err("odd") }
}
fn code(e String) Int { 1 }
fn g(n Int) Result[Int, String] {
  k := if n > 0 { half(n) ? code } else { 0 }
  Ok(k)
}
`
	got := wskErrs(t, src)
	if !strings.Contains(got, "Return type mismatch") {
		t.Errorf("errors = %q, want the error type of the function held to", got)
	}
}

func TestAnOptionTryInABranchChecksInAnOptionFunction(t *testing.T) {
	src := `fn first(n Int) Option[Int] {
  if n > 0 { Some(n) } else { None }
}
fn f(n Int) Option[Int] {
  k := if n > 0 { first(n)? } else { 0 }
  Some(k + 1)
}
fn ping(n Int) Option[Unit] {
  if n > 0 { Some(()) } else { None }
}
fn g(n Int) Option[Int] {
  if n > 0 { ping(n)? }
  Some(n)
}
`
	info, errs := wskInfo(t, src)
	if errs != "" {
		t.Fatalf("unexpected errors:\n%s", errs)
	}
	if got := info.VarTypes["k"]; got == nil || got.String() != "int" {
		t.Errorf("k has type %v, want Int", got)
	}
}
