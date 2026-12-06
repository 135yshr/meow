// Package desugar rewrites the sugar of the shared AST into the forms the
// checker, the code generator and the interpreter know.
//
// The one piece of sugar is `x?` and its infix form `x ? f`, which pass a
// failure on. There is no early return in the language, so it is not a return:
// it is a bind over the rest of the block it is in. In a block `S1; n := e?; REST` the result is
//
//	S1
//	match e { Ok(v) => { n := v; REST }, Err(x) => Err(x) }
//
// Before it knows what e is, the pass writes the arms for a Result. With the
// infix form the Err arm is Err(f(x)). The checker, which knows the type of e
// and of the function the `?` is in, makes the arms again for an Option (Some
// and None, and with an f, None giving Err(f())) and refuses a combination
// that has no meaning (see ast.TryOrigin).
//
// A `?` inside a larger statement is first worked out ahead of it:
//
//	nya(g(), f(x)? + 1)     // with REST after it
//
// becomes
//
//	__spill := g()
//	match f(x) { Ok(v) => { nya(__spill, v + 1); REST }, Err(x) => Err(x) }
//
// A sibling that is evaluated before the `?` and could do something (a call)
// is bound first, so that it still runs first, and several `?` in one
// statement nest, left to right. The match is a tail match (ast.MatchExpr with
// Tail and Try set): each arm is the statements that return its value, so a
// call to the function itself that REST ends in is still a tail call.
//
// A `?` in a branch of an if or an arm of a match that something follows (the
// rest of the block, or the rest of the statement it is in) cannot bind over
// that rest from inside the branch: the branch does not end the function, and
// copying the rest into every branch would end a tail call it holds. The if or
// match is instead made a value of the failure the function gives, and bound
// by a `?` of its own:
//
//	k := if c { f(x)? } else { 0 }; REST
//
// becomes
//
//	match (if c { match f(x) { Ok(v) => Ok(v), Err(e) => Err(e) } } else { Ok(0) }) {
//	    Ok(k) => { REST }, Err(x) => Err(x) }
//
// Every branch ends in the Ok of its value (Ok(()) when it is a statement or
// has no else, which is added), and a `?` in a branch binds over the rest of
// that branch, as a match that is not a tail match (ast.TryOrigin.Branch)
// whose Err arm is the failure as the value of the branch. The outer `?` binds
// over REST by the rule above, so REST is not copied and a tail call it ends in
// stays one. Nested ifs and matches are rewritten from the inside out. The Ok
// calls are recorded in ast.TryOrigin.Wraps, for the checker to make Some when
// the failure is an Option.
//
// Only a place that always runs can hold a `?` this way. One in an operand
// that may not run (the right of && and ||, a guard, a contract clause), or in
// an if that also has a return in it, is left as a TryExpr, and the checker
// refuses it.
//
// Where there is no function to return from, at the top level of a program and
// in a test function, an Err ends the program (or the test) with the error
// reported, and nothing follows it to bind over: the `?` stays where it is, as
//
//	match e { Ok(v) => v, Err(x) => __try_end(x) }
//
// with Try.Exit set. Bindings made at the top level stay at the top level,
// where functions can read them.
//
// The pass is idempotent: once it has run there is no TryExpr left to rewrite
// but the ones it refused.
package desugar

import (
	"fmt"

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
	r := &rewriter{dialect: d, memo: map[*ast.TryExpr]*ast.MatchExpr{}, done: map[ast.Node]bool{}}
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
	// memo keeps one replacement for each exit-form `?`: a match that is the
	// value a function returns is held twice, as an expression and as the
	// statements of its arms, and both hold the same node.
	memo map[*ast.TryExpr]*ast.MatchExpr
	// done are the ifs and matches that have been made values of a Result
	// already, so that a visit to the same place does not do it twice.
	done map[ast.Node]bool
	// wraps collects the Ok(…) calls made for the if or match being wrapped.
	wraps *[]*ast.CallExpr
}

func (r *rewriter) isTest(name string) bool {
	p := r.dialect.Prefixes
	return dialect.HasPrefix(name, p.Test) || dialect.HasPrefix(name, p.Output)
}

func (r *rewriter) fresh(prefix string) string {
	r.n++
	return fmt.Sprintf("__%s%d", prefix, r.n)
}

// block walks statements that no `?` can bind over: a `?` in them is left for
// the checker to refuse (or, where there is no function, rewritten in place).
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
	if r.inFunc {
		fn.Body = r.body(fn.Body, false)
	} else {
		r.block(fn.Body)
	}
	r.inFunc = prev
}

func (r *rewriter) lambda(n *ast.LambdaExpr) {
	prev := r.inFunc
	r.inFunc = true
	defer func() { r.inFunc = prev }()
	if n.Body != nil {
		if r.needsRewrite(n.Body) {
			ret := &ast.ReturnStmt{Token: n.Token, Value: n.Body}
			n.Block = r.body([]ast.Stmt{ret}, false)
			n.Body = nil
			return
		}
		n.Body = r.expr(n.Body)
		return
	}
	for _, s := range n.Block {
		if sl, ok := headerSlot(s); ok && r.needsRewrite(sl.get()) {
			// The block's value is its last expression: written as the
			// return it stands for, so that the rest of the block can be
			// bound over.
			n.Block = ast.ImplicitReturn(&ast.BasicType{Name: "any"}, n.Block)
			break
		}
	}
	n.Block = r.body(n.Block, false)
}

// body rewrites the `?` in a block that ends the function: each statement is
// walked, and the first one holding a `?` becomes the match that binds over the
// statements after it. walked says the first statement has been walked already.
func (r *rewriter) body(stmts []ast.Stmt, walked bool) []ast.Stmt {
	for i, s := range stmts {
		last := i == len(stmts)-1
		if i > 0 || !walked {
			r.tailStmt(s, last)
		}
		_, isIf := s.(*ast.IfStmt)
		s = r.wrapStmt(s, last && isIf && len(s.(*ast.IfStmt).ElseBody) > 0)
		stmts[i] = s
		sl, ok := headerSlot(s)
		if !ok {
			continue
		}
		r.branching(sl, true)
		try, spills, found := findTry(sl)
		if !found {
			continue
		}
		t := try.get().(*ast.TryExpr)
		pos := t.Token.Pos
		use := func(name string) *ast.Ident { return &ast.Ident{Token: ident(pos, name), Name: name} }
		out, v, x := r.bindTry(stmts, i, try, spills, t)
		rest := r.body(append([]ast.Stmt{s}, stmts[i+1:]...), true)
		errRet := &ast.ReturnStmt{
			Token:     t.Token,
			Synthetic: true,
			Value:     &ast.CallExpr{Token: t.Token, Fn: use(prelude.Err), Args: []ast.Expr{mapped(t, use(x))}},
		}
		m := &ast.MatchExpr{
			Token:   t.Token,
			Subject: t.X,
			Tail:    true,
			Try:     &ast.TryOrigin{Token: t.Token, Map: t.Map, Wraps: t.Wraps},
			Arms: []ast.MatchArm{
				{Pattern: pat(pos, prelude.Ok, v), Body: &ast.BlockExpr{Token: t.Token, Stmts: rest}, Tail: rest},
				{Pattern: pat(pos, prelude.Err, x), Body: errRet.Value, Tail: []ast.Stmt{errRet}},
			},
		}
		return append(out, &ast.ReturnStmt{Token: t.Token, Synthetic: true, Value: m})
	}
	return stmts
}

// bindTry makes ready what the match of a `?` is made of: the statements before
// the one that holds it, the spills of what runs before it, and the names its
// two arms bind. The `?` is replaced by the name of the Ok arm's value.
func (r *rewriter) bindTry(stmts []ast.Stmt, i int, try slot, spills []slot, t *ast.TryExpr) (out []ast.Stmt, v, x string) {
	use := func(name string) *ast.Ident { return &ast.Ident{Token: ident(t.Token.Pos, name), Name: name} }
	out = append(out, stmts[:i]...)
	for _, sp := range spills {
		name := r.fresh("spill")
		out = append(out, &ast.VarStmt{Token: t.Token, Name: name, Value: sp.get()})
		sp.set(use(name))
	}
	v, x = r.fresh("try_v"), r.fresh("try_e")
	try.set(use(v))
	return out, v, x
}

// tailStmt walks one statement of a block that ends the function. A branch of
// an if that ends the block, and an arm of a match that does, end the function
// too, so a `?` there can bind over what follows it in the branch.
func (r *rewriter) tailStmt(s ast.Stmt, last bool) {
	switch s := s.(type) {
	case *ast.IfStmt:
		s.Condition = r.expr(s.Condition)
		if last && len(s.ElseBody) > 0 {
			s.Body = r.body(s.Body, false)
			s.ElseBody = r.body(s.ElseBody, false)
			return
		}
		r.block(s.Body)
		r.block(s.ElseBody)
	case *ast.ReturnStmt:
		if m, ok := s.Value.(*ast.MatchExpr); ok && m.Tail && m.Try == nil {
			m.Subject = r.expr(m.Subject)
			for i := range m.Arms {
				arm := &m.Arms[i]
				r.pattern(arm.Pattern)
				arm.Guard = r.expr(arm.Guard)
				arm.Tail = r.body(arm.Tail, false)
			}
			return
		}
		s.Value = r.expr(s.Value)
	default:
		r.stmt(s)
	}
}

func (r *rewriter) stmt(s ast.Stmt) {
	switch s := s.(type) {
	case *ast.VarStmt:
		s.Value = r.expr(s.Value)
	case *ast.DestructStmt:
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
	}
}

func (r *rewriter) exprs(es []ast.Expr) {
	for i := range es {
		es[i] = r.expr(es[i])
	}
}

// expr walks an expression for the functions inside it and, where there is no
// function to return from, rewrites its `?` in place.
func (r *rewriter) expr(e ast.Expr) ast.Expr {
	switch n := e.(type) {
	case nil:
		return nil
	case *ast.TryExpr:
		n.X = r.expr(n.X)
		n.Map = r.expr(n.Map)
		if r.inFunc {
			return e
		}
		if m, ok := r.memo[n]; ok {
			return m
		}
		m := r.exit(n)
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
		r.lambda(n)
	case *ast.ListLit:
		r.exprs(n.Items)
	case *ast.TupleLit:
		r.exprs(n.Elems)
	case *ast.IndexExpr:
		n.Left = r.expr(n.Left)
		n.Index = r.expr(n.Index)
	case *ast.PipeExpr:
		n.Left = r.expr(n.Left)
		n.Right = r.expr(n.Right)
	case *ast.MatchExpr:
		n.Subject = r.expr(n.Subject)
		if n.Try != nil {
			return e
		}
		for i := range n.Arms {
			arm := &n.Arms[i]
			r.pattern(arm.Pattern)
			arm.Guard = r.expr(arm.Guard)
			arm.Body = r.expr(arm.Body)
			r.block(arm.Tail)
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
	case *ast.ListPattern:
		for _, a := range p.Elems {
			r.pattern(a)
		}
	case *ast.TuplePattern:
		for _, a := range p.Elems {
			r.pattern(a)
		}
	}
}

// mapped is the error a `?` passes on: x as it is, or f(x) for `? f`.
func mapped(t *ast.TryExpr, x ast.Expr) ast.Expr {
	if t.Map == nil {
		return x
	}
	return &ast.CallExpr{Token: t.Token, Fn: t.Map, Args: []ast.Expr{x}}
}

func ident(pos token.Position, name string) token.Token {
	return token.Token{Type: token.IDENT, Literal: name, Pos: pos}
}

func pat(pos token.Position, ctor, bind string) ast.Pattern {
	return &ast.ConstructorPattern{
		Token: ident(pos, ctor),
		Name:  ctor,
		Args:  []ast.Pattern{&ast.BindPattern{Token: ident(pos, bind), Name: bind}},
	}
}

// exit builds the match a `?` is where there is no function to return from.
func (r *rewriter) exit(t *ast.TryExpr) *ast.MatchExpr {
	pos := t.Token.Pos
	v, x := r.fresh("try_v"), r.fresh("try_e")
	use := func(name string) *ast.Ident { return &ast.Ident{Token: ident(pos, name), Name: name} }
	return &ast.MatchExpr{
		Token:   t.Token,
		Subject: t.X,
		Try:     &ast.TryOrigin{Token: t.Token, Exit: true, Map: t.Map},
		Arms: []ast.MatchArm{
			{Pattern: pat(pos, prelude.Ok, v), Body: use(v)},
			{Pattern: pat(pos, prelude.Err, x), Body: &ast.CallExpr{Token: t.Token, Fn: use(End), Args: []ast.Expr{mapped(t, use(x))}}},
		},
	}
}

// slot is a place in the tree that holds an expression, so that the
// expression can be replaced where it stands.
type slot struct{ p *ast.Expr }

func (s slot) get() ast.Expr  { return *s.p }
func (s slot) set(e ast.Expr) { *s.p = e }

// headerSlot is where a statement holds the expression it works out before
// anything in its body runs, and whether it holds one.
func headerSlot(s ast.Stmt) (slot, bool) {
	switch s := s.(type) {
	case *ast.VarStmt:
		return slot{&s.Value}, true
	case *ast.DestructStmt:
		return slot{&s.Value}, true
	case *ast.ReturnStmt:
		return slot{&s.Value}, true
	case *ast.ExprStmt:
		return slot{&s.Expr}, true
	case *ast.IfStmt:
		return slot{&s.Condition}, true
	}
	return slot{}, false
}

// hasTry reports whether e holds a `?` that is still to be rewritten, of its
// own: one in a lambda belongs to the lambda.
func hasTry(e ast.Expr) bool {
	if e == nil {
		return false
	}
	_, _, found := findTry(slot{&e})
	return found
}

// findTry answers the slot that holds the first `?` the program evaluates in
// sl, an innermost one before the one around it, and the slots of the
// operands evaluated before it that do something and so have to be worked out
// first. found is false when there is none.
func findTry(sl slot) (try slot, spills []slot, found bool) {
	if sl.get() == nil {
		return slot{}, nil, false
	}
	if t, ok := sl.get().(*ast.TryExpr); ok {
		if try, spills, found := findTry(slot{&t.X}); found {
			return try, spills, true
		}
		return sl, nil, true
	}
	children := evalOrder(sl.get())
	for i, c := range children {
		try, inner, found := findTry(c)
		if !found {
			continue
		}
		var before []slot
		call, isCall := sl.get().(*ast.CallExpr)
		for j, earlier := range children[:i] {
			// The name of the function a call runs is left where it is: it
			// is a call, not a read, and spilling it would turn a direct
			// call into one of a value (and end a tail call).
			if isCall && j == 0 {
				if _, named := call.Fn.(*ast.Ident); named {
					continue
				}
			}
			if !stable(earlier.get()) {
				before = append(before, earlier)
			}
		}
		return try, append(before, inner...), true
	}
	return slot{}, nil, false
}

// stable reports whether evaluating e later gives what evaluating it now
// would: a literal does nothing, and a function value is not run. A name is
// not stable: reading it can fail (a global read before it is bound), and the
// read has to happen in its place, before the `?` can return.
func stable(e ast.Expr) bool {
	switch e.(type) {
	case *ast.IntLit, *ast.UIntLit, *ast.FloatLit, *ast.StringLit, *ast.BoolLit, *ast.UnitLit, *ast.LambdaExpr:
		return true
	}
	return false
}

// evalOrder are the slots of the parts of e that run when e does, in the order
// they run. The parts that may not run (the right of && and ||, the arms of a
// match, the branches of an if) are left out, and so is a lambda's body, which
// runs when it is called.
func evalOrder(e ast.Expr) []slot {
	switch n := e.(type) {
	case *ast.UnaryExpr:
		return []slot{{&n.Right}}
	case *ast.BinaryExpr:
		if n.Op == token.AND || n.Op == token.OR {
			return []slot{{&n.Left}}
		}
		return []slot{{&n.Left}, {&n.Right}}
	case *ast.CallExpr:
		var out []slot
		// A method call runs its receiver, then its arguments; the method is
		// not an expression of its own.
		if m, ok := n.Fn.(*ast.MemberExpr); ok {
			out = append(out, slot{&m.Object})
		} else {
			out = append(out, slot{&n.Fn})
		}
		for i := range n.Args {
			out = append(out, slot{&n.Args[i]})
		}
		return out
	case *ast.ListLit:
		var out []slot
		for i := range n.Items {
			out = append(out, slot{&n.Items[i]})
		}
		return out
	case *ast.TupleLit:
		var out []slot
		for i := range n.Elems {
			out = append(out, slot{&n.Elems[i]})
		}
		return out
	case *ast.IndexExpr:
		return []slot{{&n.Left}, {&n.Index}}
	case *ast.PipeExpr:
		return []slot{{&n.Left}, {&n.Right}}
	case *ast.MatchExpr:
		return []slot{{&n.Subject}}
	case *ast.IfStmt:
		return []slot{{&n.Condition}}
	case *ast.MemberExpr:
		return []slot{{&n.Object}}
	case *ast.UpdateExpr:
		out := []slot{{&n.Base}}
		for i := range n.Fields {
			out = append(out, slot{&n.Fields[i].Value})
		}
		return out
	case *ast.MapLit:
		var out []slot
		for i := range n.Keys {
			out = append(out, slot{&n.Keys[i]}, slot{&n.Vals[i]})
		}
		return out
	}
	return nil
}

// needsRewrite reports whether e holds a `?` the pass will bind: one of its
// own, or one in a branch of an if or an arm of a match in it.
func (r *rewriter) needsRewrite(e ast.Expr) bool {
	if e == nil {
		return false
	}
	return hasTry(e) || r.branching(slot{&e}, false)
}

// branching finds the ifs and matches in sl that run, and hold a `?` in a
// branch or an arm, and, when apply is set, makes each a value of a Result
// that is bound with a `?` of its own (see wrapIf). It says whether there was
// one. An if is not worked out before its condition, nor a match before its
// subject, so what they hold goes first.
func (r *rewriter) branching(sl slot, apply bool) bool {
	found := false
	switch n := sl.get().(type) {
	case nil:
		return false
	case *ast.TryExpr:
		return r.branching(slot{&n.X}, apply)
	case *ast.IfStmt:
		found = r.branching(slot{&n.Condition}, apply)
		if r.done[n] || !holdsTry(n.Body, n.ElseBody) || ast.ContainsReturn(n.Body) || ast.ContainsReturn(n.ElseBody) {
			return found
		}
		if apply {
			sl.set(r.wrapIf(n, false))
		}
		return true
	case *ast.MatchExpr:
		if n.Try != nil {
			return false
		}
		found = r.branching(slot{&n.Subject}, apply)
		if n.Tail || r.done[n] || !armsHoldTry(n) {
			return found
		}
		if apply {
			sl.set(r.wrapMatch(n))
		}
		return true
	}
	for _, c := range evalOrder(sl.get()) {
		if r.branching(c, apply) {
			found = true
		}
	}
	return found
}

// wrapStmt makes an if that is a statement, has a `?` in a branch and is not
// the end of the function a value of a Result, as wrapIf does, bound by a `?`
// that is a statement of its own. An if with a return in it stays as it is.
func (r *rewriter) wrapStmt(s ast.Stmt, ends bool) ast.Stmt {
	n, ok := s.(*ast.IfStmt)
	if !ok || ends || r.done[n] || !holdsTry(n.Body, n.ElseBody) || ast.ContainsReturn(n.Body) || ast.ContainsReturn(n.ElseBody) {
		return s
	}
	return &ast.ExprStmt{Token: n.Token, Expr: r.wrapIf(n, true)}
}

// wrapIf rewrites an if to the value of a Result: each branch ends in the Ok of
// its value (Ok(()) when it is a statement, or has no else), and a `?` in a
// branch binds over the rest of that branch. It answers the `?` that binds the
// if over what follows it.
func (r *rewriter) wrapIf(n *ast.IfStmt, unit bool) *ast.TryExpr {
	r.done[n] = true
	wraps := r.collect(func() {
		n.Body = r.valueBranch(n.Body, n.Token, unit)
		n.ElseBody = r.valueBranch(n.ElseBody, n.Token, unit)
	})
	return &ast.TryExpr{Token: n.Token, X: n, Wraps: wraps}
}

// wrapMatch is wrapIf for a match: every arm gives the Ok of its value.
func (r *rewriter) wrapMatch(n *ast.MatchExpr) *ast.TryExpr {
	r.done[n] = true
	wraps := r.collect(func() {
		for i := range n.Arms {
			arm := &n.Arms[i]
			var stmts []ast.Stmt
			tok := arm.Body.Pos().AsToken()
			b, isBlock := arm.Body.(*ast.BlockExpr)
			if isBlock {
				stmts, tok = b.Stmts, b.Token
			} else {
				stmts = []ast.Stmt{&ast.ExprStmt{Token: tok, Expr: arm.Body}}
			}
			stmts = r.valueBranch(stmts, tok, false)
			if es, single := stmts[0].(*ast.ExprStmt); single && len(stmts) == 1 {
				arm.Body = es.Expr
				continue
			}
			arm.Body = &ast.BlockExpr{Token: tok, Stmts: stmts}
		}
	})
	return &ast.TryExpr{Token: n.Token, X: n, Wraps: wraps}
}

// collect runs f and answers the Ok calls it made.
func (r *rewriter) collect(f func()) []*ast.CallExpr {
	prev := r.wraps
	var list []*ast.CallExpr
	r.wraps = &list
	f()
	r.wraps = prev
	return list
}

// ok wraps e in Ok(e), and notes the call as one the checker may make a Some.
func (r *rewriter) ok(tok token.Token, e ast.Expr) *ast.CallExpr {
	call := &ast.CallExpr{Token: tok, Fn: &ast.Ident{Token: ident(tok.Pos, prelude.Ok), Name: prelude.Ok}, Args: []ast.Expr{e}}
	if r.wraps != nil {
		*r.wraps = append(*r.wraps, call)
	}
	return call
}

// valueBranch is a branch whose value is the Ok of what it gave, with a `?` in
// it bound over the rest of the branch. unit says the branch is a statement:
// what it ends in is not its value, and it gives Ok(()).
func (r *rewriter) valueBranch(stmts []ast.Stmt, tok token.Token, unit bool) []ast.Stmt {
	out := append([]ast.Stmt(nil), stmts...)
	if n := len(out); n > 0 {
		tok = out[n-1].Pos().AsToken()
		if es, ok := out[n-1].(*ast.ExprStmt); ok && !unit {
			out[n-1] = &ast.ExprStmt{Token: es.Token, Expr: r.ok(es.Token, es.Expr)}
			return r.branch(out)
		}
	}
	out = append(out, &ast.ExprStmt{Token: tok, Expr: r.ok(tok, &ast.UnitLit{Token: tok})})
	return r.branch(out)
}

// branch binds each `?` in the statements of a branch over the rest of it, as
// body does for the statements of a function; the match it makes is the value
// the branch gives, and its Err arm is the failure as that value.
func (r *rewriter) branch(stmts []ast.Stmt) []ast.Stmt {
	for i, s := range stmts {
		s = r.wrapStmt(s, false)
		stmts[i] = s
		sl, ok := headerSlot(s)
		if !ok {
			continue
		}
		r.branching(sl, true)
		try, spills, found := findTry(sl)
		if !found {
			continue
		}
		t := try.get().(*ast.TryExpr)
		pos := t.Token.Pos
		use := func(name string) *ast.Ident { return &ast.Ident{Token: ident(pos, name), Name: name} }
		out, v, x := r.bindTry(stmts, i, try, spills, t)
		rest := r.branch(append([]ast.Stmt{s}, stmts[i+1:]...))
		m := &ast.MatchExpr{
			Token:   t.Token,
			Subject: t.X,
			Try:     &ast.TryOrigin{Token: t.Token, Branch: true, Map: t.Map, Wraps: t.Wraps},
			Arms: []ast.MatchArm{
				{Pattern: pat(pos, prelude.Ok, v), Body: &ast.BlockExpr{Token: t.Token, Stmts: rest}},
				{Pattern: pat(pos, prelude.Err, x), Body: &ast.CallExpr{Token: t.Token, Fn: use(prelude.Err), Args: []ast.Expr{mapped(t, use(x))}}},
			},
		}
		return append(out, &ast.ExprStmt{Token: t.Token, Expr: m})
	}
	return stmts
}

// holdsTry reports whether the statements hold a `?` that is still to be
// rewritten, not counting those of a lambda or a function inside them, which
// belong to it.
func holdsTry(branches ...[]ast.Stmt) bool {
	all := map[*ast.TryExpr]bool{}
	inner := map[*ast.TryExpr]bool{}
	for _, stmts := range branches {
		for _, s := range stmts {
			for n := range ast.Preorder(s) {
				switch n := n.(type) {
				case *ast.TryExpr:
					all[n] = true
				case *ast.LambdaExpr, *ast.FuncStmt:
					for m := range ast.Preorder(n) {
						if t, ok := m.(*ast.TryExpr); ok {
							inner[t] = true
						}
					}
				}
			}
		}
	}
	for t := range all {
		if !inner[t] {
			return true
		}
	}
	return false
}

// armsHoldTry is holdsTry for the arms of a match.
func armsHoldTry(m *ast.MatchExpr) bool {
	for _, arm := range m.Arms {
		var stmts []ast.Stmt
		if b, ok := arm.Body.(*ast.BlockExpr); ok {
			stmts = b.Stmts
		} else {
			stmts = []ast.Stmt{&ast.ExprStmt{Expr: arm.Body}}
		}
		if holdsTry(stmts) {
			return true
		}
	}
	return false
}
