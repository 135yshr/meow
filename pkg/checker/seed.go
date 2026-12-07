package checker

import (
	"fmt"
	"math"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// A test function is run on examples its body lists with seed(...): a prop_
// function runs them before the inputs it generates, and a fuzz_ function hands
// them to Go as its corpus. Neither runs the seed call itself; the test runner
// reads the call from the source. So what the call is allowed to hold is
// decided here, once, rather than each backend finding out in its own way (or,
// for a fuzz seed that was not a literal, turning it into 0 without a word).

type seedKind int

const (
	notSeeded seedKind = iota
	propSeeds
	fuzzSeeds
)

// seedKindOf says whether a function is a property or a fuzz target, by its
// name in the program's dialect.
func (c *Checker) seedKindOf(name string) seedKind {
	d := c.dialectOrMeow()
	switch {
	case dialect.HasPrefix(name, d.Prefixes.Fuzz):
		return fuzzSeeds
	case dialect.HasPrefix(name, d.Prefixes.Prop):
		return propSeeds
	}
	return notSeeded
}

// seedCallOf is the call a statement makes to seed, written as a statement of
// its own, or nil.
func seedCallOf(stmt ast.Stmt) *ast.CallExpr {
	es, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return nil
	}
	call, ok := es.Expr.(*ast.CallExpr)
	if !ok {
		return nil
	}
	if id, ok := call.Fn.(*ast.Ident); ok && id.Name == "seed" {
		return call
	}
	return nil
}

// checkFuzzParams reports a fuzz parameter of a type Go's fuzzer cannot make.
// A parameter with no type is already reported for every function.
func (c *Checker) checkFuzzParams(fn *ast.FuncStmt) {
	for _, p := range fn.Params {
		if p.TypeAnn == nil {
			continue
		}
		if bt, ok := p.TypeAnn.(*ast.BasicType); ok && len(bt.Args) == 0 {
			switch bt.Name {
			case "int", "uint", "float", "string", "bool":
				continue
			}
		}
		c.addError(p.Pos, "fuzz function %s: parameter %s has a type that cannot be fuzzed (use %s, %s, %s, %s or %s)",
			fn.Name, p.Name, c.term("int"), c.term("uint"), c.term("float"), c.term("string"), c.term("bool"))
	}
}

// seedScope is what is known about the seed calls of one test function while
// its body is walked.
type seedScope struct {
	kind   seedKind
	fn     *ast.FuncStmt
	n      int             // seed calls met so far
	binds  map[string]bool // what the function binds: parameters and top-level bindings
	params []types.Type    // the parameters' types, in order
}

func (c *Checker) newSeedScope(fn *ast.FuncStmt, kind seedKind) *seedScope {
	s := &seedScope{kind: kind, fn: fn, binds: map[string]bool{}}
	for _, p := range fn.Params {
		s.binds[p.Name] = true
		s.params = append(s.params, c.resolveTypeExpr(p.TypeAnn))
	}
	for _, stmt := range fn.Body {
		if v, ok := stmt.(*ast.VarStmt); ok {
			s.binds[v.Name] = true
		}
	}
	return s
}

func (s *seedScope) what() string {
	if s.kind == fuzzSeeds {
		return "fuzz function"
	}
	return "property function"
}

// beforeSeed checks the shape of one seed call, before its arguments are
// inferred. It reports whether they are worth inferring: a seed that names
// something the function binds would only be reported a second time as an
// undefined name.
func (c *Checker) beforeSeed(s *seedScope, call *ast.CallExpr) bool {
	s.n++
	if len(call.Args) != len(s.fn.Params) {
		c.addError(call.Token.Pos, "%s %s: seed %d has %d values but function takes %d parameters",
			s.what(), s.fn.Name, s.n, len(call.Args), len(s.fn.Params))
		return true
	}
	for _, arg := range call.Args {
		if s.kind == fuzzSeeds {
			if !isSeedLiteral(arg) {
				c.addError(arg.Pos(), "%s %s: seed %d must be a literal (a number, a string, %s or %s), because it is an entry of the fuzz corpus and its value has to be known before the fuzzer runs",
					s.what(), s.fn.Name, s.n, c.term("yarn"), c.term("hairball"))
			}
			continue
		}
		for _, name := range ast.IdentNames(arg) {
			if s.binds[name] {
				// An example is worked out before the body runs, where nothing
				// the body binds, and no parameter, exists yet.
				c.addError(arg.Pos(), "%s %s: seed %d uses %s, which the function binds; an example is worked out before the body runs",
					s.what(), s.fn.Name, s.n, name)
				return false
			}
		}
	}
	return true
}

// afterSeed compares each value of a seed call with the type of its parameter.
// Int, UInt and Float are never mixed, so a seed of one for a parameter of
// another is an error, and for a number written as a literal the message says
// how to write the one the parameter wants.
func (c *Checker) afterSeed(s *seedScope, call *ast.CallExpr) {
	if len(call.Args) != len(s.params) {
		return
	}
	for i, arg := range call.Args {
		if s.kind == fuzzSeeds && !isSeedLiteral(arg) {
			continue
		}
		want := s.params[i]
		got := c.typeOf(arg)
		if got == nil || types.IsAny(types.Unwrap(got)) || types.IsAny(types.Unwrap(want)) || c.assignable(want, got) {
			continue
		}
		hint := ""
		if w := seedSpelling(want, arg); w != "" {
			hint = "; write " + w
		}
		c.addError(arg.Pos(), "seed %d of %s: parameter %s is %s but this value is %s%s",
			s.n, s.fn.Name, s.fn.Params[i].Name, want, got, hint)
	}
}

// isSeedLiteral reports whether a fuzz seed value is written as a literal: a
// number, with a leading minus where it has one, a string or a bool.
func isSeedLiteral(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.IntLit, *ast.UIntLit, *ast.FloatLit, *ast.StringLit, *ast.BoolLit:
		return true
	case *ast.UnaryExpr:
		if e.Op != token.MINUS {
			return false
		}
		switch e.Right.(type) {
		case *ast.IntLit, *ast.UIntLit, *ast.FloatLit:
			return true
		}
	}
	return false
}

// seedSpelling writes the number a seed literal stands for as the type the
// parameter has, or "" when it has no such spelling: a value that is not a
// number written out, a fraction for a whole number, a negative UInt.
func seedSpelling(want types.Type, e ast.Expr) string {
	neg := false
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.MINUS {
		neg, e = true, u.Right
	}
	var whole uint64
	var isWhole bool
	switch e := e.(type) {
	case *ast.IntLit:
		if e.Value < 0 {
			return ""
		}
		whole, isWhole = uint64(e.Value), true
	case *ast.UIntLit:
		whole, isWhole = e.Value, true
	case *ast.FloatLit:
		if e.Value >= 0 && e.Value == math.Trunc(e.Value) && e.Value < 1<<63 {
			whole, isWhole = uint64(e.Value), true
		}
	default:
		return ""
	}
	if !isWhole {
		return ""
	}
	sign := ""
	if neg {
		sign = "-"
	}
	switch types.Unwrap(want).(type) {
	case types.IntType:
		return fmt.Sprintf("%s%d", sign, whole)
	case types.FloatType:
		return fmt.Sprintf("%s%d.0", sign, whole)
	case types.UIntType:
		if neg && whole != 0 {
			return ""
		}
		return fmt.Sprintf("%du", whole)
	}
	return ""
}
