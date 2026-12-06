package leanexport

import (
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/types"
)

// boundVar is a name a pattern binds and its Lean type, "" when unknown.
type boundVar struct {
	name, typ string
}

// typeOf answers the Lean type the checker gave an expression, or "".
func (t *fnTranslator) typeOf(e ast.Expr) string {
	ty, ok := t.e.info.ExprTypes[e]
	if !ok {
		return ""
	}
	lt, why := leanType(ty)
	if why != "" {
		return ""
	}
	return lt
}

// bind puts the names a pattern binds in scope, and answers how to take them
// out again.
func (t *fnTranslator) bind(vars []boundVar) (restore func()) {
	type saved struct {
		typ string
		had bool
	}
	prev := make([]saved, len(vars))
	for i, v := range vars {
		typ, had := t.vars[v.name]
		prev[i] = saved{typ, had}
	}
	for _, v := range vars {
		t.vars[v.name] = v.typ
	}
	return func() {
		for i := len(vars) - 1; i >= 0; i-- {
			if prev[i].had {
				t.vars[vars[i].name] = prev[i].typ
			} else {
				delete(t.vars, vars[i].name)
			}
		}
	}
}

// leanPattern writes a pattern that takes a list or a tuple apart as a Lean
// pattern, and answers the names it binds. ty is the type of what is matched,
// nil when unknown. consHead says whether the pattern is the left operand of
// ::, where a pattern that is itself a :: needs parentheses.
func (t *fnTranslator) leanPattern(p ast.Pattern, ty types.Type, consHead bool) (string, []boundVar, *unsupported) {
	switch p := p.(type) {
	case *ast.WildcardPattern:
		return "_", nil, nil
	case *ast.BindPattern:
		lt := ""
		if ty != nil {
			lt, _ = leanType(ty)
		}
		return name(p.Name), []boundVar{{p.Name, lt}}, nil
	case *ast.LiteralPattern:
		// A name in a pattern is compared with the value in Meow, where Lean
		// would bind it; only a literal is a Lean pattern.
		if !isLeanLiteral(p.Value) {
			return "", nil, unsup("a value compared in a peek that takes a list or a tuple apart (%s) is not supported", ast.ExprString(p.Value))
		}
		if ty != nil {
			if lt, why := leanType(ty); why == "" && !fitsLean(p.Value, lt) {
				return "", nil, unsup("a pattern %s does not fit the type %s of what is matched", ast.ExprString(p.Value), lt)
			}
		}
		s, _, err := t.expr(p.Value, 0)
		return s, nil, err
	case *ast.RangePattern:
		return "", nil, unsup("a range inside a list or tuple pattern (%s..%s) is not supported", ast.ExprString(p.Low), ast.ExprString(p.High))
	case *ast.TuplePattern:
		var elemTypes []types.Type
		if tt, ok := types.Unwrap(ty).(types.TupleType); ok && len(tt.Elems) == len(p.Elems) {
			elemTypes = tt.Elems
		}
		parts := make([]string, len(p.Elems))
		var binds []boundVar
		for i, el := range p.Elems {
			var et types.Type
			if elemTypes != nil {
				et = elemTypes[i]
			}
			s, bs, err := t.leanPattern(el, et, false)
			if err != nil {
				return "", nil, err
			}
			parts[i] = s
			binds = append(binds, bs...)
		}
		return "(" + strings.Join(parts, ", ") + ")", binds, nil
	case *ast.ListPattern:
		var elem types.Type
		if lt, ok := types.Unwrap(ty).(types.ListType); ok {
			elem = lt.Elem
		}
		parts := make([]string, len(p.Elems))
		var binds []boundVar
		for i, el := range p.Elems {
			s, bs, err := t.leanPattern(el, elem, p.Rest != nil)
			if err != nil {
				return "", nil, err
			}
			parts[i] = s
			binds = append(binds, bs...)
		}
		if p.Rest == nil {
			return "[" + strings.Join(parts, ", ") + "]", binds, nil
		}
		rest, bs, err := t.leanPattern(p.Rest, ty, false)
		if err != nil {
			return "", nil, err
		}
		binds = append(binds, bs...)
		s := strings.Join(append(parts, rest), " :: ")
		if consHead && len(parts) > 0 {
			s = "(" + s + ")"
		}
		return s, binds, nil
	}
	return "", nil, unsup("a pattern (%T) inside a list or tuple pattern is not supported", p)
}

// takesApart reports whether a peek takes a list or a tuple apart, which is
// written as a Lean match on the structure.
func takesApart(e *ast.MatchExpr) bool {
	for _, a := range e.Arms {
		switch a.Pattern.(type) {
		case *ast.ListPattern, *ast.TuplePattern:
			return true
		}
	}
	return false
}

// structuredArm is one arm of a peek that takes its subject apart, written.
type structuredArm struct {
	pat   string
	shape shape
	guard string
	body  string
}

// structuredMatch writes a peek that takes a list or a tuple apart as a Lean
// match. A guard is not a Lean pattern: the arm tests it, and when it fails the
// arms that could still match are tried in a match of their own. An arm that
// an earlier one already covers is left out, as Lean refuses it as redundant;
// one that only a guarded arm covers is still tried after that arm's guard.
//
// A parameter or a local is matched by name, so that recursion on what the
// pattern takes off it is structural and Lean sees it end.
func (t *fnTranslator) structuredMatch(e *ast.MatchExpr, parent int) (term, typ string, bad *unsupported) {
	subjType := t.e.info.ExprTypes[e.Subject]
	subj, _, err := t.expr(e.Subject, 0)
	if err != nil {
		return "", "", err
	}
	prefix := ""
	if !t.matchedByName(e) {
		binder := "__s"
		for t.nameTaken(binder) {
			binder += "_"
		}
		prefix = fmt.Sprintf("let %s := %s\n", binder, subj)
		subj = binder
	}

	arms := make([]structuredArm, len(e.Arms))
	for i, a := range e.Arms {
		pat, binds, perr := t.leanPattern(a.Pattern, subjType, false)
		if perr != nil {
			return "", "", perr
		}
		restore := t.bind(binds)
		var guard string
		var aerr *unsupported
		if a.Guard != nil {
			guard, _, aerr = t.expr(a.Guard, 0)
		}
		var body, bt string
		if aerr == nil {
			body, bt, aerr = t.expr(a.Body, 1)
		}
		restore()
		if aerr != nil {
			return "", "", aerr
		}
		if typ == "" {
			typ = bt
		}
		arms[i] = structuredArm{pat: pat, shape: shapeOf(a.Pattern), guard: guard, body: body}
	}

	all := make([]int, len(arms))
	for i := range all {
		all[i] = i
	}
	s, err := renderArms(subj, arms, all)
	if err != nil {
		return "", "", err
	}
	s = prefix + s
	if parent > 0 {
		s = "(" + s + ")"
	}
	return s, typ, nil
}

// matchedByName reports whether the peek's subject is a name the match can
// test directly: a parameter or a local that no guarded arm hides, since the
// arms tried after a failed guard test it again.
func (t *fnTranslator) matchedByName(e *ast.MatchExpr) bool {
	id, ok := e.Subject.(*ast.Ident)
	if !ok {
		return false
	}
	if _, bound := t.vars[id.Name]; !bound {
		return false
	}
	for _, a := range e.Arms {
		if a.Guard == nil {
			continue
		}
		for _, b := range ast.PatternBindings(a.Pattern) {
			if b.Name == id.Name {
				return false
			}
		}
	}
	return true
}

// renderArms writes the arms in order as a Lean match on subj.
func renderArms(subj string, arms []structuredArm, order []int) (string, *unsupported) {
	var b strings.Builder
	fmt.Fprintf(&b, "match %s with", subj)
	var seen [][]shape
	for k, i := range order {
		a := arms[i]
		if !useful(seen, []shape{a.shape}) {
			continue
		}
		seen = append(seen, []shape{a.shape})
		body := a.body
		if a.guard != "" {
			// The arms before this one that have no guard did not match, so
			// trying them again changes nothing; they are there so that Lean
			// sees the inner match cover every value.
			var rest []int
			for _, j := range order[:k] {
				if arms[j].guard == "" {
					rest = append(rest, j)
				}
			}
			rest = append(rest, order[k+1:]...)
			inner, err := renderArms(subj, arms, rest)
			if err != nil {
				return "", err
			}
			body = fmt.Sprintf("if %s then %s else (%s)", a.guard, body, inner)
		}
		fmt.Fprintf(&b, "\n| %s => %s", a.pat, indentAfterFirst(body))
	}
	if useful(seen, []shape{wild}) {
		return "", unsup("its peek does not cover every value without its guards")
	}
	return b.String(), nil
}

// indentAfterFirst indents every line of s but the first.
func indentAfterFirst(s string) string {
	first, rest, ok := strings.Cut(s, "\n")
	if !ok {
		return s
	}
	return first + "\n" + indent(rest)
}

// --- Coverage ---
//
// Lean refuses a match that leaves a value out and an arm that can never be
// taken, so the arms written have to be exactly those that can be. A pattern is
// reduced to its shape — which constructors it names, and where it takes
// anything — and the question asked of a run of shapes is the usual one: is
// there a value this pattern matches that none of the earlier ones does?

// shape is a pattern reduced to the constructors it names. A list is built
// from nil and cons, a tuple from one constructor per size, a bool from true
// and false; a number or a string literal is a constructor of a type no list
// of them covers.
type shape struct {
	wild bool
	ctor string
	args []shape
}

var wild = shape{wild: true}

func shapeOf(p ast.Pattern) shape {
	switch p := p.(type) {
	case *ast.LiteralPattern:
		if b, ok := p.Value.(*ast.BoolLit); ok {
			return shape{ctor: fmt.Sprintf("%t", b.Value)}
		}
		return shape{ctor: "lit " + ast.ExprString(p.Value)}
	case *ast.TuplePattern:
		args := make([]shape, len(p.Elems))
		for i, el := range p.Elems {
			args[i] = shapeOf(el)
		}
		return shape{ctor: fmt.Sprintf("tuple %d", len(p.Elems)), args: args}
	case *ast.ListPattern:
		tail := shape{ctor: "nil"}
		if p.Rest != nil {
			tail = wild
		}
		for i := len(p.Elems) - 1; i >= 0; i-- {
			tail = shape{ctor: "cons", args: []shape{shapeOf(p.Elems[i]), tail}}
		}
		return tail
	}
	return wild
}

// family answers every constructor of the type the shape's constructor
// builds, with how many fields each has, and nil when no list of constructors
// covers the type.
func family(s shape) map[string]int {
	switch {
	case s.ctor == "nil" || s.ctor == "cons":
		return map[string]int{"nil": 0, "cons": 2}
	case s.ctor == "true" || s.ctor == "false":
		return map[string]int{"true": 0, "false": 0}
	case strings.HasPrefix(s.ctor, "tuple "):
		return map[string]int{s.ctor: len(s.args)}
	}
	return nil
}

// useful reports whether some value matches q and no row of rows.
func useful(rows [][]shape, q []shape) bool {
	if len(q) == 0 {
		return len(rows) == 0
	}
	head := q[0]
	if !head.wild {
		return useful(specialize(rows, head.ctor, len(head.args)), append(append([]shape{}, head.args...), q[1:]...))
	}
	named := map[string]bool{}
	var fam map[string]int
	for _, r := range rows {
		if !r[0].wild {
			named[r[0].ctor] = true
			fam = family(r[0])
		}
	}
	if fam != nil && len(named) == len(fam) {
		for c, n := range fam {
			wilds := make([]shape, n)
			for i := range wilds {
				wilds[i] = wild
			}
			if useful(specialize(rows, c, n), append(wilds, q[1:]...)) {
				return true
			}
		}
		return false
	}
	var rest [][]shape
	for _, r := range rows {
		if r[0].wild {
			rest = append(rest, r[1:])
		}
	}
	return useful(rest, q[1:])
}

// specialize keeps the rows that can match a value built by ctor, with that
// value's fields in place of it.
func specialize(rows [][]shape, ctor string, arity int) [][]shape {
	var out [][]shape
	for _, r := range rows {
		switch {
		case r[0].wild:
			row := make([]shape, arity, arity+len(r)-1)
			for i := range row {
				row[i] = wild
			}
			out = append(out, append(row, r[1:]...))
		case r[0].ctor == ctor:
			out = append(out, append(append([]shape{}, r[0].args...), r[1:]...))
		}
	}
	return out
}
