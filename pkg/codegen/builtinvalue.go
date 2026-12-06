package codegen

import (
	"fmt"
	"sort"
	"strings"

	"github.com/135yshr/meow/pkg/builtins"
)

// HasBuiltinValue reports whether a builtin of that name can be named as a
// value.
//
// Every builtin can: pkg/builtins names the Go function each one is reached
// by, alongside its arity, so there is no second table here to fall out of
// step with the checker. TestEveryAcceptedBuiltinCanBeNamedAsAValue still
// holds the two in step.
func HasBuiltinValue(name string) bool {
	b, ok := builtins.Lookup(name)
	return ok && b.Go != ""
}

// BuiltinValueNames lists every builtin that can be named as a value, in order.
func BuiltinValueNames() []string {
	var names []string
	for _, name := range builtins.Names() {
		if HasBuiltinValue(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// genBuiltinValue emits a builtin named rather than called, as the value it
// has to be for anything holding a function to take it.
func (g *Generator) genBuiltinValue(name string) (string, bool) {
	b, ok := builtins.Lookup(name)
	if !ok || b.Go == "" {
		return "", false
	}
	if b.Const {
		// A builtin that is a value is the Go variable that holds it.
		return b.Go, true
	}
	call, arity := b.Go, b.Arity
	if strings.HasPrefix(call, "meow_testing.") {
		g.ensureImport("testing")
	}

	var body string
	switch arity {
	case builtins.Variadic:
		body = fmt.Sprintf("%s(__a...)", call)
	default:
		args := make([]string, arity)
		for i := range args {
			args[i] = fmt.Sprintf("__a[%d]", i)
		}
		body = fmt.Sprintf("%s(%s)", call, strings.Join(args, ", "))
	}
	return fmt.Sprintf("meow.BuiltinFunc(%q, %d, func(__a ...meow.Value) meow.Value { return %s })",
		name, arity, body), true
}
