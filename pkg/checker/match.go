package checker

import (
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// inferMatch checks a peek expression and answers the type its arms agree on.
//
// Each arm gets a scope of its own, holding what its pattern binds, so that a
// name bound by Some(x) is visible in that arm's guard and body and nowhere
// else. When the arms take apart a sum kitty, the peek must cover every
// variant of it.
func (c *Checker) inferMatch(e *ast.MatchExpr) types.Type {
	subjectType := c.completeType(types.Unwrap(c.inferExpr(e.Subject)))
	var armType types.Type
	for _, arm := range e.Arms {
		c.pushScope()
		c.checkPattern(arm.Pattern, subjectType)
		if arm.Guard != nil {
			gt := types.Unwrap(c.inferExpr(arm.Guard))
			if !types.IsAny(gt) {
				if _, ok := gt.(types.BoolType); !ok {
					c.addError(arm.Guard.Pos(), "Guard must be bool, got %s", gt)
				}
			}
		}
		t := c.inferExpr(arm.Body)
		c.popScope()
		if armType == nil {
			armType = t
			continue
		}
		if !types.IsAny(armType) && !types.IsAny(t) && !armType.Equals(t) {
			c.addError(e.Token.Pos, "Match arms have inconsistent types: %s vs %s", armType, t)
			armType = types.AnyType{}
		}
	}
	if _, ok := subjectType.(types.SumType); !ok {
		// Nothing says what the subject is, so the first variant an arm names
		// does: every other arm has to take apart the same sum.
		var first types.Type
		for _, arm := range e.Arms {
			name, _, ok := c.patternConstructor(arm.Pattern)
			if !ok {
				continue
			}
			sum, isVariant := c.info.VariantSum[name]
			if !isVariant {
				continue
			}
			if first == nil {
				first = c.info.SumTypes[sum]
				continue
			}
			c.checkVariantOf(name, arm.Pattern.Pos(), first)
		}
	}
	c.checkExhaustive(e, subjectType)
	if armType != nil {
		return armType
	}
	return types.AnyType{}
}

// checkPattern checks a pattern against the type of what it is matched
// against, and defines the names it binds in the current scope.
func (c *Checker) checkPattern(pat ast.Pattern, want types.Type) {
	switch p := pat.(type) {
	case *ast.LiteralPattern:
		// A pattern is an expression, and one naming something is a
		// reference like any other. Walking it here is what records which
		// declaration that name reaches, which the purity check reads.
		c.inferExpr(p.Value)
		if ident, ok := p.Value.(*ast.Ident); ok && c.info.VariantRefs[ident] {
			c.checkVariantOf(ident.Name, ident.Token.Pos, want)
		}
	case *ast.RangePattern:
		c.inferExpr(p.Low)
		c.inferExpr(p.High)
	case *ast.BindPattern:
		if c.scopes[len(c.scopes)-1][p.Name] != nil {
			c.addError(p.Token.Pos, "%s is bound twice in one pattern", p.Name)
		}
		c.define(p.Name, want)
	case *ast.ConstructorPattern:
		c.checkConstructorPattern(p, want)
	}
}

func (c *Checker) checkConstructorPattern(p *ast.ConstructorPattern, want types.Type) {
	var fields []types.KittyFieldType
	if kt, ok := c.info.KittyTypes[p.Name]; ok {
		fields = kt.Fields
		c.checkVariantOf(p.Name, p.Token.Pos, want)
	} else if ct, ok := c.info.CollarTypes[p.Name]; ok {
		fields = []types.KittyFieldType{{Name: "value", Type: ct.Underlying}}
		c.checkVariantOf(p.Name, p.Token.Pos, want)
	} else {
		c.addError(p.Token.Pos, "%s in a pattern is not a kitty, collar or variant", p.Name)
		for _, a := range p.Args {
			c.checkPattern(a, types.AnyType{})
		}
		return
	}
	if len(p.Args) != len(fields) {
		c.addError(p.Token.Pos, "%s has %d field(s) but the pattern gives %d", p.Name, len(fields), len(p.Args))
	}
	for i, a := range p.Args {
		var ft types.Type = types.AnyType{}
		if i < len(fields) {
			ft = c.completeType(types.Unwrap(fields[i].Type))
		}
		c.checkPattern(a, ft)
	}
}

// checkVariantOf reports a variant used where a value of another sum kitty is
// being matched.
func (c *Checker) checkVariantOf(name string, pos token.Position, want types.Type) {
	st, ok := types.Unwrap(want).(types.SumType)
	if !ok {
		return
	}
	sum, isVariant := c.info.VariantSum[name]
	switch {
	case !isVariant:
		// A kitty or a collar can never be a value of a sum.
		c.addError(pos, "%s is not a variant of %s, so this arm can never match", name, st.Name)
	case sum != st.Name:
		c.addError(pos, "%s is a variant of %s, not of %s", name, sum, st.Name)
	}
}

// inferSumMember answers a field or method read off a value known only as a
// sum kitty. A field that some variant lacks cannot be read safely, so only a
// field every variant carries is one; peek is how the others are reached.
func (c *Checker) inferSumMember(e *ast.MemberExpr, st types.SumType) types.Type {
	if methods, ok := c.info.LearnImpls[st.Name]; ok {
		if ft, ok := methods[e.Member]; ok {
			return ft
		}
	}
	var fieldType types.Type
	for _, v := range st.Variants {
		found := false
		for _, f := range v.Fields {
			if f.Name != e.Member {
				continue
			}
			found = true
			if fieldType == nil {
				fieldType = f.Type
			} else if !fieldType.Equals(f.Type) {
				fieldType = types.AnyType{}
			}
		}
		if !found {
			c.addError(e.Token.Pos, "%s has no field %s in every variant (%s lacks it); use peek to take it apart",
				st.Name, e.Member, v.Name)
			return types.AnyType{}
		}
	}
	if fieldType == nil {
		c.addError(e.Token.Pos, "%s has no field or method %s", st.Name, e.Member)
		return types.AnyType{}
	}
	return fieldType
}

// --- Exhaustiveness ---

// checkExhaustive reports a peek over a sum kitty that leaves a variant out.
//
// The sum is the subject's type when the checker knows it, and otherwise the
// one the patterns name: Some(x) can only be taken apart from an Option, so a
// peek written with it is a peek over an Option whatever the subject is known
// to be. A peek that names no variant at all is not asked, as before.
func (c *Checker) checkExhaustive(e *ast.MatchExpr, subjectType types.Type) {
	var rows [][]ast.Pattern
	for _, arm := range e.Arms {
		if arm.Guard != nil {
			// A guard may fail, so its arm covers nothing for certain.
			continue
		}
		rows = append(rows, []ast.Pattern{arm.Pattern})
	}
	if _, subjectIsSum := subjectType.(types.SumType); !subjectIsSum && !c.namesVariant(e.Arms) {
		// Only a sum has to be covered. A kitty or a collar taken apart is a
		// comparison like any literal pattern, and may leave values out.
		return
	}
	if missing, ok := c.uncovered(rows, []types.Type{subjectType}); ok {
		c.addError(e.Token.Pos, "peek does not cover %s; add an arm for it or a _ arm", missing[0])
	}
}

// namesVariant reports whether an arm's pattern names a variant of a sum.
func (c *Checker) namesVariant(arms []ast.MatchArm) bool {
	for _, arm := range arms {
		if name, _, ok := c.patternConstructor(arm.Pattern); ok {
			if _, isVariant := c.info.VariantSum[name]; isVariant {
				return true
			}
		}
	}
	return false
}

// boolTrue and boolFalse name the two values of bool where the coverage
// analysis treats them as constructors. Neither can be a constructor's name, as
// both are keywords.
const (
	boolTrue  = "yarn"
	boolFalse = "hairball"
)

// constructor is one way of building a value that a pattern can take apart.
type constructor struct {
	name  string
	arity int
}

// columnConstructors answers every constructor that could build a value in
// a column, and nil when the column's values cannot be listed that way.
//
// What the column holds decides it when that is known: a sum is its variants,
// and a bool is yarn and hairball. Otherwise the patterns written there do: a
// variant stands for every variant of its sum, and a kitty or a collar for
// itself alone. A bool literal does not, since a field whose type is unknown
// may hold something other than a bool.
func (c *Checker) columnConstructors(rows [][]ast.Pattern, t types.Type) []constructor {
	switch tt := c.completeType(types.Unwrap(t)).(type) {
	case types.SumType:
		return sumConstructors(tt)
	case types.BoolType:
		return []constructor{{name: boolTrue}, {name: boolFalse}}
	}
	for _, r := range rows {
		name, _, ok := c.patternConstructor(r[0])
		if !ok || name == boolTrue || name == boolFalse {
			continue
		}
		if sum, isVariant := c.info.VariantSum[name]; isVariant {
			return sumConstructors(c.info.SumTypes[sum])
		}
		if kt, ok := c.info.KittyTypes[name]; ok {
			return []constructor{{name: name, arity: len(kt.Fields)}}
		}
		if _, ok := c.info.CollarTypes[name]; ok {
			return []constructor{{name: name, arity: 1}}
		}
	}
	return nil
}

func sumConstructors(st types.SumType) []constructor {
	out := make([]constructor, len(st.Variants))
	for i, v := range st.Variants {
		out[i] = constructor{name: v.Name, arity: len(v.Fields)}
	}
	return out
}

// fieldTypes answers the types of a constructor's fields, unknown where the
// declaration leaves them out.
func (c *Checker) fieldTypes(k constructor) []types.Type {
	out := make([]types.Type, k.arity)
	for i := range out {
		out[i] = types.AnyType{}
	}
	if kt, ok := c.info.KittyTypes[k.name]; ok {
		for i, f := range kt.Fields {
			if i < len(out) {
				out[i] = f.Type
			}
		}
	} else if ct, ok := c.info.CollarTypes[k.name]; ok && len(out) == 1 {
		out[0] = ct.Underlying
	}
	return out
}

// patternConstructor answers the constructor a pattern names and the patterns
// for its fields: Some(x) names Some with [x], and None written alone — which
// compares the subject with the value None — names None with no fields.
func (c *Checker) patternConstructor(p ast.Pattern) (string, []ast.Pattern, bool) {
	switch q := p.(type) {
	case *ast.ConstructorPattern:
		if _, ok := c.info.KittyTypes[q.Name]; ok {
			return q.Name, q.Args, true
		}
		if _, ok := c.info.CollarTypes[q.Name]; ok {
			return q.Name, q.Args, true
		}
	case *ast.LiteralPattern:
		if lit, ok := q.Value.(*ast.BoolLit); ok {
			if lit.Value {
				return boolTrue, nil, true
			}
			return boolFalse, nil, true
		}
		ident, ok := q.Value.(*ast.Ident)
		if !ok || !c.info.VariantRefs[ident] {
			return "", nil, false
		}
		if len(c.info.KittyTypes[ident.Name].Fields) == 0 {
			return ident.Name, nil, true
		}
	}
	return "", nil, false
}

func irrefutable(p ast.Pattern) bool {
	switch p.(type) {
	case *ast.WildcardPattern, *ast.BindPattern:
		return true
	}
	return false
}

// uncovered is the usefulness test of a pattern matrix: it answers a list of
// values, one per column, that no row matches, or false when every value is
// matched by some row. Each row is the patterns of one arm, for the columns
// still to be looked at, and cols holds what each of those columns holds.
func (c *Checker) uncovered(rows [][]ast.Pattern, cols []types.Type) ([]string, bool) {
	if len(cols) == 0 {
		return nil, len(rows) == 0
	}
	ctors := c.columnConstructors(rows, cols[0])
	if ctors == nil {
		// Nothing in this column names a constructor, so only a row that
		// matches anything here can cover it.
		var rest [][]ast.Pattern
		for _, r := range rows {
			if irrefutable(r[0]) {
				rest = append(rest, r[1:])
			}
		}
		w, ok := c.uncovered(rest, cols[1:])
		if !ok {
			return nil, false
		}
		return append([]string{"_"}, w...), true
	}
	for _, k := range ctors {
		var spec [][]ast.Pattern
		for _, r := range rows {
			if irrefutable(r[0]) {
				row := make([]ast.Pattern, 0, k.arity+len(r)-1)
				for range k.arity {
					row = append(row, &ast.WildcardPattern{})
				}
				spec = append(spec, append(row, r[1:]...))
				continue
			}
			name, args, ok := c.patternConstructor(r[0])
			if !ok || name != k.name || len(args) != k.arity {
				continue
			}
			row := make([]ast.Pattern, 0, k.arity+len(r)-1)
			row = append(row, args...)
			spec = append(spec, append(row, r[1:]...))
		}
		w, ok := c.uncovered(spec, append(c.fieldTypes(k), cols[1:]...))
		if !ok {
			continue
		}
		head := k.name
		if k.arity > 0 {
			head += "(" + strings.Join(w[:k.arity], ", ") + ")"
		}
		return append([]string{head}, w[k.arity:]...), true
	}
	return nil, false
}
