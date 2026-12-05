// Package desugar rewrites the sugar of the shared AST into the forms the
// checker, the code generator and the interpreter know.
//
// The one piece of sugar is `x?`, the postfix that passes an Err on:
//
//	x?  =  match x { Ok(v) => v, Err(e) => return Err(e) }
//
// The parsers produce a TryExpr; this pass replaces it, wherever it stands, by
// that match (ast.MatchExpr with Try set, and the return in its Err arm marked
// synthetic, so that a rule about writing a return does not apply to it).
// Where there is no function to return from, at the top level of a program and
// in a test function, the Err arm calls the runtime helper that ends the
// program (or the test) with the error reported instead:
//
//	x?  =  match x { Ok(v) => v, Err(e) => __try_end(e) }
//
// The pass is idempotent: once it has run there is no TryExpr left to rewrite.
package desugar

import (
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/token"
)

// End names the runtime helper the Err arm of a `?` that has no function to
// return from calls (meowrt.TryEnd). It is no builtin a program can write: the
// checker, the code generator and the interpreter know a match made from a `?`
// by its Try mark, and end the program there themselves.
const End = "__try_end"

// Program rewrites every `?` in prog. d is the dialect the program is written
// in, which says what a test function is called; nil is meow.
func Program(prog *ast.Program, d *dialect.Dialect) {
	if prog == nil {
		return
	}
	if d == nil {
		d = dialect.Meow
	}
	r := &rewriter{dialect: d, memo: map[*ast.TryExpr]*ast.MatchExpr{}}
	for _, s := range prog.Stmts {
		r.stmt(s)
	}
}

type rewriter struct {
	dialect *dialect.Dialect
	// inFunc is true inside a function or lambda that has somewhere to return
	// to; a test function and the top level are not.
	inFunc bool
	n      int
	// memo keeps one replacement for each `?`: a match that is the value a
	// function returns is held twice, as an expression and as the statements
	// of its arms, and both hold the same node.
	memo map[*ast.TryExpr]*ast.MatchExpr
}

func (r *rewriter) isTest(name string) bool {
	p := r.dialect.Prefixes
	return strings.HasPrefix(name, p.Test) || strings.HasPrefix(name, p.Output)
}

func (r *rewriter) block(stmts []ast.Stmt) {
	for _, s := range stmts {
		r.stmt(s)
	}
}

func (r *rewriter) function(fn *ast.FuncStmt) {
	prev := r.inFunc
	r.inFunc = !r.isTest(fn.Name)
	for i := range fn.Requires {
		fn.Requires[i] = r.expr(fn.Requires[i])
	}
	for i := range fn.Ensures {
		fn.Ensures[i] = r.expr(fn.Ensures[i])
	}
	r.block(fn.Body)
	r.inFunc = prev
}

func (r *rewriter) stmt(s ast.Stmt) {
	switch s := s.(type) {
	case *ast.VarStmt:
		s.Value = r.expr(s.Value)
	case *ast.FuncStmt:
		r.function(s)
	case *ast.ReturnStmt:
		s.Value = r.expr(s.Value)
	case *ast.IfStmt:
		s.Condition = r.expr(s.Condition)
		r.block(s.Body)
		r.block(s.ElseBody)
	case *ast.ExprStmt:
		s.Expr = r.expr(s.Expr)
	case *ast.LearnStmt:
		for i := range s.Methods {
			r.function(&s.Methods[i])
		}
	}
}

func (r *rewriter) exprs(es []ast.Expr) {
	for i := range es {
		es[i] = r.expr(es[i])
	}
}

func (r *rewriter) expr(e ast.Expr) ast.Expr {
	switch n := e.(type) {
	case nil:
		return nil
	case *ast.TryExpr:
		if m, ok := r.memo[n]; ok {
			return m
		}
		n.X = r.expr(n.X)
		m := r.match(n)
		r.memo[n] = m
		return m
	case *ast.UnaryExpr:
		n.Right = r.expr(n.Right)
	case *ast.BinaryExpr:
		n.Left = r.expr(n.Left)
		n.Right = r.expr(n.Right)
	case *ast.CallExpr:
		n.Fn = r.expr(n.Fn)
		r.exprs(n.Args)
	case *ast.LambdaExpr:
		prev := r.inFunc
		r.inFunc = true
		n.Body = r.expr(n.Body)
		r.block(n.Block)
		r.inFunc = prev
	case *ast.ListLit:
		r.exprs(n.Items)
	case *ast.IndexExpr:
		n.Left = r.expr(n.Left)
		n.Index = r.expr(n.Index)
	case *ast.PipeExpr:
		n.Left = r.expr(n.Left)
		n.Right = r.expr(n.Right)
	case *ast.MatchExpr:
		n.Subject = r.expr(n.Subject)
		for i := range n.Arms {
			arm := &n.Arms[i]
			if n.Try == nil {
				r.pattern(arm.Pattern)
				arm.Guard = r.expr(arm.Guard)
				arm.Body = r.expr(arm.Body)
				r.block(arm.Tail)
			}
		}
	case *ast.BlockExpr:
		r.block(n.Stmts)
	case *ast.MapLit:
		r.exprs(n.Keys)
		r.exprs(n.Vals)
	case *ast.UpdateExpr:
		n.Base = r.expr(n.Base)
		for i := range n.Fields {
			n.Fields[i].Value = r.expr(n.Fields[i].Value)
		}
	case *ast.MemberExpr:
		n.Object = r.expr(n.Object)
	case *ast.IfStmt:
		r.stmt(n)
	}
	return e
}

func (r *rewriter) pattern(p ast.Pattern) {
	switch p := p.(type) {
	case *ast.LiteralPattern:
		p.Value = r.expr(p.Value)
	case *ast.RangePattern:
		p.Low = r.expr(p.Low)
		p.High = r.expr(p.High)
	case *ast.ConstructorPattern:
		for _, a := range p.Args {
			r.pattern(a)
		}
	}
}

func ident(pos token.Position, name string) token.Token {
	return token.Token{Type: token.IDENT, Literal: name, Pos: pos}
}

// match builds the match a `?` is.
func (r *rewriter) match(t *ast.TryExpr) *ast.MatchExpr {
	r.n++
	pos := t.Token.Pos
	v := fmt.Sprintf("__try_v%d", r.n)
	x := fmt.Sprintf("__try_e%d", r.n)
	use := func(name string) *ast.Ident { return &ast.Ident{Token: ident(pos, name), Name: name} }
	pat := func(ctor, bind string) ast.Pattern {
		return &ast.ConstructorPattern{
			Token: ident(pos, ctor),
			Name:  ctor,
			Args:  []ast.Pattern{&ast.BindPattern{Token: ident(pos, bind), Name: bind}},
		}
	}
	exit := !r.inFunc
	var errBody ast.Expr
	if exit {
		errBody = &ast.CallExpr{Token: t.Token, Fn: use(End), Args: []ast.Expr{use(x)}}
	} else {
		ret := &ast.ReturnStmt{
			Token:     t.Token,
			Synthetic: true,
			Value:     &ast.CallExpr{Token: t.Token, Fn: use(prelude.Err), Args: []ast.Expr{use(x)}},
		}
		errBody = &ast.BlockExpr{Token: t.Token, Stmts: []ast.Stmt{ret}}
	}
	return &ast.MatchExpr{
		Token:   t.Token,
		Subject: t.X,
		Try:     &ast.TryOrigin{Token: t.Token, Exit: exit},
		Arms: []ast.MatchArm{
			{Pattern: pat(prelude.Ok, v), Body: use(v)},
			{Pattern: pat(prelude.Err, x), Body: errBody},
		},
	}
}
