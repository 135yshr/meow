package ast

// ContainsReturn reports whether a run of statements has a return in it, at any
// depth of `if`. A function written inside is not looked into: its
// returns are its own.
//
// No program writes a return any more (bring / return were removed), but the
// parsers still make one in two places, so this is not dead:
//   - ImplicitReturn and the desugaring end each path in a ReturnStmt, so the
//     verifier and the Lean export tell an `if` that returns (the end of its
//     path) from one that only binds and is read for what it divides by;
//   - `meow fmt` reads an old source that still has the retired word, and
//     ValueBlock, ReturnOfIf and TailMatch leave an `if` or a match with a
//     written return in it as it is, for the formatter to migrate.
func ContainsReturn(stmts []Stmt) bool {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ReturnStmt:
			return true
		case *IfStmt:
			if ContainsReturn(s.Body) || ContainsReturn(s.ElseBody) {
				return true
			}
		}
	}
	return false
}
