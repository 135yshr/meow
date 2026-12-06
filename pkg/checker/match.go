package checker

import (
	"slices"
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
	if e.Try != nil && e.Try.Exit {
		return c.inferTryMatch(e)
	}
	subjectType := c.completeType(types.Unwrap(c.inferValue(e.Subject)))
	if e.Try != nil {
		if _, ok := c.tryRules(e, subjectType); !ok {
			return types.AnyType{}
		}
	}
	var armType types.Type
	for _, arm := range e.Arms {
		c.pushScope()
		c.checkPattern(arm.Pattern, subjectType)
		if arm.Guard != nil {
			gt := types.Unwrap(c.lazily(func() types.Type { return c.inferExpr(arm.Guard) }))
			if !types.IsAny(gt) {
				if _, ok := gt.(types.BoolType); !ok {
					c.addError(arm.Guard.Pos(), "Guard must be bool, got %s", gt)
				}
			}
		}
		if e.Tail {
			// The arm is statements that return its value, each checked
			// against what the function returns.
			c.lazily(func() types.Type {
				c.checkArmStatements(arm.Tail)
				return nil
			})
			c.popScope()
			continue
		}
		t := c.lazily(func() types.Type { return c.inferExpr(arm.Body) })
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
			if sum, isVariant := c.info.VariantSum[name]; isVariant {
				first = c.info.SumTypes[sum]
				break
			}
		}
		if first != nil {
			for _, arm := range e.Arms {
				name, _, ok := c.patternConstructor(arm.Pattern)
				if ok && name != boolTrue && name != boolFalse {
					c.checkVariantOf(name, arm.Pattern.Pos(), first)
				}
			}
		}
	}
	c.checkExhaustive(e, subjectType)
	if armType != nil {
		return armType
	}
	return types.AnyType{}
}

// checkArmStatements checks the statements of an arm of a peek that a function
// returns, in the scope the arm has.
func (c *Checker) checkArmStatements(stmts []ast.Stmt) {
	for _, stmt := range stmts {
		if nested, ok := stmt.(*ast.FuncStmt); ok {
			c.define(nested.Name, c.funcSignatureType(nested))
		}
	}
	for _, stmt := range stmts {
		c.checkStmt(stmt)
	}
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
	case *ast.ListPattern:
		c.checkListPattern(p, want)
	case *ast.TuplePattern:
		c.checkTuplePattern(p, want)
	}
}

// checkListPattern checks [a, b, ..rest] against what is matched. On a list of
// T each element is a T and the rest is a list of T; on a value of no known
// type the elements are of no known type either, and the length and the
// elements are tested when the program runs.
func (c *Checker) checkListPattern(p *ast.ListPattern, want types.Type) {
	var elem types.Type = types.AnyType{}
	switch w := c.completeType(types.Unwrap(want)).(type) {
	case types.ListType:
		elem = w.Elem
	case types.IntType, types.FloatType, types.StringType, types.BoolType, types.UnitType,
		types.MapType, types.FuncType, types.KittyType, types.SumType, types.CollarType:
		c.addError(p.Token.Pos, "a list pattern can never match a value of type %s", c.typeName(w))
	}
	for _, e := range p.Elems {
		c.checkPattern(e, elem)
	}
	if p.Rest != nil {
		c.checkPattern(p.Rest, types.ListType{Elem: elem})
	}
}

func (c *Checker) checkConstructorPattern(p *ast.ConstructorPattern, want types.Type) {
	var fields []types.KittyFieldType
	if kt, ok := c.info.KittyTypes[p.Name]; ok {
		fields = c.variantFields(kt, want)
		c.checkVariantOf(p.Name, p.Token.Pos, want)
	} else if ct, ok := c.info.CollarTypes[p.Name]; ok {
		fields = []types.KittyFieldType{{Name: "value", Type: ct.Underlying}}
		c.checkVariantOf(p.Name, p.Token.Pos, want)
	} else {
		c.addError(p.Token.Pos, "%s in a pattern is not a %s, %s or variant", p.Name, c.term("kitty"), c.term("collar"))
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
		c.checkConstructorFits(name, pos, want)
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

// checkConstructorFits reports a constructor pattern matched against a value
// whose type is known and is not one that constructor builds — Some(_) where
// an int is matched, Point(_) where a Cat is. A pose is left alone: whether a
// kitty satisfies one is a question about its methods.
func (c *Checker) checkConstructorFits(name string, pos token.Position, want types.Type) {
	w := c.completeType(types.Unwrap(want))
	if w == nil || types.IsAny(w) {
		return
	}
	if _, isPose := w.(types.TrickType); isPose {
		return
	}
	var built types.Type
	switch {
	case c.info.VariantSum[name] != "":
		built = c.info.SumTypes[c.info.VariantSum[name]]
	case c.info.CollarTypes[name].Name != "":
		built = c.info.CollarTypes[name]
	default:
		if kt, ok := c.info.KittyTypes[name]; ok {
			built = kt
		}
	}
	if built != nil && !built.Equals(w) {
		c.addError(pos, "%s can never match a value of type %s", name, w)
	}
}

// inferSumMember answers a field or method read off a value known only as a
// sum kitty. A field that some variant lacks cannot be read safely, so only a
// field every variant carries is one; peek is how the others are reached.
func (c *Checker) inferSumMember(e *ast.MemberExpr, st types.SumType) types.Type {
	if methods, ok := c.info.LearnImpls[st.Name]; ok {
		if ft, ok := methods[e.Member]; ok {
			return inMethodOf(st, ft)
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
			c.addError(e.Token.Pos, "%s has no field %s in every variant (%s lacks it); use %s to take it apart",
				st.Name, e.Member, v.Name, c.term("peek"))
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

// checkExhaustive reports a peek that leaves a value out. Every peek has to
// cover what it is given, so that an arm is always taken.
//
// A sum kitty is covered by naming every variant, a bool by naming yarn and
// hairball, and anything else (an int, a string, a list, a kitty taken apart,
// a value of no known type) only by an arm that matches whatever it is: a _ or
// a name. A guard may fail, so an arm that has one covers nothing for certain.
//
// The sum is the subject's type when the checker knows it, and otherwise the
// one the patterns name: Some(x) can only be taken apart from an Option, so a
// peek written with it is a peek over an Option whatever the subject is known
// to be.
func (c *Checker) checkExhaustive(e *ast.MatchExpr, subjectType types.Type) {
	var rows [][]ast.Pattern
	for _, arm := range e.Arms {
		if arm.Guard != nil {
			// A guard may fail, so its arm covers nothing for certain.
			continue
		}
		rows = append(rows, []ast.Pattern{arm.Pattern})
	}
	missing, ok := c.uncovered(rows, []types.Type{subjectType})
	if !ok {
		return
	}
	if ctors := c.columnConstructors(nil, subjectType); missing[0] == "_" && len(ctors) > 0 {
		missing[0] = shape(ctors[0])
	}
	if missing[0] == "_" {
		what := "value"
		if t := c.completeType(types.Unwrap(subjectType)); t != nil && !types.IsAny(t) {
			what = c.typeName(t)
		}
		c.addError(e.Token.Pos, "%s does not cover every %s; add a _ arm", c.term("peek"), what)
		return
	}
	c.addError(e.Token.Pos, "%s does not cover %s; add an arm for it or a _ arm", c.term("peek"), missing[0])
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
	// fields are the types of the fields, when the constructor's own
	// declaration does not say: Ok of a result holds what it succeeds with.
	fields []types.Type
}

// columnConstructors answers every constructor that could build a value in
// a column, and nil when the column's values cannot be listed that way.
//
// What the column holds decides it when that is known: a sum is its variants,
// a bool is yarn and hairball, and a kitty or a collar is its one
// constructor. Any other known type — an int, a string — has values no list
// of constructors covers. When the type is unknown, a variant written there
// stands for every variant of its sum; a kitty, a collar or a bool literal
// does not, since a field of unknown type may hold something else entirely.
func (c *Checker) columnConstructors(rows [][]ast.Pattern, t types.Type) []constructor {
	switch tt := c.completeType(types.Unwrap(t)).(type) {
	case types.SumType:
		return sumConstructors(tt)
	case types.BoolType:
		return []constructor{{name: boolTrue}, {name: boolFalse}}
	case types.KittyType:
		if sum, isVariant := c.info.VariantSum[tt.Name]; isVariant {
			return sumConstructors(c.info.SumTypes[sum])
		}
		return []constructor{{name: tt.Name, arity: len(tt.Fields)}}
	case types.CollarType:
		return []constructor{{name: tt.Name, arity: 1}}
	case types.AnyType:
	default:
		return nil
	}
	for _, r := range rows {
		name, _, ok := c.patternConstructor(r[0])
		if !ok {
			continue
		}
		if sum, isVariant := c.info.VariantSum[name]; isVariant {
			return sumConstructors(c.info.SumTypes[sum])
		}
	}
	return nil
}

func sumConstructors(st types.SumType) []constructor {
	out := make([]constructor, len(st.Variants))
	for i, v := range st.Variants {
		k := constructor{name: v.Name, arity: len(v.Fields)}
		// A generic sum's variants hold what the sum was given: the Err of a
		// landing[int, P] holds a P, which is what a nested arm is checked against.
		for _, f := range v.Fields {
			k.fields = append(k.fields, f.Type)
		}
		out[i] = k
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
	if k.fields != nil {
		copy(out, k.fields)
		return out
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
//
// A column is split by constructor only when some row names one there; one
// that holds nothing but wildcards and bindings is set aside as a whole. That
// is what keeps the walk finite for a sum that holds itself, such as
// kitty Chain { Link(next: Chain), End }: every split consumes a pattern a
// row wrote, and there are only so many of those.
func (c *Checker) uncovered(rows [][]ast.Pattern, cols []types.Type) ([]string, bool) {
	if len(cols) == 0 {
		return nil, len(rows) == 0
	}
	if slices.ContainsFunc(rows, allIrrefutable) {
		return nil, false
	}
	if slices.ContainsFunc(rows, func(r []ast.Pattern) bool { _, ok := r[0].(*ast.TuplePattern); return ok }) {
		return c.uncoveredTuple(rows, cols)
	}
	if slices.ContainsFunc(rows, func(r []ast.Pattern) bool { _, ok := r[0].(*ast.ListPattern); return ok }) {
		return c.uncoveredList(rows, cols)
	}
	ctors := c.columnConstructors(rows, cols[0])
	if ctors == nil || !c.namesConstructorIn(rows) {
		// Nothing here is taken apart, so only a row that matches anything in
		// this column can cover it.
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
		head := "_"
		if len(ctors) > 0 && slices.ContainsFunc(rows, func(r []ast.Pattern) bool { return !irrefutable(r[0]) }) {
			// Something was written here and none of it covers the column, so
			// name a value it misses rather than leave it as _.
			head = shape(ctors[0])
		}
		return append([]string{head}, w...), true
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

// namesConstructorIn reports whether a row names a constructor in the first
// column rather than matching anything there.
func (c *Checker) namesConstructorIn(rows [][]ast.Pattern) bool {
	for _, r := range rows {
		if _, _, ok := c.patternConstructor(r[0]); ok {
			return true
		}
	}
	return false
}

func allIrrefutable(row []ast.Pattern) bool {
	for _, p := range row {
		if !irrefutable(p) {
			return false
		}
	}
	return true
}

// shape writes a constructor the way a pattern covering all of it would.
func shape(k constructor) string {
	if k.arity == 0 {
		return k.name
	}
	return k.name + "(" + strings.TrimSuffix(strings.Repeat("_, ", k.arity), ", ") + ")"
}

// uncoveredList is uncovered for a first column in which some row takes a list
// apart. A list is one of the lengths 0, 1, 2, ... and every row either names
// the length it takes ([a, b] takes 2) or the shortest one ([a, ..r] takes 1
// and every longer). No row names a length past the longest it writes, so the
// lengths up to one past it are the ones to try: that last one stands for all
// longer lists, which only a row with a rest takes.
//
// At each length the column is replaced by one column per element, and the rows
// that take that length by their element patterns, so that nested patterns are
// looked at in the same walk.
func (c *Checker) uncoveredList(rows [][]ast.Pattern, cols []types.Type) ([]string, bool) {
	var elem types.Type = types.AnyType{}
	if lt, ok := c.completeType(types.Unwrap(cols[0])).(types.ListType); ok {
		elem = lt.Elem
	}
	longest := 0
	for _, r := range rows {
		if lp, ok := r[0].(*ast.ListPattern); ok {
			longest = max(longest, len(lp.Elems))
		}
	}
	for n := 0; n <= longest+1; n++ {
		rest := n == longest+1
		var spec [][]ast.Pattern
		for _, r := range rows {
			row := make([]ast.Pattern, 0, n+len(r)-1)
			if irrefutable(r[0]) {
				for range n {
					row = append(row, &ast.WildcardPattern{})
				}
				spec = append(spec, append(row, r[1:]...))
				continue
			}
			lp, ok := r[0].(*ast.ListPattern)
			if !ok || (lp.Rest == nil && (rest || len(lp.Elems) != n)) || len(lp.Elems) > n {
				continue
			}
			row = append(row, lp.Elems...)
			for range n - len(lp.Elems) {
				row = append(row, &ast.WildcardPattern{})
			}
			spec = append(spec, append(row, r[1:]...))
		}
		colTypes := make([]types.Type, 0, n+len(cols)-1)
		for range n {
			colTypes = append(colTypes, elem)
		}
		w, ok := c.uncovered(spec, append(colTypes, cols[1:]...))
		if !ok {
			continue
		}
		head := "[" + strings.Join(w[:n], ", ")
		if rest {
			head += ", .._"
		}
		return append([]string{head + "]"}, w[n:]...), true
	}
	return nil, false
}
