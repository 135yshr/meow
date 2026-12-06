// Package ast defines the abstract syntax tree nodes for the Meow language.
// It contains expression, statement, and pattern node types produced by the
// parser.
//
// # Interfaces
//
// All AST nodes implement [Node]. The three main categories are:
//
//   - [Expr]    — nodes that produce a value
//   - [Stmt]    — nodes that perform an action
//   - [Pattern] — nodes used in peek (match) arms
//
// # Expressions
//
//   - [IntLit]      integer literal (42)
//   - [FloatLit]    floating-point literal (3.14)
//   - [StringLit]   string literal ("hello")
//   - [BoolLit]     boolean literal (yarn / hairball)
//   - [UnitLit]      nil literal (catnap)
//   - [Ident]       identifier
//   - [UnaryExpr]   unary operation (! -)
//   - [BinaryExpr]  binary operation (+ - * / % == != < > <= >= && ||)
//   - [CallExpr]    function call
//   - [LambdaExpr]  lambda expression (paw)
//   - [ListLit]     list literal ([1, 2, 3])
//   - [TupleLit]    tuple literal ((1, "a"))
//   - [IndexExpr]   index access (list[0])
//   - [PipeExpr]    pipe operation (|=|)
//   - [UpdateExpr]  record update ({ u | age: 21 })
//   - [TryExpr]     postfix ? that passes a failure on (f()?)
//   - [MatchExpr]   pattern match (peek)
//   - [BlockExpr]   braced block that is a value, as an arm of a peek
//
// # Statements
//
//   - [VarStmt]     variable declaration (nyan x = ... or x = ...)
//   - [DestructStmt] tuple-taking binding (nyan (a, b) = ...)
//   - [FuncStmt]    function definition (meow f(x) { ... })
//   - [ReturnStmt]  return statement (the value a path ends in)
//   - [IfStmt]      conditional (sniff / scratch)
//   - [ExprStmt]    expression used as a statement
//
// # Patterns
//
//   - [LiteralPattern]   matches a specific value
//   - [RangePattern]     matches an inclusive range (1..10)
//   - [WildcardPattern]  matches any value (_)
//   - [TuplePattern]     takes a tuple apart ((a, b))
//
// # Tree Walking
//
// Callers can walk the tree by type-switching on [Expr], [Stmt], or [Pattern].
// The [Program] node is the root and holds a slice of top-level [Stmt] nodes.
package ast
