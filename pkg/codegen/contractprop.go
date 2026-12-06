package codegen

import (
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
)

// contractProp is a function whose contract is tried on generated inputs
// without the test file writing a property for it.
type contractProp struct {
	fn        *ast.FuncStmt
	params    []string
	typeNames []string
}

// SetContractTargets names the functions of the source under test whose
// contracts `meow test` should try on generated inputs. Of those, only a pure
// function with an ensures clause and parameters that can all be generated is
// tried; the rest are left alone, and that is not an error.
func (g *Generator) SetContractTargets(names []string) {
	g.contractTargets = make(map[string]bool, len(names))
	for _, n := range names {
		g.contractTargets[n] = true
	}
}

// addContractProp records fn when it is one of the targets and can be tried.
func (g *Generator) addContractProp(fn *ast.FuncStmt) {
	if !g.contractTargets[fn.Name] || fn.Effect || len(fn.Ensures) == 0 || len(fn.Params) == 0 {
		return
	}
	cp := contractProp{fn: fn}
	for _, p := range fn.Params {
		tn, why := g.propTypeName(p)
		if why != "" {
			return
		}
		cp.params = append(cp.params, p.Name)
		cp.typeNames = append(cp.typeNames, tn)
	}
	g.contractProps = append(g.contractProps, cp)
}

// emitContractCall writes the call that tries one function's contract, with
// the function reached through the boxed values the runner passes it.
func (g *Generator) emitContractCall(cp contractProp) string {
	fn := cp.fn
	args := make([]string, len(fn.Params))
	for i := range args {
		args[i] = fmt.Sprintf("args[%d]", i)
	}
	var call string
	if g.isFullyTypedFunc(fn) {
		ft := g.typeInfo.FuncTypes[fn.Name]
		for i := range args {
			args[i] = unboxToNative(args[i], ft.Params[i])
		}
		call = g.boxNative(fmt.Sprintf("%s(%s)", goIdent(fn.Name), strings.Join(args, ", ")), ft.Return)
	} else {
		call = fmt.Sprintf("%s(%s)", goIdent(fn.Name), strings.Join(args, ", "))
	}
	quote := func(xs []string) string {
		q := make([]string, len(xs))
		for i, x := range xs {
			q[i] = fmt.Sprintf("%q", x)
		}
		return "[]string{" + strings.Join(q, ", ") + "}"
	}
	return fmt.Sprintf("\tmeow_testing.ContractProp(%q, %s, %s, func(args ...meow.Value) meow.Value {\n\t\treturn %s\n\t})\n",
		fn.Name, quote(cp.params), quote(cp.typeNames), call)
}
