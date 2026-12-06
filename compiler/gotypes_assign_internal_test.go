package compiler

import (
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

func TestGoMembersSayWhatIsAssignableToAnInterface(t *testing.T) {
	pkg := memPackage(t, "example.com/p", `package p
type Reader interface{ Read() int }
type File struct{}
func (f *File) Read() int { return 0 }
type Other struct{}
`)
	named := func(n string) types.GoType { return convertGoType(pkg.Scope().Lookup(n).Type()).(types.GoType) }
	reader, file, other := named("Reader"), named("File"), named("Other")
	a, ok := file.Members.(types.GoAssigner)
	if !ok {
		t.Fatal("a type's members should say what it is assignable to")
	}
	if !a.AssignableTo(reader) {
		t.Error("*File has Read, so a File value passes as a Reader")
	}
	if other.Members.(types.GoAssigner).AssignableTo(reader) {
		t.Error("Other has no Read")
	}
}
