package linter

import (
	"github.com/135yshr/meow/pkg/ast"
)

// UnreachableArmRule reports an arm of a peek that no value can reach, because
// the arms before it already take every value: an unguarded _ , or every
// variant of a sum kitty, or both bools. A peek has to cover what it is given,
// so an arm written after that is dead weight, and often a sign that an arm
// before it was meant to be narrower.
//
// An arm with a guard covers nothing for certain, so it never closes a peek.
// Only an arm that takes a whole variant counts toward a sum: Some(x) does and
// Some(1) does not.
type UnreachableArmRule struct{}

func (r *UnreachableArmRule) Name() string { return "unreachable-arm" }

func (r *UnreachableArmRule) Check(prog *ast.Program, report func(Diagnostic)) {
	// variant name → the sum it belongs to, and each sum's variants.
	sumOf := map[string]string{}
	variants := map[string][]string{}
	for _, stmt := range prog.Stmts {
		if k, ok := stmt.(*ast.KittyStmt); ok && k.IsSum() {
			for _, v := range k.Variants {
				sumOf[v.Name] = k.Name
				variants[k.Name] = append(variants[k.Name], v.Name)
			}
		}
	}
	for node := range ast.Preorder(prog) {
		m, ok := node.(*ast.MatchExpr)
		if !ok {
			continue
		}
		r.checkMatch(m, sumOf, variants, report)
	}
}

func (r *UnreachableArmRule) checkMatch(m *ast.MatchExpr, sumOf map[string]string, variants map[string][]string, report func(Diagnostic)) {
	covered := map[string]bool{}
	closed := false
	lists := listCover{minRest: -1, exact: map[int]bool{}}
	var tuples []ast.Pattern
	for _, arm := range m.Arms {
		name := armCovers(arm, sumOf)
		if tp, ok := arm.Pattern.(*ast.TuplePattern); ok && !closed {
			for _, before := range tuples {
				if subsumes(before, tp) {
					report(Diagnostic{
						Pos:      arm.Pattern.Pos(),
						Severity: Warning,
						Rule:     r.Name(),
						Message:  "this arm is never reached: an arm before it already takes every tuple it matches",
					})
					return
				}
			}
			if arm.Guard == nil {
				tuples = append(tuples, tp)
			}
			continue
		}
		if lp, ok := arm.Pattern.(*ast.ListPattern); ok && arm.Guard == nil && !closed && takesWholeElems(lp) {
			if lists.covers(lp) {
				report(Diagnostic{
					Pos:      arm.Pattern.Pos(),
					Severity: Warning,
					Rule:     r.Name(),
					Message:  "this arm is never reached: the list shapes before it already cover every list it matches",
				})
				return
			}
			lists.add(lp)
			closed = lists.whole()
			continue
		}
		switch {
		case closed:
			report(Diagnostic{
				Pos:      arm.Pattern.Pos(),
				Severity: Warning,
				Rule:     r.Name(),
				Message:  "this arm is never reached: the arms before it already cover every value",
			})
			return
		case arm.Guard != nil:
			continue
		case name == "_":
			closed = true
		case name != "":
			if covered[name] {
				report(Diagnostic{
					Pos:      arm.Pattern.Pos(),
					Severity: Warning,
					Rule:     r.Name(),
					Message:  "this arm is never reached: " + name + " is already covered by an arm before it",
				})
				return
			}
			covered[name] = true
			if all := wholeSet(name, sumOf, variants); all != nil {
				closed = true
				for _, v := range all {
					if !covered[v] {
						closed = false
					}
				}
			}
		}
	}
}

// subsumes reports whether every value that b matches is matched by a as well:
// a name or _ takes anything, and two patterns of the same shape take what
// their parts take. It is conservative: when it cannot tell, it says no, so it
// never calls a reachable arm dead.
func subsumes(a, b ast.Pattern) bool {
	switch p := a.(type) {
	case *ast.WildcardPattern, *ast.BindPattern:
		return true
	case *ast.TuplePattern:
		q, ok := b.(*ast.TuplePattern)
		if !ok || len(p.Elems) != len(q.Elems) {
			return false
		}
		for i := range p.Elems {
			if !subsumes(p.Elems[i], q.Elems[i]) {
				return false
			}
		}
		return true
	case *ast.ConstructorPattern:
		q, ok := b.(*ast.ConstructorPattern)
		if !ok || p.Name != q.Name || len(p.Args) != len(q.Args) {
			return false
		}
		for i := range p.Args {
			if !subsumes(p.Args[i], q.Args[i]) {
				return false
			}
		}
		return true
	case *ast.LiteralPattern:
		q, ok := b.(*ast.LiteralPattern)
		return ok && sameLiteral(p.Value, q.Value)
	}
	return false
}

// sameLiteral reports whether two pattern values are the same literal or the
// same name.
func sameLiteral(a, b ast.Expr) bool {
	switch x := a.(type) {
	case *ast.IntLit:
		y, ok := b.(*ast.IntLit)
		return ok && x.Value == y.Value
	case *ast.UIntLit:
		y, ok := b.(*ast.UIntLit)
		return ok && x.Value == y.Value
	case *ast.StringLit:
		y, ok := b.(*ast.StringLit)
		return ok && x.Value == y.Value
	case *ast.BoolLit:
		y, ok := b.(*ast.BoolLit)
		return ok && x.Value == y.Value
	case *ast.Ident:
		y, ok := b.(*ast.Ident)
		return ok && x.Name == y.Name
	}
	return false
}

// wholeSet answers every value of the kind that name is one of: the variants
// of its sum, or both bools.
func wholeSet(name string, sumOf map[string]string, variants map[string][]string) []string {
	switch name {
	case "true", "false":
		return []string{"true", "false"}
	}
	if sum, ok := sumOf[name]; ok {
		return variants[sum]
	}
	return nil
}

// armCovers names what an unguarded-or-not arm takes whole: "_" for a pattern
// that matches anything, a variant's or a bool's name for one that takes all of
// that and nothing narrower, and "" for a pattern that may leave values out.
func armCovers(arm ast.MatchArm, sumOf map[string]string) string {
	switch p := arm.Pattern.(type) {
	case *ast.WildcardPattern, *ast.BindPattern:
		return "_"
	case *ast.ConstructorPattern:
		for _, a := range p.Args {
			switch a.(type) {
			case *ast.WildcardPattern, *ast.BindPattern:
			default:
				return ""
			}
		}
		return p.Name
	case *ast.LiteralPattern:
		switch v := p.Value.(type) {
		case *ast.BoolLit:
			if v.Value {
				return "true"
			}
			return "false"
		case *ast.Ident:
			// A name is a variant only when a sum kitty declares it; any other
			// is a value to compare with, which takes only that value.
			if _, ok := sumOf[v.Name]; ok {
				return v.Name
			}
		}
	}
	return ""
}

// takesWholeElems reports whether a list pattern names its elements without
// narrowing them: only _ and names, so it matches every list of its length.
func takesWholeElems(lp *ast.ListPattern) bool {
	for _, e := range lp.Elems {
		switch e.(type) {
		case *ast.WildcardPattern, *ast.BindPattern:
		default:
			return false
		}
	}
	return true
}

// listCover is which lists the arms of a peek have taken whole so far: the
// lists of each exact length named, and every list from minRest on (-1 when no
// arm has a rest).
type listCover struct {
	minRest int
	exact   map[int]bool
}

// covers reports whether every list lp matches is already taken.
func (l *listCover) covers(lp *ast.ListPattern) bool {
	k := len(lp.Elems)
	if l.minRest >= 0 && k >= l.minRest {
		return true
	}
	return lp.Rest == nil && l.exact[k]
}

func (l *listCover) add(lp *ast.ListPattern) {
	k := len(lp.Elems)
	if lp.Rest == nil {
		l.exact[k] = true
		return
	}
	if l.minRest < 0 || k < l.minRest {
		l.minRest = k
	}
}

// whole reports whether every list is taken: each length below the shortest
// rest is named, and the rest takes the others.
func (l *listCover) whole() bool {
	if l.minRest < 0 {
		return false
	}
	for i := range l.minRest {
		if !l.exact[i] {
			return false
		}
	}
	return true
}
