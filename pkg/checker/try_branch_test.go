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
func wskInfo(t *testing.T, src string) (*checker.TypeInfo, string) {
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
