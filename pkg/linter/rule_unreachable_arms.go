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
	for _, arm := range m.Arms {
		name := armCovers(arm, sumOf)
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
