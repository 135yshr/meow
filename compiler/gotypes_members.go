package compiler

import (
	"go/token"
	gotypes "go/types"
	"slices"

	"github.com/135yshr/meow/pkg/types"
)

// goMembers finds the fields and methods of a named Go type by name. It
// answers from go/types each time it is asked, so the type a field has is
// converted only when somebody looks the field up.
type goMembers struct {
	named *gotypes.Named
}

func newGoMembers(n *gotypes.Named) types.GoMembers { return goMembers{named: n} }

// receiver is the type whose method set a program sees: a pointer to the
// named type, so that a pointer-receiver method is there on a value too (the
// runtime calls it the same way). An interface has no pointer form.
func (m goMembers) receiver() gotypes.Type {
	if gotypes.IsInterface(m.named) {
		return m.named
	}
	return gotypes.NewPointer(m.named)
}

// Lookup implements types.GoMembers.
func (m goMembers) Lookup(name string) (types.GoSelector, bool) {
	if !token.IsExported(name) {
		return types.GoSelector{}, false
	}
	obj, _, _ := gotypes.LookupFieldOrMethod(m.receiver(), true, m.named.Obj().Pkg(), name)
	switch obj := obj.(type) {
	case *gotypes.Var:
		if obj.IsField() {
			return types.GoSelector{Kind: types.GoFieldMember, Name: name, Type: convertResult(obj.Type())}, true
		}
	case *gotypes.Func:
		return types.GoSelector{Kind: types.GoMethodMember, Name: name, Func: convertSignature(obj.Type().(*gotypes.Signature))}, true
	}
	return types.GoSelector{}, false
}

// Names implements types.GoMembers.
func (m goMembers) Names() []string {
	seen := map[string]bool{}
	ms := gotypes.NewMethodSet(m.receiver())
	for sel := range ms.Methods() {
		if n := sel.Obj().Name(); token.IsExported(n) {
			seen[n] = true
		}
	}
	collectFields(m.named, seen, map[*gotypes.Named]bool{})
	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

// collectFields adds the exported fields of t, and of the structs it embeds.
func collectFields(t gotypes.Type, seen map[string]bool, visited map[*gotypes.Named]bool) {
	if p, ok := t.(*gotypes.Pointer); ok {
		t = p.Elem()
	}
	if n, ok := t.(*gotypes.Named); ok {
		if visited[n] {
			return
		}
		visited[n] = true
	}
	st, ok := t.Underlying().(*gotypes.Struct)
	if !ok {
		return
	}
	for f := range st.Fields() {
		if token.IsExported(f.Name()) {
			seen[f.Name()] = true
		}
		if f.Embedded() {
			collectFields(f.Type(), seen, visited)
		}
	}
}

// AssignableTo implements types.GoAssigner by Go's own rule. A value or a
// pointer to one of the type is what a program holds, so either may satisfy
// dst.
func (m goMembers) AssignableTo(dst types.GoType) bool {
	d, ok := dst.Members.(goMembers)
	if !ok {
		return false
	}
	return gotypes.AssignableTo(m.named, d.named) || gotypes.AssignableTo(gotypes.NewPointer(m.named), d.named)
}
