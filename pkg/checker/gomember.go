package checker

import (
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/gopkg"
	"github.com/135yshr/meow/pkg/types"
)

// This file is the checker's half of reaching into a value from Go: the fields
// and methods of a struct or a handle whose type is known (url.URL,
// http.Response). A member is found by the rule a package's members are found
// by (see gopkg.Match), so `status_code`, `statusCode` and `StatusCode` are the
// same field.

// goOwnerOf is the Go type a member is read from, when there is one whose
// members are known.
func goOwnerOf(recv types.Type) (types.GoType, bool) {
	if recv == nil {
		return types.GoType{}, false
	}
	g, ok := types.Unwrap(recv).(types.GoType)
	return g, ok && g.Members != nil
}

// selectGo finds the member of owner that written names.
func selectGo(owner types.GoType, written string) (sel types.GoSelector, candidates []string, ok bool) {
	pick, cands := gopkg.Match(written, owner.Members.Names())
	if pick == "" {
		return types.GoSelector{}, cands, false
	}
	sel, ok = owner.Members.Lookup(pick)
	return sel, nil, ok
}

// goSpelling is how a Go member's name is written in the program's dialect:
// snake_case in meow, camelCase with an acronym lowered in Whisker.
func (c *Checker) goSpelling(name string) string {
	if c.dialect != nil && c.dialect.ShortBinding {
		return lowerLeadingCapitals(name)
	}
	return snakeName(name)
}

// goMemberAbsent says that owner has no member of the name written, and which
// names it does have that are close.
func (c *Checker) goMemberAbsent(m *ast.MemberExpr, owner types.GoType, candidates []string) {
	if len(candidates) > 0 {
		spelled := make([]string, len(candidates))
		for i, n := range candidates {
			spelled[i] = c.goSpelling(n)
		}
		c.addError(m.Token.Pos, "%s has several members that %s could mean: %s", owner, m.Member, strings.Join(spelled, ", "))
		return
	}
	flat := strings.ToLower(strings.ReplaceAll(m.Member, "_", ""))
	var near []string
	for _, n := range owner.Members.Names() {
		l := strings.ToLower(n)
		if strings.Contains(l, flat) || strings.Contains(flat, l) {
			near = append(near, c.goSpelling(n))
		}
	}
	if len(near) == 0 {
		c.addError(m.Token.Pos, "%s has no field or method %s", owner, m.Member)
		return
	}
	c.addError(m.Token.Pos, "%s has no field or method %s; did you mean %s", owner, m.Member, strings.Join(near, ", "))
}

// inferGoField is the type of a member read, not called, from a Go value.
func (c *Checker) inferGoField(m *ast.MemberExpr, owner types.GoType) types.Type {
	sel, cands, ok := selectGo(owner, m.Member)
	if !ok {
		// A type read as something else (url.Values as a dict) is not held to
		// the names of its Go members.
		if owner.Repr == nil {
			c.goMemberAbsent(m, owner, cands)
		}
		return types.AnyType{}
	}
	switch {
	case sel.Kind == types.GoFieldMember && sel.Type != nil:
		return sel.Type
	case sel.Kind == types.GoMethodMember && sel.Func != nil:
		return c.boundMethod(sel.Func, owner)
	}
	return types.AnyType{}
}

// boundMethod is the function a method is once it is named without being
// called: the receiver is bound, so it takes what the method takes and gives
// what a call of it gives. A variadic method stays open, since a function type
// has no way to say its last parameter repeats.
func (c *Checker) boundMethod(f *types.GoFunc, recv types.GoType) types.Type {
	if f.Variadic {
		return types.AnyType{}
	}
	params := make([]types.Type, len(f.Params))
	for i, p := range f.Params {
		params[i] = bridgeParam(p)
	}
	ret, fails := f.Outcome()
	if len(f.Results) == 0 {
		ret = recv
	}
	if fails {
		ret = c.resultType(ret)
	}
	// In strict mode a method of a Go value has effects, held as a value as
	// when it is called directly: the checker cannot see what Go code does.
	return types.FuncType{Params: params, Return: ret, Effect: c.strict}
}

// bridgeParam is the type a function value is held to for a Go parameter. The
// bridge takes more than the parameter's own type where a number goes for a
// float, a basket for a struct, and () for a nil, and a function type cannot
// say that, so those parameters are left open.
func bridgeParam(p types.GoParam) types.Type {
	if p.Nilable {
		return types.AnyType{}
	}
	switch types.Unwrap(p.Type).(type) {
	case types.IntType, types.StringType, types.BoolType:
		return p.Type
	}
	return types.AnyType{}
}

// checkGoMethodCall checks a call of a member of a Go value against what Go
// says the member is.
func (c *Checker) checkGoMethodCall(e *ast.CallExpr, m *ast.MemberExpr, owner types.GoType) types.Type {
	sel, cands, ok := selectGo(owner, m.Member)
	if !ok {
		if owner.Repr == nil {
			c.goMemberAbsent(m, owner, cands)
		}
		return types.AnyType{}
	}
	if sel.Kind != types.GoMethodMember || sel.Func == nil {
		return types.AnyType{}
	}
	return c.checkGoCall(e, sel.Func, ast.ExprStringIn(e.Fn, c.dialect), owner)
}

// snakeName writes a Go name the way the runtime keys a record's fields:
// UserId is user_id, ARN is arn, and a plural s closing capitals (URIs) stays
// with its word.
func snakeName(name string) string {
	var b strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		upper := r >= 'A' && r <= 'Z'
		if upper && i > 0 {
			prev := runes[i-1]
			prevLower := (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9')
			nextLower := i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z'
			if nextLower && !prevLower && runes[i+1] == 's' && (i+2 == len(runes) || (runes[i+2] >= 'A' && runes[i+2] <= 'Z')) {
				nextLower = false
			}
			if prevLower || nextLower {
				b.WriteByte('_')
			}
		}
		if upper {
			b.WriteRune(r - 'A' + 'a')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// inferGoIndex refuses an index into a value of a Go type that has fields. A
// struct is read with a dot: the brackets are for a dict, a list, and values
// of no known type. A string literal naming a field says how to write it; any
// other index only says that a struct is not indexed.
func (c *Checker) inferGoIndex(e *ast.IndexExpr, owner types.GoType) {
	left := ast.ExprStringIn(e.Left, c.dialect)
	lit, isLit := e.Index.(*ast.StringLit)
	if !isLit {
		c.addError(e.Token.Pos, "%s is a Go struct, which is read with a dot, not with an index that is worked out at run time", owner)
		return
	}
	for _, n := range owner.Members.Names() {
		sel, ok := owner.Members.Lookup(n)
		if !ok || sel.Kind != types.GoFieldMember || snakeName(n) != lit.Value {
			continue
		}
		spelled := c.goSpelling(n)
		if c.info.GoFieldIndexes == nil {
			c.info.GoFieldIndexes = make(map[*ast.IndexExpr]string)
		}
		c.info.GoFieldIndexes[e] = spelled
		c.addError(e.Token.Pos, "%s is a Go struct, so a field is read with a dot: write %s.%s", owner, left, spelled)
		return
	}
	c.addError(e.Token.Pos, "%s is a Go struct with no field %q, and is not read with an index", owner, lit.Value)
}
