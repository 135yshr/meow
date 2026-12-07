package types

import "path"

// GoType is a type a Go package declares: url.URL, http.Response,
// time.Duration. It is nominal and neutral: the checker knows a package and a
// name, and asks for what is inside only when a program reaches for it, so a
// type that refers to itself (http.Response and http.Request) is never
// expanded.
//
// A pointer and a value of the type are the same GoType.
type GoType struct {
	// Pkg is the import path of the package ("net/url").
	Pkg string
	// PkgName is the name the package declares for itself ("url"), which is
	// how a type is written. Empty means the last element of Pkg.
	PkgName string
	// Name is the type's name as Go spells it ("URL").
	Name string
	// Repr is the type the runtime reads a value of this type as, when it is
	// not a value of Go's own kind: time.Duration is read as an int, time.Time
	// as a string, url.Values as a dict. A GoType with a Repr and its Repr are
	// compatible in both directions. Nil for a type read as a handle or a
	// record.
	Repr Type
	// Members finds the fields and methods of the type by name, on demand. Nil
	// when nothing is known of them.
	Members GoMembers
	// Pointee is set when this is a pointer to a plain number or text
	// (*int, *string): a value of its own, not the number or text it points at,
	// and nil (a ()) when it points at nothing. Pkg and Name are empty then, and
	// .deref() reads what it points at now.
	Pointee Type
	// PointeeGo is the Go type the pointer points at, as Go spells it (int,
	// int64, time.Duration). Pointee is what .deref() reads it as, which
	// several Go types share; two pointers are the same type only when this
	// agrees too.
	PointeeGo string
}

// GoMembers is how a GoType's fields and methods are found. It is lazy on
// purpose: nothing a member refers to is resolved until it is asked for.
type GoMembers interface {
	// Lookup finds the exported field or method named exactly name, as Go
	// spells it, promoted ones included. A method is found on a value as well
	// as on a pointer.
	Lookup(name string) (GoSelector, bool)
	// Names are the exported fields and methods, sorted.
	Names() []string
}

// GoAssigner is what a GoType's Members may also answer: whether a value of the
// type can be passed where dst is wanted, which for an interface is Go's own
// rule of assignability. It is how the checker accepts a strings.Reader where
// an io.Reader is wanted without knowing go/types.
type GoAssigner interface {
	AssignableTo(dst GoType) bool
}

// GoSelector is a field or a method of a GoType.
type GoSelector struct {
	// Kind is GoFieldMember or GoMethodMember.
	Kind GoMemberKind
	// Name is the member's name as Go spells it.
	Name string
	// Type is the type of a field. It is nil for a method, which has Func.
	Type Type
	// Func is the signature of a method, receiver left out; nil for a field,
	// and for a method that is not checked (a generic one).
	Func *GoFunc
}

func (g GoType) pkgName() string {
	if g.PkgName != "" {
		return g.PkgName
	}
	return path.Base(g.Pkg)
}

func (g GoType) String() string {
	if g.Pointee != nil {
		return "*" + g.Pointee.String()
	}
	return g.pkgName() + "." + g.Name
}

// Equals is the package and the name; neither Repr nor Members matter. A type
// that has a Repr also equals what it is read as.
func (g GoType) Equals(t Type) bool {
	if o, ok := Unwrap(t).(GoType); ok {
		if g.Pointee != nil || o.Pointee != nil {
			return g.Pointee != nil && o.Pointee != nil && g.PointeeGo == o.PointeeGo && g.Pointee.Equals(o.Pointee)
		}
		return g.Pkg == o.Pkg && g.Name == o.Name
	}
	return g.Repr != nil && Peel(g.Repr).Equals(t)
}

// Peel is Unwrap, and also reads a GoType that has a Repr as the type it is
// read as. The types that Equals compares through it, so that a
// time.Duration and an int agree in whichever place they meet, however deep.
func Peel(t Type) Type {
	for {
		t = Unwrap(t)
		g, ok := t.(GoType)
		if !ok || g.Repr == nil {
			return t
		}
		t = g.Repr
	}
}
