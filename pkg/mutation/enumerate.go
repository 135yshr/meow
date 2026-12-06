package mutation

import (
	"fmt"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
)

// Enumerate walks the AST and returns all possible mutations.
func Enumerate(prog *ast.Program) []Mutant {
	var e enumerator
	for _, stmt := range prog.Stmts {
		e.enumStmt(stmt)
	}
	return e.mutants
}

type enumerator struct {
	mutants []Mutant
	nextID  MutantID
}

func (e *enumerator) add(desc string, pos token.Position, kind MutantKind, apply, undo func()) {
	e.mutants = append(e.mutants, Mutant{
		ID:          e.nextID,
		Description: desc,
		Pos:         pos,
		Kind:        kind,
		Apply:       apply,
		Undo:        undo,
	})
	e.nextID++
}

func (e *enumerator) enumStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.FuncStmt:
		for _, body := range s.Body {
			e.enumStmt(body)
		}
	case *ast.IfStmt:
		e.enumExpr(s.Condition)
		origCond := s.Condition
		e.add(
			fmt.Sprintf("negate if condition at %s", s.Pos()),
			s.Pos(), ConditionNegate,
			func() {
				s.Condition = &ast.UnaryExpr{
					Token: s.Token,
					Op:    token.NOT,
					Right: origCond,
				}
			},
			func() { s.Condition = origCond },
		)
		for _, body := range s.Body {
			e.enumStmt(body)
		}
		for _, body := range s.ElseBody {
			e.enumStmt(body)
		}
	case *ast.ReturnStmt:
		if s.Value != nil {
			origValue := s.Value
			e.add(
				fmt.Sprintf("replace return with nil at %s", s.Pos()),
				s.Pos(), ReturnNil,
				func() { s.Value = &ast.UnitLit{Token: s.Token} },
				func() { s.Value = origValue },
			)
			e.enumExpr(s.Value)
		}
	case *ast.VarStmt:
		e.enumExpr(s.Value)
	case *ast.DestructStmt:
		e.enumExpr(s.Value)
	case *ast.ExprStmt:
		e.enumExpr(s.Expr)
	}
}

func (e *enumerator) enumExpr(expr ast.Expr) {
	switch ex := expr.(type) {
	case *ast.BinaryExpr:
		e.enumBinary(ex)
		e.enumExpr(ex.Left)
		e.enumExpr(ex.Right)
	case *ast.UnaryExpr:
		e.enumUnary(ex)
		e.enumExpr(ex.Right)
	case *ast.BoolLit:
		origVal := ex.Value
		e.add(
			fmt.Sprintf("flip bool %t→%t at %s", ex.Value, !ex.Value, ex.Pos()),
			ex.Pos(), BoolFlip,
			func() { ex.Value = !ex.Value },
			func() { ex.Value = origVal },
		)
	case *ast.IntLit:
		origVal := ex.Value
		if ex.Value == 0 {
			e.add(
				fmt.Sprintf("int 0→1 at %s", ex.Pos()),
				ex.Pos(), IntBoundary,
				func() { ex.Value = 1 },
				func() { ex.Value = origVal },
			)
		} else {
			e.add(
				fmt.Sprintf("int %d→0 at %s", ex.Value, ex.Pos()),
				ex.Pos(), IntBoundary,
				func() { ex.Value = 0 },
				func() { ex.Value = origVal },
			)
		}
	case *ast.UIntLit:
		// The same boundary as an Int: 0u becomes 1u, anything else 0u, so a
		// mutant is always within 0 to 2^64-1.
		origVal := ex.Value
		if ex.Value == 0 {
			e.add(
				fmt.Sprintf("uint 0→1 at %s", ex.Pos()),
				ex.Pos(), IntBoundary,
				func() { ex.Value = 1 },
				func() { ex.Value = origVal },
			)
		} else {
			e.add(
				fmt.Sprintf("uint %d→0 at %s", ex.Value, ex.Pos()),
				ex.Pos(), IntBoundary,
				func() { ex.Value = 0 },
				func() { ex.Value = origVal },
			)
		}
	case *ast.StringLit:
		origVal := ex.Value
		if ex.Value == "" {
			e.add(
				fmt.Sprintf("string \"\"→\"mutant\" at %s", ex.Pos()),
				ex.Pos(), StringEmpty,
				func() { ex.Value = "mutant" },
				func() { ex.Value = origVal },
			)
		} else {
			e.add(
				fmt.Sprintf("string %q→\"\" at %s", ex.Value, ex.Pos()),
				ex.Pos(), StringEmpty,
				func() { ex.Value = "" },
				func() { ex.Value = origVal },
			)
		}
	case *ast.CallExpr:
		for _, arg := range ex.Args {
			e.enumExpr(arg)
		}
	case *ast.LambdaExpr:
		if ex.Body != nil {
			e.enumExpr(ex.Body)
		}
		for _, stmt := range ex.Block {
			e.enumStmt(stmt)
		}
	case *ast.ListLit:
		for _, item := range ex.Items {
			e.enumExpr(item)
		}
	case *ast.TupleLit:
		for _, elem := range ex.Elems {
			e.enumExpr(elem)
		}
	case *ast.IndexExpr:
		e.enumExpr(ex.Left)
		e.enumExpr(ex.Index)
	case *ast.PipeExpr:
		origRight := ex.Right
		e.add(
			fmt.Sprintf("remove pipe at %s", ex.Pos()),
			ex.Pos(), PipeRemove,
			func() { ex.Right = nil },
			func() { ex.Right = origRight },
		)
		e.enumExpr(ex.Left)
		e.enumExpr(ex.Right)
	case *ast.MapLit:
		for _, v := range ex.Vals {
			e.enumExpr(v)
		}
	case *ast.UpdateExpr:
		e.enumExpr(ex.Base)
		for _, f := range ex.Fields {
			e.enumExpr(f.Value)
		}
	case *ast.BlockExpr:
		for _, stmt := range ex.Stmts {
			e.enumStmt(stmt)
		}
	case *ast.MatchExpr:
		e.enumExpr(ex.Subject)
		for i, arm := range ex.Arms {
			if ex.Try != nil && i != 0 {
				// The Err arm of a `?` is the one the desugar pass wrote; the Ok
				// arm holds the rest of the block, which is the program's.
				continue
			}
			e.enumPattern(arm.Pattern)
			if arm.Guard != nil {
				e.enumExpr(arm.Guard)
			}
			e.enumExpr(arm.Body)
		}
	}
}

// enumPattern mutates the values a pattern compares with, as those values are
// mutated anywhere else, and the length a list pattern asks for.
func (e *enumerator) enumPattern(p ast.Pattern) {
	switch p := p.(type) {
	case *ast.LiteralPattern:
		e.enumExpr(p.Value)
	case *ast.RangePattern:
		e.enumExpr(p.Low)
		e.enumExpr(p.High)
	case *ast.ConstructorPattern:
		for _, a := range p.Args {
			e.enumPattern(a)
		}
	case *ast.TuplePattern:
		for _, el := range p.Elems {
			e.enumPattern(el)
		}
	case *ast.ListPattern:
		e.enumListLength(p)
		for _, el := range p.Elems {
			e.enumPattern(el)
		}
	}
}

// enumListLength makes a list pattern of an exact length match longer lists
// too, and one that throws its rest away match that length only. A rest bound
// to a name is left alone: the arm reads it, so without it the mutant would not
// build.
func (e *enumerator) enumListLength(p *ast.ListPattern) {
	n := len(p.Elems)
	var desc string
	var mutated ast.Pattern
	switch p.Rest.(type) {
	case nil:
		desc = fmt.Sprintf("let list pattern of %d match longer lists at %s", n, p.Pos())
		mutated = &ast.WildcardPattern{Token: p.Token}
	case *ast.WildcardPattern:
		desc = fmt.Sprintf("let list pattern of %d or more match %d only at %s", n, n, p.Pos())
	default:
		return
	}
	orig := p.Rest
	e.add(desc, p.Pos(), ListLengthSwap,
		func() { p.Rest = mutated },
		func() { p.Rest = orig },
	)
	e.mutants[len(e.mutants)-1].List = p
}

var arithmeticSwaps = map[token.TokenType]token.TokenType{
	token.PLUS:  token.MINUS,
	token.MINUS: token.PLUS,
	token.STAR:  token.SLASH,
	token.SLASH: token.STAR,
}

var comparisonSwaps = map[token.TokenType]token.TokenType{
	token.EQ:  token.NEQ,
	token.NEQ: token.EQ,
	token.LT:  token.LTE,
	token.LTE: token.LT,
	token.GT:  token.GTE,
	token.GTE: token.GT,
}

var logicalSwaps = map[token.TokenType]token.TokenType{
	token.AND: token.OR,
	token.OR:  token.AND,
}

func (e *enumerator) enumBinary(ex *ast.BinaryExpr) {
	origOp := ex.Op
	if swapped, ok := arithmeticSwaps[ex.Op]; ok {
		e.add(
			fmt.Sprintf("swap %s→%s at %s", ex.Op, swapped, ex.Pos()),
			ex.Pos(), ArithmeticSwap,
			func() { ex.Op = swapped },
			func() { ex.Op = origOp },
		)
	}
	if swapped, ok := comparisonSwaps[ex.Op]; ok {
		e.add(
			fmt.Sprintf("swap %s→%s at %s", ex.Op, swapped, ex.Pos()),
			ex.Pos(), ComparisonSwap,
			func() { ex.Op = swapped },
			func() { ex.Op = origOp },
		)
	}
	if swapped, ok := logicalSwaps[ex.Op]; ok {
		e.add(
			fmt.Sprintf("swap %s→%s at %s", ex.Op, swapped, ex.Pos()),
			ex.Pos(), LogicalSwap,
			func() { ex.Op = swapped },
			func() { ex.Op = origOp },
		)
	}
}

func (e *enumerator) enumUnary(ex *ast.UnaryExpr) {
	if ex.Op == token.MINUS || ex.Op == token.NOT {
		origOp := ex.Op
		origRight := ex.Right
		e.add(
			fmt.Sprintf("remove %s at %s", ex.Op, ex.Pos()),
			ex.Pos(), NegationRemoval,
			func() {
				// Mark for removal: set Op to ILLEGAL to signal identity
				ex.Op = token.ILLEGAL
			},
			func() {
				ex.Op = origOp
				ex.Right = origRight
			},
		)
	}
}
