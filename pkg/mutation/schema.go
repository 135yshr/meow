package mutation

import "github.com/135yshr/meow/pkg/ast"

// MutationEntry maps a mutant ID to the alternative expression to generate.
type MutationEntry struct {
	ID   MutantID
	Expr ast.Expr
}

// BuildSchema creates a mapping from original AST expressions to their mutation entries.
// This is used by codegen to embed all mutations in a single binary.
func BuildSchema(prog *ast.Program, mutants []Mutant) map[ast.Expr][]MutationEntry {
	schema := make(map[ast.Expr][]MutationEntry)

	for _, m := range mutants {
		// Apply the mutation temporarily to capture the mutated state
		m.Apply()

		// Find the affected expression and record it
		entry := MutationEntry{ID: m.ID}

		switch m.Kind {
		case ArithmeticSwap, ComparisonSwap, LogicalSwap:
			// For binary operator swaps, the mutant's Apply changes the Op field.
			// We need to find the binary expression and record the swapped version.
			walkExprs(prog, func(expr ast.Expr) {
				if be, ok := expr.(*ast.BinaryExpr); ok {
					if be.Pos() == m.Pos {
						// Clone the current (mutated) state
						entry.Expr = &ast.BinaryExpr{
							Token: be.Token,
							Op:    be.Op,
							Left:  be.Left,
							Right: be.Right,
						}
						schema[be] = append(schema[be], entry)
					}
				}
			})

		case BoolFlip:
			walkExprs(prog, func(expr ast.Expr) {
				if bl, ok := expr.(*ast.BoolLit); ok {
					if bl.Pos() == m.Pos {
						entry.Expr = &ast.BoolLit{Token: bl.Token, Value: bl.Value}
						schema[bl] = append(schema[bl], entry)
					}
				}
			})

		case IntBoundary:
			walkExprs(prog, func(expr ast.Expr) {
				if il, ok := expr.(*ast.IntLit); ok {
					if il.Pos() == m.Pos {
						entry.Expr = &ast.IntLit{Token: il.Token, Value: il.Value}
						schema[il] = append(schema[il], entry)
					}
				}
				if ul, ok := expr.(*ast.UIntLit); ok {
					if ul.Pos() == m.Pos {
						entry.Expr = &ast.UIntLit{Token: ul.Token, Value: ul.Value}
						schema[ul] = append(schema[ul], entry)
					}
				}
			})

		case StringEmpty:
			walkExprs(prog, func(expr ast.Expr) {
				if sl, ok := expr.(*ast.StringLit); ok {
					if sl.Pos() == m.Pos {
						entry.Expr = &ast.StringLit{Token: sl.Token, Value: sl.Value}
						schema[sl] = append(schema[sl], entry)
					}
				}
			})

		case NegationRemoval:
			// After Apply, Op is ILLEGAL. Record Right as the mutation result.
			walkExprs(prog, func(expr ast.Expr) {
				if ue, ok := expr.(*ast.UnaryExpr); ok {
					if ue.Pos() == m.Pos {
						entry.Expr = ue.Right
						schema[ue] = append(schema[ue], entry)
					}
				}
			})

		case PipeRemove:
			// After Apply, Right is nil. Record Left as the mutation result.
			walkExprs(prog, func(expr ast.Expr) {
				if pe, ok := expr.(*ast.PipeExpr); ok {
					if pe.Pos() == m.Pos {
						entry.Expr = pe.Left
						schema[pe] = append(schema[pe], entry)
					}
				}
			})

		case ConditionNegate:
			// Undo to capture original condition pointer as schema key,
			// then Apply to capture the negated condition as entry.Expr.
			m.Undo()
			walkStmts(prog, func(stmt ast.Stmt) {
				if ifStmt, ok := stmt.(*ast.IfStmt); ok && ifStmt.Pos() == m.Pos {
					key := ifStmt.Condition
					m.Apply()
					entry.Expr = ifStmt.Condition
					schema[key] = append(schema[key], entry)
				}
			})

		case ReturnNil:
			// Undo to capture original value pointer as schema key,
			// then Apply to capture the nil literal as entry.Expr.
			m.Undo()
			walkStmts(prog, func(stmt ast.Stmt) {
				if retStmt, ok := stmt.(*ast.ReturnStmt); ok && retStmt.Pos() == m.Pos && retStmt.Value != nil {
					key := retStmt.Value
					m.Apply()
					entry.Expr = &ast.UnitLit{Token: retStmt.Token}
					schema[key] = append(schema[key], entry)
				}
			})
		}

		m.Undo()
	}

	return schema
}

// walkStmts walks all statements in the program, calling fn for each.
func walkStmts(prog *ast.Program, fn func(ast.Stmt)) {
	for _, stmt := range prog.Stmts {
		walkStmtTree(stmt, fn)
	}
}

func walkStmtTree(stmt ast.Stmt, fn func(ast.Stmt)) {
	fn(stmt)
	switch s := stmt.(type) {
	case *ast.FuncStmt:
		for _, body := range s.Body {
			walkStmtTree(body, fn)
		}
	case *ast.IfStmt:
		for _, body := range s.Body {
			walkStmtTree(body, fn)
		}
		for _, body := range s.ElseBody {
			walkStmtTree(body, fn)
		}
	case *ast.VarStmt:
		walkExprStmts(s.Value, fn)
	case *ast.DestructStmt:
		walkExprStmts(s.Value, fn)
	case *ast.ExprStmt:
		walkExprStmts(s.Expr, fn)
	case *ast.ReturnStmt:
		walkExprStmts(s.Value, fn)
	}
}

// walkExprStmts finds statements nested inside an expression — currently only
// the body of a block lambda — so that statement mutations reach them.
func walkExprStmts(expr ast.Expr, fn func(ast.Stmt)) {
	walkExprTree(expr, func(e ast.Expr) {
		switch n := e.(type) {
		case *ast.LambdaExpr:
			for _, stmt := range n.Block {
				walkStmtTree(stmt, fn)
			}
		case *ast.BlockExpr:
			for _, stmt := range n.Stmts {
				walkStmtTree(stmt, fn)
			}
		}
	})
}

// walkExprs walks all expressions in the program, calling fn for each.
func walkExprs(prog *ast.Program, fn func(ast.Expr)) {
	for _, stmt := range prog.Stmts {
		walkStmtExprs(stmt, fn)
	}
}

func walkStmtExprs(stmt ast.Stmt, fn func(ast.Expr)) {
	switch s := stmt.(type) {
	case *ast.FuncStmt:
		for _, body := range s.Body {
			walkStmtExprs(body, fn)
		}
	case *ast.IfStmt:
		walkExprTree(s.Condition, fn)
		for _, body := range s.Body {
			walkStmtExprs(body, fn)
		}
		for _, body := range s.ElseBody {
			walkStmtExprs(body, fn)
		}
	case *ast.ReturnStmt:
		if s.Value != nil {
			walkExprTree(s.Value, fn)
		}
	case *ast.VarStmt:
		walkExprTree(s.Value, fn)
	case *ast.DestructStmt:
		walkExprTree(s.Value, fn)
	case *ast.ExprStmt:
		walkExprTree(s.Expr, fn)
	}
}

func walkExprTree(expr ast.Expr, fn func(ast.Expr)) {
	if expr == nil {
		return
	}
	fn(expr)
	switch e := expr.(type) {
	case *ast.BinaryExpr:
		walkExprTree(e.Left, fn)
		walkExprTree(e.Right, fn)
	case *ast.UnaryExpr:
		walkExprTree(e.Right, fn)
	case *ast.CallExpr:
		walkExprTree(e.Fn, fn)
		for _, arg := range e.Args {
			walkExprTree(arg, fn)
		}
	case *ast.LambdaExpr:
		if e.Body != nil {
			walkExprTree(e.Body, fn)
		}
		// A block-bodied lambda holds its expressions in statements. The
		// enumerator descends into them and assigns mutant IDs, so the schema
		// walker has to reach them too — otherwise those mutants are never
		// applied and are reported as spuriously surviving.
		for _, stmt := range e.Block {
			walkStmtExprs(stmt, fn)
		}
	case *ast.ListLit:
		for _, item := range e.Items {
			walkExprTree(item, fn)
		}
	case *ast.TupleLit:
		for _, elem := range e.Elems {
			walkExprTree(elem, fn)
		}
	case *ast.IndexExpr:
		walkExprTree(e.Left, fn)
		walkExprTree(e.Index, fn)
	case *ast.PipeExpr:
		walkExprTree(e.Left, fn)
		walkExprTree(e.Right, fn)
	case *ast.MapLit:
		for _, v := range e.Vals {
			walkExprTree(v, fn)
		}
	case *ast.UpdateExpr:
		walkExprTree(e.Base, fn)
		for _, f := range e.Fields {
			walkExprTree(f.Value, fn)
		}
	case *ast.BlockExpr:
		for _, stmt := range e.Stmts {
			walkStmtExprs(stmt, fn)
		}
	case *ast.MatchExpr:
		walkExprTree(e.Subject, fn)
		for i, arm := range e.Arms {
			if e.Try != nil && i != 0 {
				continue
			}
			walkPatternExprs(arm.Pattern, fn)
			if arm.Guard != nil {
				walkExprTree(arm.Guard, fn)
			}
			walkExprTree(arm.Body, fn)
		}
	}
}

// walkPatternExprs walks the values a pattern compares with, which the
// enumerator mutates as it does any other expression.
func walkPatternExprs(p ast.Pattern, fn func(ast.Expr)) {
	switch p := p.(type) {
	case *ast.LiteralPattern:
		walkExprTree(p.Value, fn)
	case *ast.RangePattern:
		walkExprTree(p.Low, fn)
		walkExprTree(p.High, fn)
	case *ast.ConstructorPattern:
		for _, a := range p.Args {
			walkPatternExprs(a, fn)
		}
	case *ast.TuplePattern:
		for _, el := range p.Elems {
			walkPatternExprs(el, fn)
		}
	case *ast.ListPattern:
		for _, el := range p.Elems {
			walkPatternExprs(el, fn)
		}
	}
}

// BuildListSchema maps each list pattern a ListLengthSwap changes to the
// mutants that change it. The generated code tests the pattern's length with or
// without a rest depending on the running mutant, which works wherever the
// peek is generated, a peek a function returns included.
func BuildListSchema(mutants []Mutant) map[*ast.ListPattern][]MutantID {
	schema := make(map[*ast.ListPattern][]MutantID)
	for _, m := range mutants {
		if m.Kind == ListLengthSwap && m.List != nil {
			schema[m.List] = append(schema[m.List], m.ID)
		}
	}
	return schema
}
