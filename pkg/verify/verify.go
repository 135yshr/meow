// Package verify turns a pure function and its contract into SMT-LIB 2.
//
// The question put to a solver is the negation of what the function promises:
// is there an input that satisfies every `requires` and still breaks an
// `ensures`? If not, the contract holds for every input, which no number of
// test runs can say. Integers are 64-bit vectors that wrap around on overflow.
// A program's int does not wrap — an overflow is a defect — so a proof here is
// about the inputs for which nothing overflows: where arithmetic overflows,
// the program stops with a defect rather than breaking the contract, and the
// solver's wrapped value is not one it can produce. No overflow side condition
// is generated yet.
//
// Only a small, exact part of the language is translated: integers and bools,
// arithmetic and comparison, `if`, `peek` over literals and ranges, early
// `return`, and calls to other pure functions — which are not expanded but
// replaced by their contracts: the callee's `requires` becomes something to
// prove at the call, and its `ensures` something to assume of what it returns.
// Anything else (recursion, floats, strings, lists, baskets) is reported
// as out of scope, with the reason, and no script is produced. This package
// calls no solver.
package verify

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// Verification is everything there is to ask a solver about one function.
type Verification struct {
	// Func is the function's name.
	Func string
	// Params are its parameters, which a counterexample assigns.
	Params []Param
	// Calls names the functions whose contracts stand in for their bodies, in
	// the order they are first called. The proof rests on them: the function is
	// proved only if they are proved too, and a counterexample that uses what
	// they promise may not be a real one.
	Calls []string
	// Obligations are the questions, each a complete SMT-LIB script. The
	// function's contract holds when every one of them is unsatisfiable.
	Obligations []Obligation
}

// Param is a parameter and its SMT-LIB sort.
type Param struct {
	Name   string // as written in the program
	Sym    string // as written in the script
	Sort   string
	Bits   int  // the width of a bit vector; 0 for a bool
	Signed bool // whether a bit vector is read as a signed number
}

// Obligation is one thing to prove.
type Obligation struct {
	// Kind is "ensures", "divisor" or "call".
	Kind string
	// Description says what is to be proved, in the program's own terms.
	Description string
	// Script asks whether the obligation can be broken; `unsat` proves it.
	Script string
}

// Unsupported is the answer for a function this package does not translate.
type Unsupported struct {
	Func   string
	Reason string
}

func (u *Unsupported) Error() string {
	return fmt.Sprintf("Hiss! cannot verify %s: %s, nya~", u.Func, u.Reason)
}

// sort is the SMT-LIB sort of a value: Bool, or a bit vector of some width that
// is read as signed or unsigned.
type sort struct {
	isBool bool
	bits   int
	signed bool
}

var boolSort = sort{isBool: true}

func (s sort) smt() string {
	if s.isBool {
		return "Bool"
	}
	return fmt.Sprintf("(_ BitVec %d)", s.bits)
}

func sortOf(t types.Type) (s sort, reason string) {
	switch t := types.Unwrap(t).(type) {
	case types.IntType:
		return sort{bits: 64, signed: true}, ""
	case types.BoolType:
		return boolSort, ""
	case nil:
		return sort{}, "a type is unknown"
	case types.TupleType:
		return sort{}, fmt.Sprintf("the type %s is not supported: tuples are not something a contract can say", t)
	default:
		return sort{}, fmt.Sprintf("the type %s is not supported (only integers and bools are)", t)
	}
}

type val struct {
	term string
	sort sort
}

// resultKey is where a scope keeps the returned value, under a name no program
// can write, so a binding the program calls result is never taken for it.
const resultKey = "\x00result"

type scope map[string]val

func (s scope) with(name string, v val) scope {
	out := make(scope, len(s)+1)
	maps.Copy(out, s)
	out[name] = v
	return out
}

// pending is an obligation whose script is written once the whole function has
// been translated.
type pending struct {
	kind, desc string
	// goal is what makes the obligation fail: the script asks for it to hold.
	goal string
	// assume is how many of the function's requires clauses the obligation may
	// assume; -1 is all of them.
	assume int
}

func assumed(reqs []string, n int) []string {
	if n < 0 || n > len(reqs) {
		return reqs
	}
	return reqs[:n]
}

type translator struct {
	prog  map[string]*ast.FuncStmt
	info  *checker.TypeInfo
	fn    *ast.FuncStmt
	decls []string
	defs  []string
	// assumptions are what the contracts of the functions called say of what
	// they returned.
	assumptions []string
	pendings    []pending
	// used holds every symbol the script has declared or defined, so that a
	// parameter called x_1 and a local called x do not both become x_1.
	used map[string]bool
	// active holds the callees whose contracts are being read, to refuse a
	// contract that comes back to itself.
	active map[string]bool
	// falls, while the branches of an if are read, collects the path of every
	// way out of them that falls through to what follows.
	falls      *[]string
	assume     int    // how many requires clauses may be assumed: all but -1 means that many
	pc         string // the path condition at the point being translated
	inContract bool   // a callee's clause is being translated: it adds no obligations
	names      map[string]int
	retSort    sort
	calls      []string
}

// Translate writes the verification conditions of fn, a function of prog that
// the checker has accepted. It returns an *Unsupported for a function outside
// what is translated.
func Translate(prog *ast.Program, info *checker.TypeInfo, fn *ast.FuncStmt) (*Verification, error) {
	t := &translator{
		prog:   map[string]*ast.FuncStmt{},
		info:   info,
		fn:     fn,
		pc:     "true",
		assume: -1,
		names:  map[string]int{},
		used:   map[string]bool{"result": true},
		active: map[string]bool{},
	}
	for _, s := range prog.Stmts {
		if f, ok := s.(*ast.FuncStmt); ok {
			t.prog[f.Name] = f
		}
	}
	v, err := t.translate()
	if err != nil {
		if u, ok := err.(*unsupported); ok {
			return nil, &Unsupported{Func: fn.Name, Reason: u.reason}
		}
		return nil, err
	}
	return v, nil
}

type unsupported struct{ reason string }

func (u *unsupported) Error() string { return u.reason }

func unsup(format string, args ...any) error {
	return &unsupported{reason: fmt.Sprintf(format, args...)}
}

var reserved = map[string]bool{
	"and": true, "or": true, "not": true, "ite": true, "true": true, "false": true,
	"distinct": true, "let": true, "assert": true, "check-sat": true, "xor": true,
	"bvadd": true, "bvsub": true, "bvmul": true, "bvneg": true, "forall": true, "exists": true,
}

func sym(name string) string {
	if reserved[name] || strings.HasPrefix(name, "bv") || strings.HasPrefix(name, "_") {
		return "v_" + name
	}
	return name
}

// fresh makes a symbol of the given base that nothing else in the script has.
func (t *translator) fresh(base string) string {
	for {
		t.names[base]++
		name := fmt.Sprintf("%s_%d", sym(base), t.names[base])
		if !t.used[name] {
			t.used[name] = true
			return name
		}
	}
}

func (t *translator) translate() (*Verification, error) {
	fn := t.fn
	if fn.Effect {
		return nil, unsup("it has side effects, so it is not a pure function")
	}
	if len(fn.TypeParams) > 0 {
		return nil, unsup("it is generic, and a proof is about one type at a time")
	}
	ft, ok := t.info.FuncTypes[fn.Name]
	if !ok {
		return nil, unsup("its type is unknown")
	}
	ret, why := sortOf(ft.Return)
	if why != "" {
		return nil, unsup("its result: %s", why)
	}
	t.retSort = ret

	v := &Verification{Func: fn.Name}
	defer func() { v.Calls = t.calls }()
	env := scope{}
	for i, p := range fn.Params {
		s, why := sortOf(ft.Params[i])
		if why != "" {
			return nil, unsup("parameter %s: %s", p.Name, why)
		}
		// A parameter is given a symbol nothing else has, the returned
		// value's `result` included; its own name stays in Param.Name.
		name := sym(p.Name)
		if t.used[name] {
			name = t.fresh(p.Name)
		}
		t.used[name] = true
		t.decls = append(t.decls, fmt.Sprintf("(declare-const %s %s)", name, s.smt()))
		env[p.Name] = val{name, s}
		v.Params = append(v.Params, Param{Name: p.Name, Sym: name, Sort: s.smt(), Bits: s.bits, Signed: s.signed})
	}

	// The clauses are read first, in the scope of the parameters alone.
	// A division in a clause is as much a failure at run time as one in the
	// body, so it is an obligation too. A requires clause is evaluated before
	// the ones after it, so only the ones before it may be assumed for it.
	var requires []val
	for i, e := range fn.Requires {
		t.assume = i
		r, err := t.expr(e, env, &boolSort)
		if err != nil {
			return nil, err
		}
		requires = append(requires, r)
	}
	t.assume = -1

	body, err := t.block(fn.Body, env, nil)
	if err != nil {
		return nil, err
	}
	t.defs = append(t.defs, fmt.Sprintf("(define-fun result () %s %s)", ret.smt(), body.term))

	envR := env.with(resultKey, val{"result", ret})
	type clause struct {
		desc string
		term string
	}
	var ensures []clause
	for _, e := range fn.Ensures {
		r, err := t.expr(e, envR, &boolSort)
		if err != nil {
			return nil, err
		}
		ensures = append(ensures, clause{"ensures " + ast.ExprString(e), r.term})
	}

	reqTerms := make([]string, len(requires))
	for i, r := range requires {
		reqTerms[i] = r.term
	}
	for _, c := range ensures {
		v.Obligations = append(v.Obligations, Obligation{
			Kind: "ensures", Description: c.desc,
			Script: t.script(fn.Name, c.desc, reqTerms, fmt.Sprintf("(not %s)", c.term)),
		})
	}
	for _, p := range t.pendings {
		v.Obligations = append(v.Obligations, Obligation{
			Kind: p.kind, Description: p.desc,
			Script: t.script(fn.Name, p.desc, assumed(reqTerms, p.assume), p.goal),
		})
	}
	return v, nil
}

// script writes one obligation: the declarations and definitions, the
// function's requires clauses and what its callees promise as assumptions, and
// the goal whose satisfiability would break the obligation.
func (t *translator) script(fn, desc string, requires []string, goal string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "; %s: %s\n", fn, desc)
	b.WriteString("(set-logic QF_BV)\n")
	for _, d := range t.decls {
		b.WriteString(d + "\n")
	}
	for _, d := range t.defs {
		b.WriteString(d + "\n")
	}
	for _, r := range requires {
		fmt.Fprintf(&b, "(assert %s)\n", r)
	}
	for _, a := range t.assumptions {
		fmt.Fprintf(&b, "(assert %s)\n", a)
	}
	fmt.Fprintf(&b, "(assert %s)\n(check-sat)\n", goal)
	return b.String()
}

// or joins path conditions: any of them reaches the point.
func or(terms ...string) string {
	if slices.Contains(terms, "true") {
		return "true"
	}
	if len(terms) == 1 {
		return terms[0]
	}
	return "(or " + strings.Join(terms, " ") + ")"
}

func and(terms ...string) string {
	var kept []string
	for _, x := range terms {
		if x != "true" {
			kept = append(kept, x)
		}
	}
	switch len(kept) {
	case 0:
		return "true"
	case 1:
		return kept[0]
	}
	return "(and " + strings.Join(kept, " ") + ")"
}

// block translates a run of statements to the value it returns, as one term.
// An `if` becomes an `ite` over what follows each of its branches, so that
// every path, early returns included, is one expression.
//
// A statement list that runs out falls through to tail, the value of whatever
// comes after it; with no tail, running out is an error. What follows an `if`
// is translated once, in the scope the `if` is written in, and shared by the
// branches that fall through to it, so a binding made inside a branch cannot
// reach it and a run of `if`s does not copy it once per path.
func (t *translator) block(stmts []ast.Stmt, env scope, tail *val) (val, error) {
	for i, stmt := range stmts {
		rest := stmts[i+1:]
		switch s := stmt.(type) {
		case *ast.ReturnStmt:
			if s.Value == nil {
				return val{}, unsup("a bare return, in a function that must return a value")
			}
			return t.expr(s.Value, env, &t.retSort)
		case *ast.VarStmt:
			v, err := t.expr(s.Value, env, nil)
			if err != nil {
				return val{}, err
			}
			if s.Name == "_" {
				// A discarded value binds nothing and cannot change what a
				// pure function returns; it was read for what it divides by.
				continue
			}
			name := t.fresh(s.Name)
			t.defs = append(t.defs, fmt.Sprintf("(define-fun %s () %s %s)", name, v.sort.smt(), v.term))
			env = env.with(s.Name, val{name, v.sort})
		case *ast.IfStmt:
			cond, err := t.expr(s.Condition, env, &boolSort)
			if err != nil {
				return val{}, err
			}
			saved := t.pc
			notCond := fmt.Sprintf("(not %s)", cond.term)
			if !ast.ContainsReturn(s.Body) && !ast.ContainsReturn(s.ElseBody) {
				// Nothing in it can change what is returned. What it divides by
				// still has to be nonzero, so its statements are read, and the
				// value thrown away.
				// Running out of such a branch is not falling through to an
				// enclosing join: the statements after this `if` still run, and
				// may return, so the branch's path is not collected.
				none := val{"true", boolSort}
				keptFalls := t.falls
				t.falls = nil
				for _, br := range []struct {
					pc   string
					body []ast.Stmt
				}{{and(saved, cond.term), s.Body}, {and(saved, notCond), s.ElseBody}} {
					t.pc = br.pc
					_, berr := t.block(br.body, env, &none)
					t.pc = saved
					if berr != nil {
						t.falls = keptFalls
						return val{}, berr
					}
				}
				t.falls = keptFalls
				continue
			}
			thenFalls, elseFalls := !ast.AlwaysReturns(s.Body), !ast.AlwaysReturns(s.ElseBody)
			// What follows is shared when two paths reach it, or when a branch does
			// something before it does; where one empty branch is the only way
			// through, it is simply that branch.
			join := tail
			needJoin := len(rest) > 0 &&
				((thenFalls && elseFalls) || (thenFalls && len(s.Body) > 0) || (elseFalls && len(s.ElseBody) > 0))
			// The join is a constant of its own, equated to the rest once the
			// branches have been read, because only then is it known on which
			// paths the rest runs: a return nested in a branch takes its path out.
			var falling []string
			var joinName string
			outerFalls := t.falls
			if needJoin {
				joinName = t.fresh("k")
				t.decls = append(t.decls, fmt.Sprintf("(declare-const %s %s)", joinName, t.retSort.smt()))
				join = &val{joinName, t.retSort}
				t.falls = &falling
			}
			branch := func(pc string, body []ast.Stmt, falls bool) (val, error) {
				t.pc = pc
				defer func() { t.pc = saved }()
				if len(rest) > 0 && falls && !needJoin {
					return t.block(rest, env, tail)
				}
				return t.block(body, env, join)
			}
			then, err := branch(and(saved, cond.term), s.Body, thenFalls)
			if err != nil {
				t.falls = outerFalls
				return val{}, err
			}
			other, err := branch(and(saved, notCond), s.ElseBody, elseFalls)
			t.falls = outerFalls
			if err != nil {
				return val{}, err
			}
			if needJoin && len(falling) > 0 {
				t.pc = or(falling...)
				k, kerr := t.block(rest, env, tail)
				t.pc = saved
				if kerr != nil {
					return val{}, kerr
				}
				t.assumptions = append(t.assumptions, fmt.Sprintf("(= %s %s)", joinName, k.term))
			}
			return val{fmt.Sprintf("(ite %s %s %s)", cond.term, then.term, other.term), then.sort}, nil
		case *ast.ExprStmt:
			// Nothing here can have an effect, but what it divides by still
			// has to be nonzero.
			if _, err := t.expr(s.Expr, env, nil); err != nil {
				return val{}, err
			}
		case *ast.DestructStmt:
			return val{}, unsup("a tuple binding is not supported: tuples are not something a contract can say")
		default:
			return val{}, unsup("it has a statement (%T) that is not supported", stmt)
		}
	}
	if tail != nil {
		if t.falls != nil {
			*t.falls = append(*t.falls, t.pc)
		}
		return *tail, nil
	}
	return val{}, unsup("a path through it ends without returning a value")
}

// isLiteral reports whether e is an integer literal, possibly negated, whose
// type is whatever its neighbour's is.
func isLiteral(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.IntLit:
		return true
	case *ast.UnaryExpr:
		_, ok := e.Right.(*ast.IntLit)
		return ok && e.Op == token.MINUS
	}
	return false
}

func bvLit(v int64, s sort) string {
	u := uint64(v)
	if s.bits < 64 {
		u &= uint64(1)<<s.bits - 1
	}
	return fmt.Sprintf("(_ bv%d %d)", u, s.bits)
}

func (t *translator) litSort(e ast.Expr, hint *sort) sort {
	if hint != nil && !hint.isBool {
		return *hint
	}
	if ty, ok := t.info.ExprTypes[e]; ok {
		if s, why := sortOf(ty); why == "" && !s.isBool {
			return s
		}
	}
	return sort{bits: 64, signed: true}
}

// expr translates an expression. hint is the sort a literal takes when it
// stands by itself, as an untyped constant does beside a typed value.
func (t *translator) expr(e ast.Expr, env scope, hint *sort) (val, error) {
	switch e := e.(type) {
	case *ast.IntLit:
		s := t.litSort(e, hint)
		return val{bvLit(e.Value, s), s}, nil
	case *ast.BoolLit:
		return val{fmt.Sprintf("%t", e.Value), boolSort}, nil
	case *ast.ResultExpr:
		v, ok := env[resultKey]
		if !ok {
			return val{}, unsup("the returned value is used where there is none")
		}
		return v, nil
	case *ast.Ident:
		v, ok := env[e.Name]
		if !ok {
			return val{}, unsup("the name %s is not a parameter or a local (%s)", e.Name, "a constant or a function value is not supported")
		}
		return v, nil
	case *ast.UnaryExpr:
		if e.Op == token.MINUS {
			if lit, ok := e.Right.(*ast.IntLit); ok {
				s := t.litSort(lit, hint)
				return val{bvLit(-lit.Value, s), s}, nil
			}
			r, err := t.expr(e.Right, env, hint)
			if err != nil {
				return val{}, err
			}
			if r.sort.isBool {
				return val{}, unsup("a bool cannot be negated with -")
			}
			return val{fmt.Sprintf("(bvneg %s)", r.term), r.sort}, nil
		}
		r, err := t.expr(e.Right, env, &boolSort)
		if err != nil {
			return val{}, err
		}
		return val{fmt.Sprintf("(not %s)", r.term), boolSort}, nil
	case *ast.BinaryExpr:
		return t.binary(e, env, hint)
	case *ast.CallExpr:
		return t.call(e, env)
	case *ast.MatchExpr:
		return t.match(e, env, hint)
	case *ast.FloatLit:
		return val{}, unsup("it uses a float")
	case *ast.StringLit:
		return val{}, unsup("it uses a string")
	case *ast.ListLit:
		return val{}, unsup("it uses a list")
	case *ast.MapLit:
		return val{}, unsup("it uses a basket (dict)")
	case *ast.LambdaExpr:
		return val{}, unsup("it uses a lambda (paw)")
	}
	return val{}, unsup("the expression %s is not supported", ast.ExprString(e))
}

func (t *translator) binary(e *ast.BinaryExpr, env scope, hint *sort) (val, error) {
	switch e.Op {
	case token.AND, token.OR:
		l, err := t.expr(e.Left, env, &boolSort)
		if err != nil {
			return val{}, err
		}
		// The right side is reached only when the left does not decide it.
		saved := t.pc
		if e.Op == token.AND {
			t.pc = and(saved, l.term)
		} else {
			t.pc = and(saved, fmt.Sprintf("(not %s)", l.term))
		}
		r, err := t.expr(e.Right, env, &boolSort)
		t.pc = saved
		if err != nil {
			return val{}, err
		}
		op := "and"
		if e.Op == token.OR {
			op = "or"
		}
		return val{fmt.Sprintf("(%s %s %s)", op, l.term, r.term), boolSort}, nil
	}

	// A literal takes the sort of the operand beside it, so that one is
	// translated first.
	var l, r val
	var err error
	if isLiteral(e.Left) && !isLiteral(e.Right) {
		if r, err = t.expr(e.Right, env, nil); err != nil {
			return val{}, err
		}
		if l, err = t.expr(e.Left, env, &r.sort); err != nil {
			return val{}, err
		}
	} else {
		var h *sort
		switch e.Op {
		case token.PLUS, token.MINUS, token.STAR, token.SLASH, token.PERCENT:
			h = hint
		}
		if l, err = t.expr(e.Left, env, h); err != nil {
			return val{}, err
		}
		if r, err = t.expr(e.Right, env, &l.sort); err != nil {
			return val{}, err
		}
	}
	if l.sort != r.sort {
		return val{}, unsup("the operands of %s have different types", ast.ExprString(e))
	}
	s := l.sort

	switch e.Op {
	case token.EQ:
		return val{fmt.Sprintf("(= %s %s)", l.term, r.term), boolSort}, nil
	case token.NEQ:
		return val{fmt.Sprintf("(not (= %s %s))", l.term, r.term), boolSort}, nil
	}
	if s.isBool {
		return val{}, unsup("the operator in %s does not apply to bools", ast.ExprString(e))
	}
	pick := func(signed, unsigned string) string {
		if s.signed {
			return signed
		}
		return unsigned
	}
	cmp := map[token.TokenType][2]string{
		token.LT: {"bvslt", "bvult"}, token.GT: {"bvsgt", "bvugt"},
		token.LTE: {"bvsle", "bvule"}, token.GTE: {"bvsge", "bvuge"},
	}
	if ops, ok := cmp[e.Op]; ok {
		return val{fmt.Sprintf("(%s %s %s)", pick(ops[0], ops[1]), l.term, r.term), boolSort}, nil
	}
	switch e.Op {
	case token.PLUS:
		return val{fmt.Sprintf("(bvadd %s %s)", l.term, r.term), s}, nil
	case token.MINUS:
		return val{fmt.Sprintf("(bvsub %s %s)", l.term, r.term), s}, nil
	case token.STAR:
		return val{fmt.Sprintf("(bvmul %s %s)", l.term, r.term), s}, nil
	case token.SLASH, token.PERCENT:
		// Dividing by zero is a failure at run time, so it is something to
		// prove cannot happen, wherever the division is reached.
		if !t.inContract {
			t.pendings = append(t.pendings, pending{
				kind: "divisor", desc: fmt.Sprintf("the divisor in %s is not zero", ast.ExprString(e)),
				goal:   and(t.pc, fmt.Sprintf("(= %s %s)", r.term, bvLit(0, s))),
				assume: t.assume,
			})
		}
		op := pick("bvsdiv", "bvudiv")
		if e.Op == token.PERCENT {
			op = pick("bvsrem", "bvurem")
		}
		return val{fmt.Sprintf("(%s %s %s)", op, l.term, r.term), s}, nil
	}
	return val{}, unsup("the operator in %s is not supported", ast.ExprString(e))
}

// call replaces a call of another pure function by that function's contract:
// what it requires is proved at the call, what it ensures is assumed of the
// value it returns. Its body is never read, so a callee's own proof is all it
// takes to rely on it.
func (t *translator) call(e *ast.CallExpr, env scope) (val, error) {
	id, ok := e.Fn.(*ast.Ident)
	if !ok {
		return val{}, unsup("a call of %s is not supported", ast.ExprString(e.Fn))
	}
	callee, ok := t.prog[id.Name]
	if !ok || !t.info.FuncRefs[id] {
		return val{}, unsup("it calls %s, which is not a function it can look through (builtins are not supported)", id.Name)
	}
	if callee == t.fn {
		return val{}, unsup("it calls itself (recursion)")
	}
	if callee.Effect {
		return val{}, unsup("it calls %s, which has side effects", id.Name)
	}
	ft, ok := t.info.FuncTypes[callee.Name]
	if !ok || len(e.Args) != len(callee.Params) {
		return val{}, unsup("the call %s is not fully applied", ast.ExprString(e))
	}
	ret, why := sortOf(ft.Return)
	if why != "" {
		return val{}, unsup("the result of %s: %s", callee.Name, why)
	}

	cenv := scope{}
	for i, p := range callee.Params {
		ps, why := sortOf(ft.Params[i])
		if why != "" {
			return val{}, unsup("parameter %s of %s: %s", p.Name, callee.Name, why)
		}
		a, err := t.expr(e.Args[i], env, &ps)
		if err != nil {
			return val{}, err
		}
		name := t.fresh(callee.Name + "_" + p.Name)
		t.defs = append(t.defs, fmt.Sprintf("(define-fun %s () %s %s)", name, ps.smt(), a.term))
		cenv[p.Name] = val{name, ps}
	}

	saved := t.inContract
	t.inContract = true
	defer func() { t.inContract = saved }()

	if !contains(t.calls, callee.Name) {
		t.calls = append(t.calls, callee.Name)
	}
	// The callee is marked once its arguments are read, so half(half(n)) is
	// two calls, and before any of its clauses, so that a requires or an
	// ensures that comes back to it is refused rather than read for ever.
	if t.active[callee.Name] {
		return val{}, unsup("the contract of %s depends on itself", callee.Name)
	}
	t.active[callee.Name] = true
	defer delete(t.active, callee.Name)

	var holds []string
	for _, r := range callee.Requires {
		rv, err := t.expr(r, cenv, &boolSort)
		if err != nil {
			return val{}, err
		}
		holds = append(holds, rv.term)
		if !saved {
			t.pendings = append(t.pendings, pending{
				kind: "call", desc: fmt.Sprintf("the call %s satisfies requires %s of %s", ast.ExprString(e), ast.ExprString(r), callee.Name),
				goal:   and(t.pc, fmt.Sprintf("(not %s)", rv.term)),
				assume: t.assume,
			})
		}
	}
	retName := t.fresh(callee.Name + "_result")
	t.decls = append(t.decls, fmt.Sprintf("(declare-const %s %s)", retName, ret.smt()))
	cenv = cenv.with(resultKey, val{retName, ret})
	for _, en := range callee.Ensures {
		ev, err := t.expr(en, cenv, &boolSort)
		if err != nil {
			return val{}, err
		}
		t.assumptions = append(t.assumptions, fmt.Sprintf("(=> %s %s)", and(append([]string{t.pc}, holds...)...), ev.term))
	}
	return val{retName, ret}, nil
}

// fits reports whether an integer literal bound, written in a pattern, is a
// value the sort of what is matched can hold. It is compared with exactly at
// run time, where a bit vector would wrap it into range, so a bound that does
// not fit is refused rather than narrowed.
func fits(e ast.Expr, s sort) bool {
	var v int64
	neg := false
	switch e := e.(type) {
	case *ast.IntLit:
		v = e.Value
	case *ast.UnaryExpr:
		lit, ok := e.Right.(*ast.IntLit)
		if !ok || e.Op != token.MINUS {
			// -(-128) is 128 at run time and -128 in eight bits.
			return s.isBool
		}
		v, neg = lit.Value, true
	default:
		return true
	}
	if s.isBool {
		return true
	}
	if neg {
		if !s.signed {
			return v == 0
		}
		return s.bits == 64 || v <= int64(1)<<(s.bits-1)
	}
	if s.bits == 64 {
		return !s.signed || v >= 0
	}
	if s.signed {
		return v < int64(1)<<(s.bits-1)
	}
	return v < int64(1)<<s.bits
}

// match translates a peek over a number or a bool whose arms are literals,
// ranges or `_`, and whose last arm matches everything. An arm is reached only
// when no earlier one was.
func (t *translator) match(e *ast.MatchExpr, env scope, hint *sort) (val, error) {
	subj, err := t.expr(e.Subject, env, nil)
	if err != nil {
		return val{}, err
	}
	type arm struct {
		cond string
		body val
	}
	var arms []arm
	saved := t.pc
	defer func() { t.pc = saved }()
	notBefore := "true"
	for _, a := range e.Arms {
		var cond string
		// The pattern is reached when no earlier arm was taken.
		t.pc = and(saved, notBefore)
		switch p := a.Pattern.(type) {
		case *ast.WildcardPattern:
			cond = "true"
		case *ast.LiteralPattern:
			if !fits(p.Value, subj.sort) {
				return val{}, unsup("a peek pattern %s does not fit the type of what is matched", ast.ExprString(p.Value))
			}
			lit, err := t.expr(p.Value, env, &subj.sort)
			if err != nil {
				return val{}, err
			}
			cond = fmt.Sprintf("(= %s %s)", subj.term, lit.term)
		case *ast.RangePattern:
			if !fits(p.Low, subj.sort) || !fits(p.High, subj.sort) {
				return val{}, unsup("a peek range %s..%s has a bound that does not fit the type of what is matched", ast.ExprString(p.Low), ast.ExprString(p.High))
			}
			lo, err := t.expr(p.Low, env, &subj.sort)
			if err != nil {
				return val{}, err
			}
			hi, err := t.expr(p.High, env, &subj.sort)
			if err != nil {
				return val{}, err
			}
			ge, le := "bvuge", "bvule"
			if subj.sort.signed {
				ge, le = "bvsge", "bvsle"
			}
			cond = fmt.Sprintf("(and (%s %s %s) (%s %s %s))", ge, subj.term, lo.term, le, subj.term, hi.term)
		case *ast.TuplePattern:
			return val{}, unsup("a tuple pattern is not supported: tuples are not something a contract can say")
		default:
			return val{}, unsup("a peek pattern (%T) that is not a literal, a range or _ is not supported", a.Pattern)
		}
		if a.Guard != nil {
			// The guard is tested once its own pattern has matched.
			t.pc = and(saved, notBefore, cond)
			g, err := t.expr(a.Guard, env, &boolSort)
			if err != nil {
				return val{}, err
			}
			cond = and(cond, g.term)
		}
		t.pc = and(saved, notBefore, cond)
		body, err := t.expr(a.Body, env, hint)
		if err != nil {
			return val{}, err
		}
		arms = append(arms, arm{cond, body})
		notBefore = and(notBefore, fmt.Sprintf("(not %s)", cond))
	}
	if len(arms) == 0 || arms[len(arms)-1].cond != "true" {
		return val{}, unsup("its peek must end with an arm that matches everything (_)")
	}
	out := arms[len(arms)-1].body
	for i := len(arms) - 2; i >= 0; i-- {
		out = val{fmt.Sprintf("(ite %s %s %s)", arms[i].cond, arms[i].body.term, out.term), out.sort}
	}
	return out, nil
}

func contains(xs []string, x string) bool {
	return slices.Contains(xs, x)
}
