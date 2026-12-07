package compiler

import (
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

// A pointer to a number or text is a Go value of its own: the program reads
// what it points at with .deref(), and it can be nil.
func TestMapPointerToPlainKindToAPointerType(t *testing.T) {
	for decl, want := range map[string]string{
		"*int": "*int", "*uint64": "*uint", "*float64": "*float", "*string": "*string", "*bool": "*bool",
	} {
		got := mapped(t, "", decl)
		g, ok := got.(types.GoType)
		if !ok || g.Pointee == nil || got.String() != want {
			t.Errorf("%s maps to %#v (%s), want a pointer %s", decl, got, got, want)
			continue
		}
		if got.Equals(g.Pointee) || g.Pointee.Equals(got) {
			t.Errorf("%s is the same type as what it points at", decl)
		}
	}
	if !mapped(t, "", "*int").Equals(mapped(t, "", "*int")) || mapped(t, "", "*int").Equals(mapped(t, "", "*string")) {
		t.Error("pointers are equal when what they point at is")
	}
}

func TestMapPointerToPlainKindHasDeref(t *testing.T) {
	g := mapped(t, "", "*int").(types.GoType)
	sel, ok := g.Members.Lookup("Deref")
	if !ok || sel.Func == nil || len(sel.Func.Results) != 1 || !sel.Func.Results[0].Equals(types.IntType{}) {
		t.Errorf("got %+v", sel)
	}
}

func TestMapPointerToNamedKindKeepsItsMethods(t *testing.T) {
	g, ok := mapped(t, "import \"time\"", "*time.Duration").(types.GoType)
	if !ok || g.Pointee == nil {
		t.Fatalf("got %#v", g)
	}
	if _, has := g.Members.Lookup("String"); !has {
		t.Error("the methods of the kind are lost")
	}
}

// A pointer to a record or a list is still read through.
func TestMapPointerToOtherThingsIsStillReadThrough(t *testing.T) {
	imports := "type S struct{ A int }\n"
	for decl, want := range map[string]string{"*S": "p.S", "*[]int": "list[int]", "*[]string": "list[string]"} {
		if got := mapped(t, imports, decl); got.String() != want {
			t.Errorf("%s maps to %s, want %s", decl, got, want)
		}
	}
}

// Two pointers are the same type only when the Go type pointed at is: a *int
// is not a *int64, though both read as an int.
func TestMapPointerKeepsGoIdentity(t *testing.T) {
	if mapped(t, "", "*int").Equals(mapped(t, "", "*int64")) {
		t.Error("*int and *int64 are the same type")
	}
	if mapped(t, "", "*uint").Equals(mapped(t, "", "*uint64")) {
		t.Error("*uint and *uint64 are the same type")
	}
	if got := mapped(t, "", "*int64").String(); got != "*int" {
		t.Errorf("display is %s, want *int", got)
	}
}
