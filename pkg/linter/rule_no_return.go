package linter

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// NoReturnRule warns on every `bring` (Whisker: `return`), which is
// no longer wanted: a body is an expression, and the value a function gives is
// its last expression. An early exit is an if/else or a match that gives each
// path its own value. `meow fmt` and `whisker fmt` rewrite the ones that can
// be removed mechanically.
//
// A return that the parser filled in for a body that ends in an expression
// has no keyword and is not reported.
type NoReturnRule struct {
	// Dialect decides how the keyword is spelled; nil is meow.
	Dialect *dialect.Dialect
}

func (r *NoReturnRule) Name() string { return "no-return" }

func (r *NoReturnRule) Check(prog *ast.Program, report func(Diagnostic)) {
	word, ifElse, match := "bring", "sniff/scratch", "peek"
	if r.Dialect != nil && r.Dialect != dialect.Meow {
		word, ifElse, match = "return", "if/else", "match"
	}
	for node := range ast.Preorder(prog) {
		ret, ok := node.(*ast.ReturnStmt)
		if !ok || ret.Synthetic || ret.Token.Type != token.RETURN {
			continue
		}
		report(Diagnostic{
			Pos:      ret.Token.Pos,
			Severity: Warning,
			Rule:     r.Name(),
			Message: word + " is deprecated: make the value the last expression of the body" +
				" (for an early exit, give each path its value with " + ifElse + " or " + match + ")",
		})
	}
}
