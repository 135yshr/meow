package compiler

import (
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

func TestMethodSelectorCarriesItsSignature(t *testing.T) {
	pkg := memPackage(t, "example.com/p", "package p\ntype C struct{}\nfunc (c *C) Get(k string) (int, error) { return 0, nil }\n")
	g := convertGoType(pkg.Scope().Lookup("C").Type()).(types.GoType)
	sel, ok := g.Members.Lookup("Get")
	if !ok || sel.Func == nil || len(sel.Func.Params) != 1 || !sel.Func.Fails {
		t.Fatalf("got %+v, %v", sel, ok)
	}
}
