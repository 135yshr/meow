package mutation_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/mutation"
)

const shapeSrc = `meow shape(xs litter[int]) int {
  peek(xs) {
    [] => 0,
    [a, b] => 2,
    [a, .._] => 1
  }
}`

// listPatterns answers the list patterns at the top of the arms of the first
// peek in the first function.
func listPatterns(t *testing.T, prog *ast.Program) []*ast.ListPattern {
	t.Helper()
	m := firstMatch(t, prog)
	var out []*ast.ListPattern
	for _, arm := range m.Arms {
		if lp, ok := arm.Pattern.(*ast.ListPattern); ok {
			out = append(out, lp)
		}
	}
	return out
}

// firstMatch answers the peek the first function of prog is made of, written
// as its value or returned.
func firstMatch(t *testing.T, prog *ast.Program) *ast.MatchExpr {
	t.Helper()
	var e ast.Expr
	switch s := prog.Stmts[0].(*ast.FuncStmt).Body[0].(type) {
	case *ast.ExprStmt:
		e = s.Expr
	case *ast.ReturnStmt:
		e = s.Value
	}
	m, ok := e.(*ast.MatchExpr)
	if !ok {
		t.Fatalf("the first function is %T, not a peek", e)
	}
	return m
}

func lengthSwaps(mutants []mutation.Mutant) []mutation.Mutant {
	var out []mutation.Mutant
	for _, m := range mutants {
		if m.Kind == mutation.ListLengthSwap {
			out = append(out, m)
		}
	}
	return out
}

// A list pattern of an exact length is made to match longer lists too, and one
// whose rest is thrown away is made to match that length only. [] is a list
// pattern of length zero, so it is mutated as well.
func TestEnumerateListLengthSwap(t *testing.T) {
	prog := parse(t, shapeSrc)
	swaps := lengthSwaps(mutation.Enumerate(prog))
	if len(swaps) != 3 {
		t.Fatalf("ListLengthSwap = %d, want 3 ([], [a, b] and [a, .._])", len(swaps))
	}
	pats := listPatterns(t, prog)
	for i, m := range swaps {
		p := pats[i]
		hadRest := p.Rest != nil
		m.Apply()
		if (p.Rest != nil) == hadRest {
			t.Errorf("[%d] %s: Apply left the rest as it was", m.ID, m.Description)
		}
		m.Undo()
		if (p.Rest != nil) != hadRest {
			t.Errorf("[%d] %s: Undo did not restore the rest", m.ID, m.Description)
		}
	}
}

// A rest that is bound to a name is read by the arm's body, so it is never
// taken away: the mutant would not build.
func TestEnumerateListLengthSwapKeepsABoundRest(t *testing.T) {
	prog := parse(t, `meow sum(xs litter[int]) int {
  peek(xs) {
    [] => 0,
    [x, ..rest] => x + sum(rest)
  }
}`)
	if n := len(lengthSwaps(mutation.Enumerate(prog))); n != 1 {
		t.Errorf("ListLengthSwap = %d, want 1 (only [])", n)
	}
}

// A list pattern nested in another, or in a tuple, is mutated too.
func TestEnumerateListLengthSwapNested(t *testing.T) {
	prog := parse(t, `meow f(p (litter[int], int)) int {
  peek(p) {
    ([x], n) => x,
    _ => 0
  }
}`)
	if n := len(lengthSwaps(mutation.Enumerate(prog))); n != 1 {
		t.Errorf("ListLengthSwap = %d, want 1 for the [x] inside the tuple", n)
	}
}

// The literals and range bounds a pattern compares with are mutated as the
// same literals are anywhere else.
func TestEnumeratePatternLiterals(t *testing.T) {
	prog := parse(t, `meow f(xs litter[int]) int {
  peek(xs) {
    [0] => 1,
    [1..9, .._] => 2,
    _ => 3
  }
}`)
	// 0, 1 and 9 in the patterns; 1, 2 and 3 in the bodies.
	if n := kindsOf(mutation.Enumerate(prog))[mutation.IntBoundary]; n != 6 {
		t.Errorf("IntBoundary = %d, want 6", n)
	}
}

// The arms the desugaring of ? wrote are not the program's, so their patterns
// are left alone, as their bodies are.
func TestEnumerateLeavesTheTryArmsAlone(t *testing.T) {
	prog := parse(t, shapeSrc)
	m := firstMatch(t, prog)
	m.Try = &ast.TryOrigin{}
	m.Arms = append(m.Arms[:1], ast.MatchArm{Pattern: &ast.ListPattern{}, Body: &ast.IntLit{Value: 5}})
	swaps := lengthSwaps(mutation.Enumerate(prog))
	if len(swaps) != 1 {
		t.Errorf("ListLengthSwap = %d, want 1 (the first arm only)", len(swaps))
	}
}

func TestSchemaReachesListPatterns(t *testing.T) {
	assertEveryMutantInSchema(t, shapeSrc)
	assertEveryMutantInSchema(t, `meow f(xs litter[int]) int {
  peek(xs) {
    [0] => 1,
    [-1, .._] => 4,
    [1..9, .._] => 2,
    _ => 3
  }
}`)
}

// A length swap is not an expression to replace: the generated code tests the
// pattern's length with or without a rest depending on the running mutant, so
// that it works however the peek is generated, a peek a function returns
// included.
func TestListSchemaNamesThePatternOfEachLengthSwap(t *testing.T) {
	prog := parse(t, shapeSrc)
	mutants := mutation.Enumerate(prog)
	schema := mutation.BuildListSchema(mutants)
	swaps := lengthSwaps(mutants)
	for i, p := range listPatterns(t, prog) {
		ids := schema[p]
		if len(ids) != 1 || ids[0] != swaps[i].ID {
			t.Errorf("arm %d: ids = %v, want [%d]", i, ids, swaps[i].ID)
		}
	}
	if len(schema) != 3 {
		t.Errorf("patterns in the schema = %d, want 3", len(schema))
	}
}
