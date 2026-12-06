package types

import (
	"errors"
	"fmt"
	"strings"
)

// GoMemberKind says what a name on a Go package is.
type GoMemberKind int

// The kinds of member a Go package exports.
const (
	GoFuncMember GoMemberKind = iota + 1
	GoVarMember
	GoConstMember
	GoTypeMember
	// GoFieldMember and GoMethodMember are what a name on a GoType's value is.
	GoFieldMember
	GoMethodMember
)

// GoMember is a name a program wrote on a Go package, settled to the one Go
// knows.
type GoMember struct {
	Kind GoMemberKind
	// Path is the import path of the package.
	Path string
	// Name is the member's name as Go spells it (RFC3339 for time.rfc3339).
	Name string
	// Type is the type of a variable or constant, and the GoType a type
	// member declares. It is nil for a function: that has Func.
	Type Type
	// Func is the signature of a function. It is nil for anything else, and
	// for a function that is not checked (a generic one).
	Func *GoFunc
}

// GoPackages is what the checker can ask about the Go packages a program
// imports with `nab go`. It is neutral on purpose: the checker does not know
// how the packages were read, so a program checked with no Go packages (the
// playground, verify, export) needs none of it.
type GoPackages interface {
	// Member finds the member of the package imported as path that the program
	// meant by written, in the program's spelling, by the rule the generator
	// uses: Go's own spelling first, then one name that differs in case alone.
	//
	// The error is a *GoMemberError when the package has no such member or
	// several, and wraps ErrGoUnavailable when the package could not be read at
	// all.
	Member(path, written string) (GoMember, error)
}

// ErrGoUnavailable marks a package that could not be read, as opposed to one
// that was read and lacks a name. The checker leaves what comes from such a
// package undetermined, and the build reports the real cause.
var ErrGoUnavailable = errors.New("the Go package could not be read")

// GoMemberError says a Go package has no member, or several, of the name
// written.
type GoMemberError struct {
	Path    string
	Written string
	// Candidates are the names that matched in case alone, sorted. It is empty
	// when nothing matched.
	Candidates []string
}

func (e *GoMemberError) Error() string {
	if len(e.Candidates) > 0 {
		return fmt.Sprintf("Go package %q has several names for %s (%s)", e.Path, e.Written, strings.Join(e.Candidates, ", "))
	}
	return fmt.Sprintf("Go package %q has no member for %s", e.Path, e.Written)
}
