package formatter

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
)

// dropReturns removes the `return` (meow: `bring`) that can go without
// changing what the program does and without writing any code twice. A body is
// an expression and its last expression is its value, so in a function that
// declares a result type, and in a lambda whose returns all give a value:
//
//   - a `return e` that ends the body becomes `e`;
//   - an if/else, or a match, that ends the body and gives its value with
//     `return` in each branch (an else-if chain, or a match arm written as a
//     block, included) gives it without;
//   - an early exit, `if c { return a }` with the rest of the block after it,
//     becomes `if c { a } else { rest }`, when the rest is itself written in
//     one of these forms. It may stand in any block whose closing brace can be
//     found: the body, a branch of an if, a match arm, a lambda. An else-if
//     chain is one exit: `if a { return 1 } else if b { return 2 }` and the
//     rest becomes `if a { 1 } else if b { 2 } else { rest }`.
//
// In a function with no result type, or one that gives none (`unit`), and in a
// lambda whose returns are all bare, nothing is returned whatever the body ends
// with, so:
//
//   - a bare `return` that ends a block goes, as one that ends a branch of an
//     if or a match arm does;
//   - an early exit, `if c { a; return }` and the rest, becomes
//     `if c { a } else { rest }`, as above;
//   - a `return x` (in a function with no result type only) loses its keyword:
//     x is still evaluated, and its value was thrown away.
//
// A function or lambda is rewritten whole or not at all, on its own: one return
// that cannot be removed, such as one inside a binding, one whose removal would
// copy the rest of a block into more than one branch, or, in a lambda, a mix of
// bare returns and returns with a value, leaves that function or lambda as
// written. A lambda inside it is planned by itself. A contract does not matter.
func dropReturns(m *migration, prog *ast.Program) {
	u := &unreturn{m: m}
	var visit func(n ast.Node)
	visit = func(n ast.Node) {
		switch n := n.(type) {
		case nil:
			return
		case *ast.FuncStmt:
			if len(n.Body) > 0 {
				u.function(n)
			}
			for _, s := range n.Body {
				visit(s)
			}
			for _, c := range n.Requires {
				visit(c)
			}
			for _, c := range n.Ensures {
				visit(c)
			}
			return
		case *ast.LambdaExpr:
			u.lambda(n)
		}
		for _, c := range children(n) {
			visit(c)
		}
	}
	visit(prog)
}

type unreturn struct {
	m *migration
}

// mode is what a block's last expression is wanted for.
type mode struct {
	// unit is true when the block gives no value: what it ends with is thrown
	// away.
	unit bool
	// values is true, in unit mode, when a `return x` may lose its keyword.
	// It only touches programs the checker already refuses: a function with no
	// result type may not return a value.
	values bool
	// strict is true for a lambda whose returns branch: a path that ends in
	// anything but a return, whose type is not known, is not rewritten.
	strict bool
}

// edits are the changes that make one function's returns go: tokens to delete,
// and tokens to put after or before the one at an index.
type edits struct {
	del    []int
	after  []edit
	before []edit
}

type edit struct {
	at   int
	toks []token.Token
}

func (e *edits) add(o edits) {
	e.del = append(e.del, o.del...)
	e.after = append(e.after, o.after...)
	e.before = append(e.before, o.before...)
}

func (u *unreturn) function(f *ast.FuncStmt) {
	md := mode{}
	switch {
	case f.ReturnType == nil:
		md = mode{unit: true, values: true}
	case givesNoValue(f.ReturnType):
		md = mode{unit: true}
	}
	if !u.hasReturnIn(f.Body) {
		return
	}
	open, end := u.braces(f.Token)
	if end < 0 || !u.contractsBefore(f, open) {
		return
	}
	if e, ok := u.block(f.Body, end, md); ok {
		u.commit(e)
	}
}

// lambda plans a lambda written as a block. It declares no result type, so
// the values of its returns may be of different types, and the branches of an
// if must agree: a lambda is rewritten only when no types can come apart.
//
//   - Its only return is the one that ends the block: the keyword goes.
//   - Its returns all give a literal of one kind (all strings, all ints, all
//     floats, all bools), and every path ends in one of them: they branch
//     as a function with a result does.
//
// A lambda with a bare return, or with both kinds, is left as written.
func (u *unreturn) lambda(l *ast.LambdaExpr) {
	if l.Block == nil {
		return
	}
	rets := u.returnsIn(l.Block)
	if len(rets) == 0 {
		return
	}
	md := mode{strict: true}
	last, endsInReturn := l.Block[len(l.Block)-1].(*ast.ReturnStmt)
	if len(rets) == 1 && endsInReturn && last == rets[0] && last.Value != nil {
		// No branching: nothing to agree.
		md.strict = false
	} else if !sameLiteralKind(rets) {
		return
	}
	_, end := u.braces(l.Token)
	if end < 0 {
		return
	}
	if e, ok := u.block(l.Block, end, md); ok {
		u.commit(e)
	}
}

// sameLiteralKind is true when every return gives a literal, all of one kind.
func sameLiteralKind(rets []*ast.ReturnStmt) bool {
	kind := ""
	for _, r := range rets {
		k := ""
		switch r.Value.(type) {
		case *ast.IntLit:
			k = "int"
		case *ast.FloatLit:
			k = "float"
		case *ast.StringLit:
			k = "string"
		case *ast.BoolLit:
			k = "bool"
		default:
			return false
		}
		if kind != "" && k != kind {
			return false
		}
		kind = k
	}
	return kind != ""
}

// givesNoValue is true for the result types of a function that has no value to
// give: `unit`.
func givesNoValue(t ast.TypeExpr) bool {
	bt, ok := t.(*ast.BasicType)
	return ok && bt.Name == "unit"
}

func (u *unreturn) commit(e edits) {
	for _, i := range e.del {
		u.m.replaces[i] = []token.Token{}
	}
	for _, a := range e.after {
		u.m.after[a.at] = append(u.m.after[a.at], a.toks...)
	}
	for _, b := range e.before {
		u.m.inserts[b.at] = append(u.m.inserts[b.at], b.toks...)
	}
}

// returnToken is the index of the keyword of a return the program wrote; a
// return that the parser supplied for a body that ends in an expression has
// none.
func (u *unreturn) returnToken(r *ast.ReturnStmt) (int, bool) {
	if r.Token.Type != token.RETURN {
		return 0, false
	}
	i, ok := u.m.at[pos(r.Token.Pos)]
	if !ok || u.m.toks[i].Type != token.RETURN {
		return 0, false
	}
	return i, true
}

// braces are the indexes of the brace that opens the block that follows the
// token (the keyword of a function, a lambda or an if) and of the one that
// closes it; end is -1 when they cannot be found. Brackets and parentheses
// before the block are the signature's or the condition's own.
func (u *unreturn) braces(tok token.Token) (open, end int) {
	toks := u.m.toks
	i, ok := u.m.at[pos(tok.Pos)]
	if !ok {
		return -1, -1
	}
	parens, brackets := 0, 0
	for ; i < len(toks); i++ {
		switch toks[i].Type {
		case token.LPAREN:
			parens++
		case token.RPAREN:
			parens--
		case token.LBRACKET:
			brackets++
		case token.RBRACKET:
			brackets--
		case token.LBRACE:
			if parens == 0 && brackets == 0 {
				return i, matching(toks, i)
			}
		case token.EOF:
			return -1, -1
		}
	}
	return -1, -1
}

// contractsBefore is true when nothing a function's contract holds is written
// at or after the brace of its body: the brace found is then the body's, and
// not one in a contract.
func (u *unreturn) contractsBefore(f *ast.FuncStmt, open int) bool {
	at := u.m.toks[open].Pos
	for _, list := range [][]ast.Expr{f.Requires, f.Ensures} {
		for _, c := range list {
			if !allBefore(c, at) {
				return false
			}
		}
	}
	return true
}

func allBefore(n ast.Node, p token.Position) bool {
	if n == nil {
		return true
	}
	if q := n.Pos(); q.Line > p.Line || (q.Line == p.Line && q.Column >= p.Column) {
		return false
	}
	for _, c := range children(n) {
		if !allBefore(c, p) {
			return false
		}
	}
	return true
}

// returnsIn collects the returns the program wrote that leave the function or
// lambda around the statements. A lambda and a nested function have returns of
// their own.
func (u *unreturn) returnsIn(stmts []ast.Stmt) []*ast.ReturnStmt {
	var out []*ast.ReturnStmt
	for _, s := range stmts {
		collectReturns(s, &out)
	}
	return out
}

func collectReturns(n ast.Node, out *[]*ast.ReturnStmt) {
	switch n := n.(type) {
	case nil:
		return
	case *ast.ReturnStmt:
		if n.Token.Type == token.RETURN {
			*out = append(*out, n)
		}
	case *ast.LambdaExpr, *ast.FuncStmt:
		return
	}
	for _, c := range children(n) {
		collectReturns(c, out)
	}
}

// hasReturn reports whether a node holds a return the program wrote that
// leaves the function around it.
func (u *unreturn) hasReturn(n ast.Node) bool {
	var out []*ast.ReturnStmt
	collectReturns(n, &out)
	return len(out) > 0
}

func (u *unreturn) hasReturnIn(stmts []ast.Stmt) bool {
	return len(u.returnsIn(stmts)) > 0
}

// block plans the removal of every return in a block whose value is wanted
// (or, in unit mode, whose end is where the function ends). It fails when a
// return would stay, or when a path would not end in a value. end is the brace
// that closes the block, or -1 when that is not known, where an early exit may
// not be turned into an else.
func (u *unreturn) block(stmts []ast.Stmt, end int, md mode) (edits, bool) {
	var e edits
	if len(stmts) == 0 {
		return e, md.unit
	}
	last := len(stmts) - 1
	for i, s := range stmts[:last] {
		if !u.hasReturn(s) {
			continue
		}
		ifs, isIf := s.(*ast.IfStmt)
		if !isIf || end < 0 {
			return e, false
		}
		chain, ok := u.exitChain(ifs, md)
		if !ok {
			return e, false
		}
		for _, c := range chain {
			be, bok := u.block(c.Body, u.ifEnd(c), md)
			if !bok {
				return e, false
			}
			e.add(be)
		}
		re, ok := u.block(stmts[i+1:], end, md)
		if !ok {
			return e, false
		}
		e.add(re)
		elseWord, ok := u.m.d.Spelling(token.ELSE)
		if !ok {
			return e, false
		}
		closeAt := u.ifEnd(chain[len(chain)-1])
		at := u.m.toks[closeAt].Pos
		e.after = append(e.after, edit{closeAt, []token.Token{
			{Type: token.ELSE, Literal: elseWord, Pos: at},
			{Type: token.LBRACE, Literal: "{", Pos: at},
		}})
		closing := []token.Token{{Type: token.RBRACE, Literal: "}", Pos: at}}
		if u.m.toks[end-1].Type == token.NEWLINE {
			// The block's own brace is on a line of its own: so is this one.
			closing = append(closing, token.Token{Type: token.NEWLINE, Literal: "\n", Pos: at})
		}
		e.before = append(e.before, edit{end, closing})
		return e, true
	}
	te, ok := u.tail(stmts[last], md)
	e.add(te)
	return e, ok
}

// exitChain is the ifs that an early exit is made of: an if that exits, and the
// else-if after it, and so on to one that has no else. Every branch must exit,
// so that what follows the chain is reached by none of them.
func (u *unreturn) exitChain(first *ast.IfStmt, md mode) ([]*ast.IfStmt, bool) {
	var chain []*ast.IfStmt
	for cur := first; ; {
		if u.hasReturn(cur.Condition) || !u.exits(cur.Body, md) || u.ifEnd(cur) < 0 {
			return nil, false
		}
		chain = append(chain, cur)
		if len(cur.ElseBody) == 0 {
			return chain, true
		}
		next, ok := u.elseIf(cur)
		if !ok {
			return nil, false
		}
		cur = next
	}
}

// elseIf is the if that an else-if is: the else of s is that one if, written
// `else if`.
func (u *unreturn) elseIf(s *ast.IfStmt) (*ast.IfStmt, bool) {
	if len(s.ElseBody) != 1 {
		return nil, false
	}
	var inner *ast.IfStmt
	switch x := s.ElseBody[0].(type) {
	case *ast.IfStmt:
		inner = x
	case *ast.ExprStmt:
		inner, _ = x.Expr.(*ast.IfStmt)
	}
	if inner == nil {
		return nil, false
	}
	i, ok := u.m.at[pos(inner.Token.Pos)]
	if !ok || i == 0 || u.m.toks[i].Type != token.IF || u.m.toks[i-1].Type != token.ELSE {
		return nil, false
	}
	return inner, true
}

// ifEnd is the index of the brace that closes the body of an if, or -1. The
// brace found is the body's only if the condition ends before it: a match or a
// map literal in the condition has braces of its own.
func (u *unreturn) ifEnd(s *ast.IfStmt) int {
	i, ok := u.m.at[pos(s.Token.Pos)]
	if !ok || u.m.toks[i].Type != token.IF {
		return -1
	}
	open, end := u.braces(s.Token)
	if end < 0 || !allBefore(s.Condition, u.m.toks[open].Pos) {
		return -1
	}
	return end
}

// elseEnd is the index of the brace that closes the else of an if written as a
// block, or -1: there is none, or it is an else-if, which has no braces of its
// own around it.
func (u *unreturn) elseEnd(s *ast.IfStmt) int {
	toks := u.m.toks
	j := u.ifEnd(s)
	if j < 0 {
		return -1
	}
	j = u.skipTrivia(j + 1)
	if j >= len(toks) || toks[j].Type != token.ELSE {
		return -1
	}
	j = u.skipTrivia(j + 1)
	if j >= len(toks) || toks[j].Type != token.LBRACE {
		return -1
	}
	return matching(toks, j)
}

// skipTrivia is the index of the first token from i that is not a line break or
// a comment.
func (u *unreturn) skipTrivia(i int) int {
	for i < len(u.m.toks) && (u.m.toks[i].Type == token.NEWLINE || u.m.toks[i].Type == token.COMMENT) {
		i++
	}
	return i
}

// blockEnd is the index of the brace that closes a block written as an
// expression, a match arm, or -1.
func (u *unreturn) blockEnd(b *ast.BlockExpr) int {
	i, ok := u.m.at[pos(b.Token.Pos)]
	if !ok || u.m.toks[i].Type != token.LBRACE {
		return -1
	}
	return matching(u.m.toks, i)
}

// leaves reports whether a return the program wrote can go in a block that
// ends in it: in a mode that wants a value it has one; in unit mode it has none,
// or it is one whose value is thrown away.
func (u *unreturn) leaves(r *ast.ReturnStmt, md mode) bool {
	if _, written := u.returnToken(r); !written || u.hasReturn(r.Value) {
		return false
	}
	if !md.unit {
		return r.Value != nil
	}
	return r.Value == nil || md.values
}

// exits reports whether every path through a block ends in a return the
// program wrote, that can go.
func (u *unreturn) exits(stmts []ast.Stmt, md mode) bool {
	if len(stmts) == 0 {
		return false
	}
	switch s := stmts[len(stmts)-1].(type) {
	case *ast.ReturnStmt:
		return u.leaves(s, md)
	case *ast.IfStmt:
		return u.exitsIf(s, md)
	case *ast.ExprStmt:
		if ife, ok := s.Expr.(*ast.IfStmt); ok {
			return u.exitsIf(ife, md)
		}
	}
	return false
}

func (u *unreturn) exitsIf(s *ast.IfStmt, md mode) bool {
	return len(s.ElseBody) > 0 && u.exits(s.Body, md) && u.exits(s.ElseBody, md)
}

// tail plans the last statement of a block whose value is wanted.
func (u *unreturn) tail(s ast.Stmt, md mode) (edits, bool) {
	var e edits
	switch s := s.(type) {
	case *ast.ReturnStmt:
		i, written := u.returnToken(s)
		if !written {
			// The parser's own: the body already ends in a value. A match
			// it holds has arms to read.
			if m, ok := s.Value.(*ast.MatchExpr); ok {
				return u.match(m, md)
			}
			return e, !md.strict && !u.hasReturn(s.Value)
		}
		if !u.leaves(s, md) {
			return e, false
		}
		e.del = append(e.del, i)
		if s.Value == nil && i+1 < len(u.m.toks) && u.m.toks[i+1].Type == token.NEWLINE {
			e.del = append(e.del, i+1)
		}
		return e, true
	case *ast.IfStmt:
		return u.ifTail(s, md)
	case *ast.ExprStmt:
		switch x := s.Expr.(type) {
		case *ast.IfStmt:
			return u.ifTail(x, md)
		case *ast.MatchExpr:
			return u.match(x, md)
		}
		return e, !md.strict && !u.hasReturn(s)
	}
	// Anything else gives no value, which only a block that wants none can do.
	return e, md.unit && !u.hasReturn(s)
}

func (u *unreturn) ifTail(s *ast.IfStmt, md mode) (edits, bool) {
	var e edits
	if u.hasReturn(s.Condition) {
		return e, false
	}
	if len(s.ElseBody) == 0 {
		if md.unit {
			return u.block(s.Body, u.ifEnd(s), md)
		}
		// A strict lambda needs every path to end in one of its returns, and
		// the path that skips this if ends in none.
		return e, !md.strict && !u.hasReturnIn(s.Body)
	}
	be, ok := u.block(s.Body, u.ifEnd(s), md)
	if !ok {
		return e, false
	}
	ee, ok := u.block(s.ElseBody, u.elseEnd(s), md)
	if !ok {
		return e, false
	}
	e.add(be)
	e.add(ee)
	return e, true
}

func (u *unreturn) match(m *ast.MatchExpr, md mode) (edits, bool) {
	var e edits
	if u.hasReturn(m.Subject) {
		return e, false
	}
	for _, arm := range m.Arms {
		if u.hasReturn(arm.Guard) {
			return e, false
		}
		blk, ok := arm.Body.(*ast.BlockExpr)
		if !ok {
			if md.strict || u.hasReturn(arm.Body) {
				return e, false
			}
			continue
		}
		ae, ok := u.block(blk.Stmts, u.blockEnd(blk), md)
		if !ok {
			return e, false
		}
		e.add(ae)
	}
	return e, true
}
