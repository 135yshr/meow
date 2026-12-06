package checker

import (
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/types"
)

// inferTuple is the type of a tuple literal: the types of its elements, each
// as it is. An element of no known type is of unknown type in the tuple too.
func (c *Checker) inferTuple(e *ast.TupleLit) types.Type {
	elems := make([]types.Type, len(e.Elems))
	for i, el := range e.Elems {
		t := c.inferValue(el)
		if t == nil {
			t = types.AnyType{}
		}
		elems[i] = t
	}
	if len(elems) < 2 {
		return types.AnyType{}
	}
	return types.TupleType{Elems: elems}
}

// anyTypes is n types of nothing known.
func anyTypes(n int) []types.Type {
	out := make([]types.Type, n)
	for i := range out {
		out[i] = types.AnyType{}
	}
	return out
}

// tupleElemTypes answers the types a tuple pattern of n elements finds in a
// value of type want: the tuple's own element types, and unknown ones for a
// value of no known type. A value that is known not to be a tuple of n is
// reported, since the pattern can never match it.
func (c *Checker) tupleElemTypes(p *ast.TuplePattern, want types.Type) []types.Type {
	n := len(p.Elems)
	switch w := c.completeType(types.Unwrap(want)).(type) {
	case types.TupleType:
		if len(w.Elems) == n {
			return w.Elems
		}
		c.addError(p.Token.Pos, "a tuple pattern of %d elements can never match a value of type %s, which has %d", n, c.typeName(w), len(w.Elems))
	case types.IntType, types.UIntType, types.FloatType, types.StringType, types.BoolType, types.UnitType, types.ListType,
		types.MapType, types.DecoderType, types.FuncType, types.KittyType, types.SumType, types.CollarType:
		c.addError(p.Token.Pos, "a tuple pattern can never match a value of type %s", c.typeName(w))
	}
	return anyTypes(n)
}

// checkTuplePattern checks (a, b) against what is matched, element by element.
func (c *Checker) checkTuplePattern(p *ast.TuplePattern, want types.Type) {
	elems := c.tupleElemTypes(p, want)
	for i, e := range p.Elems {
		c.checkPattern(e, elems[i])
	}
}

// checkDestructStmt checks a binding that takes a tuple apart. The value is
// worked out before any of the names exist, so `(a, b) := (b, a)` reads the
// outer ones. The pattern is irrefutable — the parser lets through only names,
// _ and tuples of them — so what is checked here is that the value is a tuple
// of that many elements, and that no name is bound twice.
func (c *Checker) checkDestructStmt(s *ast.DestructStmt) {
	valType := c.inferExpr(s.Value)
	c.bindDestruct(s.Pattern, valType)
}

func (c *Checker) bindDestruct(pat ast.Pattern, want types.Type) {
	switch p := pat.(type) {
	case *ast.BindPattern:
		if _, exists := c.scopes[len(c.scopes)-1][p.Name]; exists {
			c.addError(p.Token.Pos, "Variable %s already declared in this scope", p.Name)
		}
		if want == nil {
			want = types.AnyType{}
		}
		c.define(p.Name, want)
		c.info.VarTypes[p.Name] = want
	case *ast.TuplePattern:
		elems := c.tupleElemTypes(p, want)
		for i, e := range p.Elems {
			c.bindDestruct(e, elems[i])
		}
	}
}

// uncoveredTuple is uncovered for a first column in which some row takes a
// tuple apart. A tuple has exactly one shape, so the column is replaced by one
// column per element, and a row that takes the tuple apart by its element
// patterns; a row that matches anything here matches anything in each of them.
// Nested patterns are looked at in the same walk, which is how
// `(Ok(_), Err(_))` is found missing from the four ways two results can be.
func (c *Checker) uncoveredTuple(rows [][]ast.Pattern, cols []types.Type) ([]string, bool) {
	n := 0
	for _, r := range rows {
		if tp, ok := r[0].(*ast.TuplePattern); ok {
			n = len(tp.Elems)
			break
		}
	}
	elems := anyTypes(n)
	if tt, ok := c.completeType(types.Unwrap(cols[0])).(types.TupleType); ok && len(tt.Elems) == n {
		elems = tt.Elems
	}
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
		tp, ok := r[0].(*ast.TuplePattern)
		if !ok || len(tp.Elems) != n {
			continue
		}
		row = append(row, tp.Elems...)
		spec = append(spec, append(row, r[1:]...))
	}
	w, ok := c.uncovered(spec, append(elems, cols[1:]...))
	if !ok {
		return nil, false
	}
	head := "(" + strings.Join(w[:n], ", ") + ")"
	return append([]string{head}, w[n:]...), true
}
