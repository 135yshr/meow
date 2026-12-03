package ast

// ContainsReturn reports whether a run of statements has a return in it, at any
// depth of `if` and loop. A function written inside is not looked into: its
// returns are its own.
func ContainsReturn(stmts []Stmt) bool {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ReturnStmt:
			return true
		case *IfStmt:
			if ContainsReturn(s.Body) || ContainsReturn(s.ElseBody) {
				return true
			}
		case *RangeStmt:
			if ContainsReturn(s.Body) {
				return true
			}
		case *WhileStmt:
			if ContainsReturn(s.Body) {
				return true
			}
		}
	}
	return false
}

// AlwaysReturns reports whether every path through a run of statements ends in
// a return: it has a return, or an `if` whose two branches both always return.
func AlwaysReturns(stmts []Stmt) bool {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ReturnStmt:
			return true
		case *IfStmt:
			if AlwaysReturns(s.Body) && AlwaysReturns(s.ElseBody) {
				return true
			}
		}
	}
	return false
}
