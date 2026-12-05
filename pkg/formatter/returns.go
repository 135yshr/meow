package formatter

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
)

// dropReturns removes the `return` (meow: `bring`) that can go without
// changing what the program does. A body is an expression and its last
// expression is its value, so in a function that declares a result type:
//
//   - a `return e` that ends the body becomes `e`;
//   - an if/else, or a match, that ends the body and gives its value with
//     `return` in each branch (an else-if chain, or a match arm written as a
//     block, included) gives it without;
//   - an early exit, `if c { return a }` directly in the body with the rest of
//     the body after it, becomes `if c { a } else { rest }`, when the rest is
//     itself written in one of these forms.
//
// In a function with no result type, or one that gives none (`unit`, `error`),
// a bare `return` that ends the body is dropped.
//
// A function is rewritten whole or not at all: one return that cannot be
// removed, such as one inside a binding or in a branch that is not the last,
// leaves the function as written. So does a function with a contract. A
// return in a lambda or a handler belongs to that lambda and is not touched.
func dropReturns(m *migration, prog *ast.Program) {
	u := &unreturn{m: m}
	for node := range ast.Preorder(prog) {
		f, ok := node.(*ast.FuncStmt)
		if !ok || len(f.Body) == 0 || len(f.Requires) > 0 || len(f.Ensures) > 0 {
			continue
		}
		u.function(f)
	}
}

type unreturn struct {
	m *migration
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
	if f.ReturnType == nil || givesNoValue(f.ReturnType) {
		// Only a bare return that ends the body: the function gives nothing
		// either way.
		if len(f.Body) < 2 {
			return
		}
		ret, ok := f.Body[len(f.Body)-1].(*ast.ReturnStmt)
		if !ok || ret.Token.Type != token.RETURN || ret.Value != nil {
			return
		}
		if i, ok := u.returnToken(ret); ok {
			e := edits{del: []int{i}}
			if i+1 < len(u.m.toks) && u.m.toks[i+1].Type == token.NEWLINE {
				e.del = append(e.del, i+1)
			}
			u.commit(e)
		}
		return
	}
	end := u.bodyEnd(f)
	if end < 0 {
		return
	}
	if e, ok := u.body(f.Body, true, end); ok {
		u.commit(e)
	}
}

// givesNoValue is true for the result types of a function that has no value to
// give: `unit`, and `error` alone.
func givesNoValue(t ast.TypeExpr) bool {
	bt, ok := t.(*ast.BasicType)
	return ok && (bt.Name == "furball" || bt.Name == "unit")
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

// bodyEnd is the index of the brace that closes a function's body, or -1.
func (u *unreturn) bodyEnd(f *ast.FuncStmt) int {
	toks := u.m.toks
	i, ok := u.m.at[pos(f.Token.Pos)]
	if !ok {
		return -1
	}
	parens, brackets, open := 0, 0, -1
	for ; i < len(toks) && open < 0; i++ {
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
				open = i
			}
		case token.EOF:
			return -1
		}
	}
	if open < 0 {
		return -1
	}
	depth := 0
	for j := open; j < len(toks); j++ {
		switch toks[j].Type {
		case token.LBRACE:
			depth++
		case token.RBRACE:
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

// hasReturn reports whether a node holds a return the program wrote that
// leaves the function around it. A lambda, a handler and a nested function
// have returns of their own.
func (u *unreturn) hasReturn(n ast.Node) bool {
	switch n := n.(type) {
	case nil:
		return false
	case *ast.ReturnStmt:
		if n.Token.Type == token.RETURN {
			return true
		}
		return u.hasReturn(n.Value)
	case *ast.LambdaExpr, *ast.FuncStmt:
		return false
	}
	for _, c := range children(n) {
		if u.hasReturn(c) {
			return true
		}
	}
	return false
}

func (u *unreturn) hasReturnIn(stmts []ast.Stmt) bool {
	for _, s := range stmts {
		if u.hasReturn(s) {
			return true
		}
	}
	return false
}

// body plans the removal of every return in a block whose value is wanted. It
// fails when a return would stay, or when a path would not end in a value.
// top is true for the body of the function, where an early exit may be turned
// into an else: end is then the brace that closes it.
func (u *unreturn) body(stmts []ast.Stmt, top bool, end int) (edits, bool) {
	var e edits
	if len(stmts) == 0 {
		return e, false
	}
	last := len(stmts) - 1
	for i, s := range stmts[:last] {
		if !u.hasReturn(s) {
			continue
		}
		ifs, isIf := s.(*ast.IfStmt)
		if !top || !isIf || len(ifs.ElseBody) > 0 || !u.exits(ifs.Body) {
			return e, false
		}
		be, ok := u.body(ifs.Body, false, 0)
		if !ok {
			return e, false
		}
		rest := stmts[i+1:]
		re, ok := u.body(rest, true, end)
		if !ok {
			return e, false
		}
		close, ok := u.closingBrace(ifs)
		if !ok {
			return e, false
		}
		elseWord, ok1 := u.m.d.Spelling(token.ELSE)
		if !ok1 {
			return e, false
		}
		at := u.m.toks[close].Pos
		e.add(be)
		e.add(re)
		e.after = append(e.after, edit{close, []token.Token{
			{Type: token.ELSE, Literal: elseWord, Pos: at},
			{Type: token.LBRACE, Literal: "{", Pos: at},
		}})
		e.before = append(e.before, edit{end, []token.Token{{Type: token.RBRACE, Literal: "}", Pos: at}}})
		return e, true
	}
	te, ok := u.tail(stmts[last])
	e.add(te)
	return e, ok
}

// closingBrace is the index of the brace that closes the body of an if.
func (u *unreturn) closingBrace(s *ast.IfStmt) (int, bool) {
	toks := u.m.toks
	i, ok := u.m.at[pos(s.Token.Pos)]
	if !ok || toks[i].Type != token.IF {
		return 0, false
	}
	parens, brackets, open := 0, 0, -1
	for ; i < len(toks) && open < 0; i++ {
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
				open = i
			}
		case token.EOF:
			return 0, false
		}
	}
	if open < 0 {
		return 0, false
	}
	depth := 0
	for j := open; j < len(toks); j++ {
		switch toks[j].Type {
		case token.LBRACE:
			depth++
		case token.RBRACE:
			depth--
			if depth == 0 {
				return j, true
			}
		}
	}
	return 0, false
}

// exits reports whether every path through a block ends in a return the
// program wrote, with a value.
func (u *unreturn) exits(stmts []ast.Stmt) bool {
	if len(stmts) == 0 {
		return false
	}
	switch s := stmts[len(stmts)-1].(type) {
	case *ast.ReturnStmt:
		_, ok := u.returnToken(s)
		return ok && s.Value != nil
	case *ast.IfStmt:
		return len(s.ElseBody) > 0 && u.exits(s.Body) && u.exits(s.ElseBody)
	case *ast.ExprStmt:
		if ife, ok := s.Expr.(*ast.IfStmt); ok {
			return len(ife.ElseBody) > 0 && u.exits(ife.Body) && u.exits(ife.ElseBody)
		}
	}
	return false
}

// tail plans the last statement of a block whose value is wanted.
func (u *unreturn) tail(s ast.Stmt) (edits, bool) {
	var e edits
	switch s := s.(type) {
	case *ast.ReturnStmt:
		i, real := u.returnToken(s)
		if !real {
			// The parser's own: the body already ends in a value. A match
			// it holds has arms to read.
			if m, ok := s.Value.(*ast.MatchExpr); ok {
				return u.match(m)
			}
			return e, !u.hasReturn(s.Value)
		}
		if s.Value == nil || u.hasReturn(s.Value) {
			return e, false
		}
		e.del = append(e.del, i)
		return e, true
	case *ast.IfStmt:
		return u.ifTail(s)
	case *ast.ExprStmt:
		switch x := s.Expr.(type) {
		case *ast.IfStmt:
			return u.ifTail(x)
		case *ast.MatchExpr:
			return u.match(x)
		}
		return e, !u.hasReturn(s)
	}
	return e, false
}

func (u *unreturn) ifTail(s *ast.IfStmt) (edits, bool) {
	var e edits
	if u.hasReturn(s.Condition) {
		return e, false
	}
	if len(s.ElseBody) == 0 {
		return e, !u.hasReturnIn(s.Body)
	}
	be, ok := u.body(s.Body, false, 0)
	if !ok {
		return e, false
	}
	ee, ok := u.body(s.ElseBody, false, 0)
	if !ok {
		return e, false
	}
	e.add(be)
	e.add(ee)
	return e, true
}

func (u *unreturn) match(m *ast.MatchExpr) (edits, bool) {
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
			if u.hasReturn(arm.Body) {
				return e, false
			}
			continue
		}
		ae, ok := u.body(blk.Stmts, false, 0)
		if !ok {
			return e, false
		}
		e.add(ae)
	}
	return e, true
}
