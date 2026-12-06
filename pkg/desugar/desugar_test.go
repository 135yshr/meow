package desugar_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/desugar"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/prelude"
)

// rewritten parses meow source and runs the pass over it.
func rewritten(t *testing.T, src string) *ast.Program {
	t.Helper()
	prog, errs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
	if len(errs) > 0 {
		t.Fatalf("parse: %v\n%s", errs, src)
	}
	desugar.Program(prog, nil)
	return prog
}

// fn finds the function called name.
func fn(t *testing.T, prog *ast.Program, name string) *ast.FuncStmt {
	t.Helper()
	for _, s := range prog.Stmts {
		if f, ok := s.(*ast.FuncStmt); ok && f.Name == name {
			return f
		}
	}
	t.Fatalf("no function %s", name)
	return nil
}

// tries are the `?` that are still to be rewritten under node.
func tries(node ast.Node) []*ast.TryExpr {
	var out []*ast.TryExpr
	for n := range ast.Preorder(node) {
		if t, ok := n.(*ast.TryExpr); ok {
			out = append(out, t)
		}
	}
	return out
}

// matches are the matches made from a `?` under node.
func matches(node ast.Node) []*ast.MatchExpr {
	var out []*ast.MatchExpr
	for n := range ast.Preorder(node) {
		if m, ok := n.(*ast.MatchExpr); ok && m.Try != nil {
			out = append(out, m)
		}
	}
	return out
}

// wrapped answers x when e is Ok(x).
func wrapped(e ast.Expr) (ast.Expr, bool) {
	c, ok := e.(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return nil, false
	}
	id, ok := c.Fn.(*ast.Ident)
	if !ok || id.Name != prelude.Ok {
		return nil, false
	}
	return c.Args[0], true
}

// lastExpr is the expression a branch ends in.
func lastExpr(t *testing.T, stmts []ast.Stmt) ast.Expr {
	t.Helper()
	if len(stmts) == 0 {
		t.Fatal("empty branch")
	}
	es, ok := stmts[len(stmts)-1].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("a branch ends in %T, want an expression", stmts[len(stmts)-1])
	}
	return es.Expr
}

const issue = `meow half(n int) landing[int, string] {
  sniff (n % 2 == 0) { landed(n / 2) } scratch { tumbled("odd") }
}
meow f(n int) landing[int, string] {
  nyan k = sniff (n > 0) { half(n)? } scratch { 0 }
  landed(k + 1)
}
`

// The example of the issue: the if is made a value that is a Result, and the
// outer `?` binds it over the rest of the function.
func TestAnIfWithATryInABranchBecomesAResultThatIsBound(t *testing.T) {
	f := fn(t, rewritten(t, issue), "f")
	if left := tries(f); len(left) != 0 {
		t.Fatalf("%d ? left", len(left))
	}
	if len(f.Body) != 1 {
		t.Fatalf("body has %d statements, want the one match", len(f.Body))
	}
	ret, ok := f.Body[0].(*ast.ReturnStmt)
	if !ok {
		t.Fatalf("body is %T, want a return", f.Body[0])
	}
	outer, ok := ret.Value.(*ast.MatchExpr)
	if !ok || !outer.Tail || outer.Try == nil || outer.Try.Exit || outer.Try.Branch {
		t.Fatalf("outer is %#v, want a tail match of a ? that ends the function", ret.Value)
	}
	ife, ok := outer.Subject.(*ast.IfStmt)
	if !ok {
		t.Fatalf("the outer ? binds %T, want the if", outer.Subject)
	}
	inner, ok := lastExpr(t, ife.Body).(*ast.MatchExpr)
	if !ok || inner.Try == nil || !inner.Try.Branch {
		t.Fatalf("then branch ends in %#v, want a match that ends a branch", lastExpr(t, ife.Body))
	}
	if v, ok := wrapped(lastExpr(t, ife.ElseBody)); !ok {
		t.Errorf("else branch ends in %#v, want Ok(0)", lastExpr(t, ife.ElseBody))
	} else if lit, ok := v.(*ast.IntLit); !ok || lit.Value != 0 {
		t.Errorf("else branch wraps %#v, want 0", v)
	}
}

const helpers = `meow half(n int) landing[int, string] {
  sniff (n % 2 == 0) { landed(n / 2) } scratch { tumbled("odd") }
}
meow check(n int) landing[int, string] {
  sniff (n > 0) { landed(n) } scratch { tumbled("neg") }
}
`

// outerMatch is the match that binds the rewritten statement of f, which is
// the whole body.
func outerMatch(t *testing.T, f *ast.FuncStmt) *ast.MatchExpr {
	t.Helper()
	if len(f.Body) != 1 {
		t.Fatalf("body has %d statements, want the one match", len(f.Body))
	}
	ret, ok := f.Body[0].(*ast.ReturnStmt)
	if !ok {
		t.Fatalf("body is %T, want a return", f.Body[0])
	}
	m, ok := ret.Value.(*ast.MatchExpr)
	if !ok || !m.Tail || m.Try == nil {
		t.Fatalf("body returns %#v, want a tail match of a ?", ret.Value)
	}
	return m
}

// unitOk reports whether e is Ok(()).
func unitOk(e ast.Expr) bool {
	v, ok := wrapped(e)
	if !ok {
		return false
	}
	_, isUnit := v.(*ast.UnitLit)
	return isUnit
}

func TestATryOnlyInTheElseBranchWrapsTheThenBranchToo(t *testing.T) {
	src := helpers + `meow f(n int) landing[int, string] {
  nyan k = sniff (n > 0) { 7 } scratch { half(n)? }
  landed(k + 1)
}
`
	f := fn(t, rewritten(t, src), "f")
	if left := tries(f); len(left) != 0 {
		t.Fatalf("%d ? left", len(left))
	}
	ife, ok := outerMatch(t, f).Subject.(*ast.IfStmt)
	if !ok {
		t.Fatal("the outer ? does not bind the if")
	}
	if v, ok := wrapped(lastExpr(t, ife.Body)); !ok {
		t.Errorf("then branch ends in %#v, want Ok(7)", lastExpr(t, ife.Body))
	} else if lit, ok := v.(*ast.IntLit); !ok || lit.Value != 7 {
		t.Errorf("then branch wraps %#v, want 7", v)
	}
	if m, ok := lastExpr(t, ife.ElseBody).(*ast.MatchExpr); !ok || !m.Try.Branch {
		t.Errorf("else branch ends in %#v, want a match that ends a branch", lastExpr(t, ife.ElseBody))
	}
}

func TestAnIfStatementWithATryAndNoElseGetsAnElseAndGivesUnit(t *testing.T) {
	src := helpers + `meow f(n int) landing[int, string] {
  sniff (n > 0) { check(n)? }
  landed(n)
}
`
	f := fn(t, rewritten(t, src), "f")
	if left := tries(f); len(left) != 0 {
		t.Fatalf("%d ? left", len(left))
	}
	outer := outerMatch(t, f)
	if outer.Try.Branch || outer.Try.Exit {
		t.Fatal("the outer ? should end the function")
	}
	ife, ok := outer.Subject.(*ast.IfStmt)
	if !ok {
		t.Fatalf("the outer ? binds %T, want the if", outer.Subject)
	}
	if len(ife.ElseBody) != 1 || !unitOk(lastExpr(t, ife.ElseBody)) {
		t.Errorf("else is %#v, want Ok(())", ife.ElseBody)
	}
	inner, ok := lastExpr(t, ife.Body).(*ast.MatchExpr)
	if !ok {
		t.Fatalf("then branch ends in %T, want the match of check(n)?", lastExpr(t, ife.Body))
	}
	block := inner.Arms[0].Body.(*ast.BlockExpr)
	if !unitOk(lastExpr(t, block.Stmts)) {
		t.Errorf("the rest of the then branch ends in %#v, want Ok(())", lastExpr(t, block.Stmts))
	}
}

// armValue is the value of the arm of a rewritten match: its body, or the last
// expression of its block.
func armValue(t *testing.T, arm ast.MatchArm) ast.Expr {
	t.Helper()
	if b, ok := arm.Body.(*ast.BlockExpr); ok {
		return lastExpr(t, b.Stmts)
	}
	return arm.Body
}

func TestEveryArmOfAMatchWithATryIsWrapped(t *testing.T) {
	src := helpers + `meow f(n int) landing[int, string] {
  nyan k = peek(n) {
    0 => 1,
    1 => half(n)?,
    _ => {
      nyan z = n + 1
      z
    }
  }
  landed(k + 1)
}
`
	f := fn(t, rewritten(t, src), "f")
	if left := tries(f); len(left) != 0 {
		t.Fatalf("%d ? left", len(left))
	}
	m, ok := outerMatch(t, f).Subject.(*ast.MatchExpr)
	if !ok || m.Try != nil {
		t.Fatalf("the outer ? binds %#v, want the user's match", outerMatch(t, f).Subject)
	}
	if len(m.Arms) != 3 {
		t.Fatalf("%d arms", len(m.Arms))
	}
	if _, ok := wrapped(armValue(t, m.Arms[0])); !ok {
		t.Errorf("arm 0 gives %#v, want Ok(1)", armValue(t, m.Arms[0]))
	}
	if inner, ok := m.Arms[1].Body.(*ast.MatchExpr); !ok || !inner.Try.Branch {
		t.Errorf("arm 1 is %#v, want a match that ends a branch", m.Arms[1].Body)
	}
	if _, ok := wrapped(armValue(t, m.Arms[2])); !ok {
		t.Errorf("arm 2 gives %#v, want Ok(z)", armValue(t, m.Arms[2]))
	}
}

func TestAMatchThatIsNotLastIsWrappedToo(t *testing.T) {
	src := helpers + `meow f(n int) landing[int, string] {
  peek(n) {
    0 => (),
    _ => nya(check(n)?)
  }
  landed(n)
}
`
	f := fn(t, rewritten(t, src), "f")
	if left := tries(f); len(left) != 0 {
		t.Fatalf("%d ? left", len(left))
	}
	if _, ok := outerMatch(t, f).Subject.(*ast.MatchExpr); !ok {
		t.Errorf("the outer ? binds %T, want the match", outerMatch(t, f).Subject)
	}
}

func TestTwoTriesInABranchNestAndBindOnlyTheRestOfTheBranch(t *testing.T) {
	src := helpers + `meow f(n int) landing[int, string] {
  nyan k = sniff (n > 0) { half(n)? + check(n)? } scratch { 0 }
  landed(k + 1)
}
`
	f := fn(t, rewritten(t, src), "f")
	if left := tries(f); len(left) != 0 {
		t.Fatalf("%d ? left", len(left))
	}
	ife := outerMatch(t, f).Subject.(*ast.IfStmt)
	first, ok := lastExpr(t, ife.Body).(*ast.MatchExpr)
	if !ok || !first.Try.Branch {
		t.Fatalf("then branch ends in %#v", lastExpr(t, ife.Body))
	}
	second, ok := armValue(t, first.Arms[0]).(*ast.MatchExpr)
	if !ok || !second.Try.Branch {
		t.Fatalf("the Ok arm of the first ends in %#v, want the second match", armValue(t, first.Arms[0]))
	}
	if _, ok := wrapped(armValue(t, second.Arms[0])); !ok {
		t.Errorf("the second ends in %#v, want Ok(…)", armValue(t, second.Arms[0]))
	}
	// Nothing of the function's rest is inside the branch.
	if n := len(matches(ife)); n != 2 {
		t.Errorf("%d matches of a ? in the if, want 2", n)
	}
}

func TestNestedIfsAreRewrittenInsideOut(t *testing.T) {
	src := helpers + `meow f(n int) landing[int, string] {
  nyan k = sniff (n > 0) {
    sniff (n > 5) { half(n)? } scratch { 1 }
  } scratch { 0 }
  landed(k + 1)
}
`
	f := fn(t, rewritten(t, src), "f")
	if left := tries(f); len(left) != 0 {
		t.Fatalf("%d ? left", len(left))
	}
	outer := outerMatch(t, f)
	if outer.Try.Branch {
		t.Error("the outermost ? should end the function")
	}
	ms := matches(outer.Subject)
	var branch, ending int
	for _, m := range ms {
		if m.Try.Branch {
			branch++
		} else {
			ending++
		}
	}
	// half(n)? binds its branch; the inner if is bound by a ? in the outer's
	// then branch; the outer if is bound by the one that ends the function.
	if branch != 2 || ending != 0 {
		t.Errorf("%d branch matches and %d others inside the outer if, want 2 and 0", branch, ending)
	}
}

func TestAnInfixTryInABranchMakesTheErrOfTheMappedError(t *testing.T) {
	src := helpers + `meow wrap(e string) string { e }
meow f(n int) landing[int, string] {
  nyan k = sniff (n > 0) { half(n) ? wrap } scratch { 0 }
  landed(k + 1)
}
`
	f := fn(t, rewritten(t, src), "f")
	ife := outerMatch(t, f).Subject.(*ast.IfStmt)
	inner := lastExpr(t, ife.Body).(*ast.MatchExpr)
	call, ok := inner.Arms[1].Body.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		t.Fatalf("the Err arm is %#v", inner.Arms[1].Body)
	}
	if id, isIdent := call.Fn.(*ast.Ident); !isIdent || id.Name != prelude.Err {
		t.Fatalf("the Err arm calls %#v", call.Fn)
	}
	mapped, ok := call.Args[0].(*ast.CallExpr)
	if !ok {
		t.Fatalf("the Err arm holds %#v, want wrap(e)", call.Args[0])
	}
	if id, isIdent := mapped.Fn.(*ast.Ident); !isIdent || id.Name != "wrap" {
		t.Errorf("the error is made by %#v, want wrap", mapped.Fn)
	}
}

func TestTheRewriteIsIdempotent(t *testing.T) {
	prog := rewritten(t, issue)
	count := func() int { return len(matches(fn(t, prog, "f"))) }
	n := count()
	desugar.Program(prog, nil)
	if got := count(); got != n || len(tries(prog)) != 0 {
		t.Errorf("a second pass left %d matches of a ? (was %d) and %d ?", got, n, len(tries(prog)))
	}
}

// What is left a TryExpr is refused by the checker.
func TestATryThatMayNotRunOrStatesAFactIsNotWrapped(t *testing.T) {
	for name, src := range map[string]string{
		"right of &&": helpers + `meow f(n int) landing[bool, string] {
  nyan k = (n > 0) && sniff (n > 1) { check(n)? > 0 } scratch { yarn }
  landed(k)
}
`,
		"right of ||": helpers + `meow f(n int) landing[bool, string] {
  nyan k = (n > 0) || sniff (n > 1) { check(n)? > 0 } scratch { yarn }
  landed(k)
}
`,
		"guard": helpers + `meow f(n int) landing[int, string] {
  peek(n) {
    x sniff (check(x)? > 0) => landed(1),
    _ => landed(2)
  }
}
`,
		"requires": helpers + `meow f(n int) landing[int, string]
  beg check(n)? > 0 {
  landed(n)
}
`,
		"ensures": helpers + `meow f(n int) landing[int, string]
  vow check(n)? > 0 {
  landed(n)
}
`,
	} {
		prog, errs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
		if len(errs) > 0 {
			t.Errorf("%s: parse: %v", name, errs)
			continue
		}
		desugar.Program(prog, nil)
		f := fn(t, prog, "f")
		left := len(tries(f))
		for _, c := range append(append([]ast.Expr{}, f.Requires...), f.Ensures...) {
			left += len(tries(c))
		}
		if left == 0 {
			t.Errorf("%s: the ? was rewritten", name)
		}
	}
}

// At the top level and in a test there is no function to return from.
func TestATryAtTheTopLevelAndInATestExitsInPlace(t *testing.T) {
	src := helpers + `nyan top = sniff (yarn) { check(1)? } scratch { 0 }
meow test_one() {
  nyan k = sniff (yarn) { check(1)? } scratch { 0 }
  nya(k)
}
`
	prog := rewritten(t, src)
	if left := tries(prog); len(left) != 0 {
		t.Fatalf("%d ? left", len(left))
	}
	var exits, branches int
	for _, m := range matches(prog) {
		if m.Try.Exit && len(m.Try.Wraps) == 0 {
			exits++
		}
		if m.Try.Branch {
			branches++
		}
	}
	if exits != 2 || branches != 0 {
		t.Errorf("%d exit matches and %d branch matches, want only exits", exits, branches)
	}
	for n := range ast.Preorder(prog) {
		if c, ok := n.(*ast.CallExpr); ok {
			if id, ok := c.Fn.(*ast.Ident); ok && id.Name == prelude.Ok && len(c.Args) == 1 {
				if _, isUnit := c.Args[0].(*ast.UnitLit); isUnit {
					t.Error("an Ok(()) was written where nothing is wrapped")
				}
			}
		}
	}
}

func TestAStatementIfWithBothBringAndATryIsNotWrapped(t *testing.T) {
	src := helpers + `meow f(n int) landing[int, string] {
  sniff (n > 0) {
    check(n)?
    bring landed(1)
  }
  landed(n)
}
`
	f := fn(t, rewritten(t, src), "f")
	if len(tries(f)) == 0 {
		t.Error("the ? was rewritten in an if that has a bring")
	}
}

func TestAStatementIfBranchThatEndsInAnotherStatementGivesUnit(t *testing.T) {
	src := helpers + `meow f(n int) landing[int, string] {
  sniff (n > 0) {
    check(n)?
    nyan z = 1
  }
  landed(n)
}
`
	f := fn(t, rewritten(t, src), "f")
	ife := outerMatch(t, f).Subject.(*ast.IfStmt)
	inner := lastExpr(t, ife.Body).(*ast.MatchExpr)
	block := inner.Arms[0].Body.(*ast.BlockExpr)
	if !unitOk(lastExpr(t, block.Stmts)) {
		t.Errorf("the rest ends in %#v, want Ok(())", lastExpr(t, block.Stmts))
	}
}
