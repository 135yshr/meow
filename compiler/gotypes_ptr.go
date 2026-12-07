package compiler

import (
	gotypes "go/types"

	"github.com/135yshr/meow/pkg/types"
)

// plainPointee reports whether t, what a Go pointer points at, is a number,
// text or bool as the runtime reads it: a pointer to one is a value of its own
// in a program, not the number or text it points at.
func plainPointee(t gotypes.Type) bool {
	switch t := gotypes.Unalias(t).(type) {
	case *gotypes.Basic:
		return !types.IsAny(convertBasic(t))
	case *gotypes.Named:
		b, ok := t.Underlying().(*gotypes.Basic)
		return ok && !types.IsAny(convertBasic(b)) && t.Obj().Pkg() != nil
	}
	return false
}

// convertPlainPointer is the type of a pointer to a plain number or text. It
// reads as a Go value (so nil is (), and it can be compared with it), and its
// one member of its own is deref, which reads what it points at now.
func convertPlainPointer(elem gotypes.Type) types.Type {
	pointee := convertGoType(elem)
	members := ptrMembers{pointee: pointee}
	if n, ok := gotypes.Unalias(elem).(*gotypes.Named); ok {
		// The methods of a named kind (time.Duration) stay reachable.
		members.inner = newGoMembers(n)
	}
	return types.GoType{Pointee: pointee, PointeeGo: gotypes.TypeString(elem, nil), Members: members}
}

// ptrMembers are the members of a pointer to a plain kind: deref, and the
// methods of the named kind it points at, if any.
type ptrMembers struct {
	pointee types.Type
	inner   types.GoMembers
}

const derefName = "Deref"

// Lookup implements types.GoMembers.
func (m ptrMembers) Lookup(name string) (types.GoSelector, bool) {
	if name == derefName {
		return types.GoSelector{Kind: types.GoMethodMember, Name: name, Func: &types.GoFunc{Results: []types.Type{m.pointee}}}, true
	}
	if m.inner != nil {
		return m.inner.Lookup(name)
	}
	return types.GoSelector{}, false
}

// AssignableTo implements types.GoAssigner: a pointer to a named kind passes
// where an interface that the kind's methods satisfy is wanted.
func (m ptrMembers) AssignableTo(dst types.GoType) bool {
	a, ok := m.inner.(types.GoAssigner)
	return ok && a.AssignableTo(dst)
}

// Names implements types.GoMembers.
func (m ptrMembers) Names() []string {
	names := []string{derefName}
	if m.inner != nil {
		names = append(names, m.inner.Names()...)
	}
	return names
}
