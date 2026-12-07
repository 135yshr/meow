package codegen

import (
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
)

// propFunc is a prop_ function found in a test file: its parameters, the
// generator type each is made by, and the examples its body listed with
// seed(...).
type propFunc struct {
	name      string
	params    []string
	typeNames []string
	examples  []string // Go expressions: one []meow.Value literal per example
}

// propTypeName names the generator for a parameter's annotation. The bool is
// false, with the reason in the string, when the parameter cannot be
// generated.
func (g *Generator) propTypeName(p ast.Param) (typeName, reason string) {
	if p.TypeAnn == nil {
		return "", "has no type annotation, so there is nothing to generate it from"
	}
	return g.propTypeExpr(p.TypeAnn)
}

// propTypeExpr names the generator for a type: a scalar by its name, a litter
// by "list" (of ints) or "list[T]" with the name of its element's generator.
func (g *Generator) propTypeExpr(texpr ast.TypeExpr) (typeName, reason string) {
	if t, ok := texpr.(*ast.BasicType); ok {
		switch t.Name {
		case "int", "uint", "float", "string", "bool":
			return t.Name, ""
		case "litter":
			if len(t.Args) != 1 {
				return "list", ""
			}
			elem, why := g.propTypeExpr(t.Args[0])
			if why != "" {
				return "", why
			}
			return "list[" + elem + "]", ""
		}
		return "", fmt.Sprintf("has a type (%s) that cannot be generated (use %s)", g.term(t.Name), g.propTypeList())
	}
	return "", fmt.Sprintf("has a type that cannot be generated (use %s)", g.propTypeList())
}

// addPropFunc checks a prop_ function and records it, with its body as an
// ordinary boxed function the runner can call. The seed(...) calls are the
// examples run before the generated inputs; they are dropped from the body.
func (g *Generator) addPropFunc(fn *ast.FuncStmt) error {
	if len(fn.Params) == 0 {
		return fmt.Errorf("Hiss! property function %s takes no parameters, so there is nothing to generate, nya~", fn.Name)
	}
	// A property is run on inputs the generator makes, whatever they are; a
	// precondition would turn some of them into failures and a postcondition
	// would be checked by nothing. Say so, rather than ignore the clauses.
	if hasContract(fn) {
		return fmt.Errorf("Hiss! property function %s cannot carry a contract (beg / vow, requires / ensures): state what it checks with judge, nya~", fn.Name)
	}
	pf := propFunc{name: fn.Name}
	for _, p := range fn.Params {
		tn, why := g.propTypeName(p)
		if why != "" {
			return fmt.Errorf("Hiss! property function %s: parameter %s %s, nya~", fn.Name, p.Name, why)
		}
		pf.params = append(pf.params, p.Name)
		pf.typeNames = append(pf.typeNames, tn)
	}
	// An example is worked out before the body runs, where nothing the body
	// binds, and no parameter, exists yet.
	local := map[string]bool{}
	for _, p := range fn.Params {
		local[p.Name] = true
	}
	bodyNames(fn.Body, local)
	for i, seed := range extractSeeds(fn) {
		if len(seed) != len(fn.Params) {
			return fmt.Errorf("property function %s: seed %d has %d values but function takes %d parameters", fn.Name, i+1, len(seed), len(fn.Params))
		}
		for _, e := range seed {
			for _, n := range ast.IdentNames(e) {
				if local[n] {
					return fmt.Errorf("Hiss! property function %s: seed %d uses %s, which the function binds; an example is worked out before the body runs, nya~", fn.Name, i+1, n)
				}
			}
		}
		vals := make([]string, len(seed))
		for j, e := range seed {
			vals[j] = g.genExprBoxed(e)
		}
		pf.examples = append(pf.examples, "{"+strings.Join(vals, ", ")+"}")
	}
	g.funcs = append(g.funcs, g.genFuzzBodyFunc(fn))
	g.propFuncs = append(g.propFuncs, pf)
	return nil
}

// emitPropCall writes the call that runs one prop_ function from main.
func (g *Generator) emitPropCall(pf propFunc) string {
	var b strings.Builder
	quote := func(xs []string) string {
		q := make([]string, len(xs))
		for i, x := range xs {
			q[i] = fmt.Sprintf("%q", x)
		}
		return "[]string{" + strings.Join(q, ", ") + "}"
	}
	args := make([]string, len(pf.params))
	for i := range args {
		args[i] = fmt.Sprintf("args[%d]", i)
	}
	fmt.Fprintf(&b, "\tmeow_testing.Prop(%q, %s, %s, [][]meow.Value{%s}, func(args ...meow.Value) meow.Value {\n",
		pf.name, quote(pf.params), quote(pf.typeNames), strings.Join(pf.examples, ", "))
	fmt.Fprintf(&b, "\t\treturn %s(%s)\n", pf.name, strings.Join(args, ", "))
	b.WriteString("\t})\n")
	return b.String()
}

// bodyNames adds the names a property body binds at its top level, where a
// seed is written. A name bound inside a nested block is not in scope there, so
// a seed using that name means the top-level one.
func bodyNames(stmts []ast.Stmt, into map[string]bool) {
	for _, stmt := range stmts {
		if s, ok := stmt.(*ast.VarStmt); ok {
			into[s.Name] = true
		}
	}
}

// term is the generator's dialect's word for what meow calls word.
func (g *Generator) term(word string) string {
	if g.dialect == nil {
		return word
	}
	return g.dialect.Term(word)
}

// propTypeList names the types a property parameter may have, in the
// dialect's own spelling.
func (g *Generator) propTypeList() string {
	return fmt.Sprintf("%s, %s, %s, %s, %s or %s", g.term("int"), g.term("uint"), g.term("float"), g.term("string"), g.term("bool"), g.term("litter"))
}
