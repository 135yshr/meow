package mutation

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
)

// MutantID uniquely identifies a mutation.
type MutantID int

// MutantKind categorizes the type of mutation.
type MutantKind int

const (
	ArithmeticSwap  MutantKind = iota // +↔-, *↔/
	ComparisonSwap                    // ==↔!=, <↔<=, >↔>=
	LogicalSwap                       // &&↔||
	NegationRemoval                   // -x→x, !x→x
	BoolFlip                          // yarn↔hairball
	IntBoundary                       // 0→1, nonzero→0 (an Int or a UInt literal)
	StringEmpty                       // ""→"mutant", non-empty→""
	ConditionNegate                   // if(c)→if(!c)
	ReturnNil                         // last expression x → ()
	PipeRemove                        // xs |=| f → xs
	ListLengthSwap                    // [a, b] → [a, b, .._], [a, .._] → [a]
)

// Mutant represents a single mutation that can be applied to and reverted from the AST.
type Mutant struct {
	ID          MutantID
	Description string
	Pos         token.Position
	Kind        MutantKind
	Apply       func()
	Undo        func()
	// List is the pattern a ListLengthSwap changes, and nil for any other
	// kind. A pattern is not an expression, so the swap is not in the schema
	// BuildSchema makes but in the one BuildListSchema makes.
	List *ast.ListPattern
}

// RunResult holds the outcome of running tests against a single mutant.
type RunResult struct {
	ID     MutantID
	Killed bool
}
