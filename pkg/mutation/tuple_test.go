package mutation_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/mutation"
)

// kindsOf counts the mutants of each kind.
func kindsOf(mutants []mutation.Mutant) map[mutation.MutantKind]int {
	kinds := make(map[mutation.MutantKind]int)
	for _, m := range mutants {
		kinds[m.Kind]++
	}
	return kinds
}

// assertEveryMutantInSchema checks that each mutant the enumerator made is one
// the schema embeds: a mutant missing from it is never switched on, so it
// survives every test and is reported as a gap that is not there.
func assertEveryMutantInSchema(t *testing.T, src string) {
	t.Helper()
	prog := parse(t, src)
	mutants := mutation.Enumerate(prog)
	if len(mutants) == 0 {
		t.Fatal("expected mutations")
	}
	embedded := map[mutation.MutantID]bool{}
	for _, entries := range mutation.BuildSchema(prog, mutants) {
		for _, e := range entries {
			embedded[e.ID] = true
		}
	}
	for _, ids := range mutation.BuildListSchema(mutants) {
		for _, id := range ids {
			embedded[id] = true
		}
	}
	for _, m := range mutants {
		if !embedded[m.ID] {
			t.Errorf("mutant [%d] %s is not in the schema", m.ID, m.Description)
		}
	}
}

// The elements of a tuple are expressions like any other, so the mutants of
// what they are made of reach them.
func TestEnumerateTupleElements(t *testing.T) {
	kinds := kindsOf(mutation.Enumerate(parse(t, `nyan p = (1 + 2, 0)`)))
	if kinds[mutation.ArithmeticSwap] != 1 {
		t.Errorf("ArithmeticSwap = %d, want 1 for the + in the first element", kinds[mutation.ArithmeticSwap])
	}
	// 1, 2 and 0 are each moved to the boundary.
	if kinds[mutation.IntBoundary] != 3 {
		t.Errorf("IntBoundary = %d, want 3", kinds[mutation.IntBoundary])
	}
}

// A binding that takes a tuple apart mutates the value it takes apart.
func TestEnumerateDestructValue(t *testing.T) {
	kinds := kindsOf(mutation.Enumerate(parse(t, `nyan (a, b) = f(1 + 2)`)))
	if kinds[mutation.ArithmeticSwap] != 1 {
		t.Errorf("ArithmeticSwap = %d, want 1 for the + in the value", kinds[mutation.ArithmeticSwap])
	}
}

func TestSchemaReachesTuples(t *testing.T) {
	assertEveryMutantInSchema(t, `meow f(x int) int {
  nyan (a, b) = (x + 1, x * 2)
  bring a - b
}`)
}

func TestSchemaReachesATupleInABlockLambda(t *testing.T) {
	assertEveryMutantInSchema(t, `nyan g = paw(x int) {
  nyan (a, b) = (x + 1, 0)
  bring a
}`)
}
