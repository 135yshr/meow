package ast

// This file holds the rules that give a block a value. A block's value is its
// last expression, so a function whose body ends in one returns it without
// writing `bring`, and a lambda or an if that ends in one gives it.
//
// The parsers apply these rules as they build the tree, so that everything
// after them sees what an explicit `bring` would have given: the checker, the
// code generator and the interpreter have one way of returning, and a tail
// call written as the last expression is a `bring f(...)` to all of them.

// ImplicitReturn makes the last expression of a function or method body that
// declares a result type its returned value. A path that ends in `bring`
// returns what that gives; a path that ends in an expression returns it; the
// last statement may be an if with an else, whose two branches are each read
// the same way, however deeply they nest.
//
// A function without a result type keeps its body as it is, so a call it ends
// with is not returned by accident. A function of `error` alone returns no
// value, and one that declares `unit` has none to give: reaching the end of
// either succeeds.
func ImplicitReturn(ret TypeExpr, body []Stmt) []Stmt {
	if ret == nil {
		return body
	}
	if bt, ok := ret.(*BasicType); ok && (bt.Name == "furball" || bt.Name == "unit") {
		return body
	}
	return returnTail(body)
}

// returnTail rewrites the last statement of a run: an expression becomes a
// return of it, and an if with an else is rewritten in each of its branches.
// Anything else is left, and the checker says that the path does not return.
func returnTail(body []Stmt) []Stmt {
	if len(body) == 0 {
		return body
	}
	last := len(body) - 1
	switch s := body[last].(type) {
	case *ExprStmt:
		if ife, ok := s.Expr.(*IfStmt); ok {
			// `x := ...` is not a tail; an if wrapped as an expression is.
			if len(ife.ElseBody) > 0 && !ContainsReturn(ife.Body) && !ContainsReturn(ife.ElseBody) {
				return replaceLast(body, ife.withBranches(returnTail(ife.Body), returnTail(ife.ElseBody)))
			}
		}
		if m, ok := s.Expr.(*MatchExpr); ok {
			return replaceLast(body, &ReturnStmt{Token: s.Token, Value: TailMatch(m)})
		}
		return replaceLast(body, &ReturnStmt{Token: s.Token, Value: s.Expr})
	case *IfStmt:
		if len(s.ElseBody) == 0 {
			return body
		}
		return replaceLast(body, s.withBranches(returnTail(s.Body), returnTail(s.ElseBody)))
	}
	return body
}

func replaceLast(body []Stmt, s Stmt) []Stmt {
	out := make([]Stmt, len(body))
	copy(out, body)
	out[len(out)-1] = s
	return out
}

func (n *IfStmt) withBranches(body, elseBody []Stmt) *IfStmt {
	return &IfStmt{Token: n.Token, Condition: n.Condition, Body: body, ElseBody: elseBody}
}

// ValueBlock readies the statements of a block whose value is wanted: a
// lambda's body, or a branch of an if that is itself an expression. When the
// block ends in an if with an else, that if is the block's value, so it is
// wrapped as the expression statement the block ends with. An if that
// returns from somewhere inside it is left as a statement, as it always was.
func ValueBlock(body []Stmt) []Stmt {
	return valueBlock(body, false)
}

// ValueBlockAlways is ValueBlock for a branch that is certain to be wanted as a
// value: it wraps an if without an else too, which the checker then says has
// no value.
func ValueBlockAlways(body []Stmt) []Stmt {
	return valueBlock(body, true)
}

func valueBlock(body []Stmt, always bool) []Stmt {
	if len(body) == 0 {
		return body
	}
	ife, ok := body[len(body)-1].(*IfStmt)
	if !ok {
		return body
	}
	if ContainsReturn(ife.Body) || ContainsReturn(ife.ElseBody) {
		return body
	}
	if len(ife.ElseBody) == 0 && !always {
		return body
	}
	if len(ife.ElseBody) > 0 {
		ife = ife.withBranches(valueBlock(ife.Body, true), valueBlock(ife.ElseBody, true))
	}
	return replaceLast(body, &ExprStmt{Token: ife.Token, Expr: ife})
}

// ReturnOfIf reads `bring <if with an else>` as the if whose branches each
// bring their own value, which is what it means: a branch that is a failure
// is then a failure the function returns, as it is when written out.
// Anything else is the return it was.
func ReturnOfIf(ret *ReturnStmt) Stmt {
	ife, ok := ret.Value.(*IfStmt)
	if !ok || len(ife.ElseBody) == 0 || ContainsReturn(ife.Body) || ContainsReturn(ife.ElseBody) {
		return ret
	}
	return ife.withBranches(returnTail(ife.Body), returnTail(ife.ElseBody))
}

// TailMatch reads a match that a function returns as the statements each of
// its arms returns, so that what an arm ends in is in tail position: a call to
// the function itself there is a loop, as it is at the end of an if branch.
//
// An arm written as a block may not contain a bring, as it may not where a
// match is a value; such a match is left as it is for the checker to refuse.
func TailMatch(m *MatchExpr) *MatchExpr {
	if m.Tail {
		return m
	}
	for _, arm := range m.Arms {
		if b, ok := arm.Body.(*BlockExpr); ok && ContainsReturn(b.Stmts) {
			return m
		}
	}
	out := *m
	out.Tail = true
	out.Arms = make([]MatchArm, len(m.Arms))
	for i, arm := range m.Arms {
		arm.Tail = armReturn(arm.Body)
		out.Arms[i] = arm
	}
	return &out
}

// armReturn is an arm's body as statements that return its value.
func armReturn(body Expr) []Stmt {
	if b, ok := body.(*BlockExpr); ok {
		return returnTail(b.Stmts)
	}
	tok := body.Pos().AsToken()
	return returnTail([]Stmt{&ExprStmt{Token: tok, Expr: body}})
}
