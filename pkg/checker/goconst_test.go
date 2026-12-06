package checker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

// The checker tells a Go constant from a Go variable of the same type, which
// the type alone cannot: a *uint64 variable is a UInt, as is a big constant,
// and codegen converts only the constant.
func TestCheckerRecordsWhichGoMembersAreConstants(t *testing.T) {
	gp := fakeGo{
		"p.big": {Kind: types.GoConstMember, Path: "p", Name: "Big", Type: types.UIntType{}},
		"p.ptr": {Kind: types.GoVarMember, Path: "p", Name: "Ptr", Type: types.UIntType{}},
	}
	info, errs := goCheck(t, "nab go \"p\"\nnyan a = p.big\nnyan b = p.ptr\n", gp)
	if len(errs) != 0 {
		t.Fatal(messages(errs))
	}
	if len(info.GoConsts) != 1 {
		t.Fatalf("GoConsts holds %d members, want only p.big", len(info.GoConsts))
	}
	for m := range info.GoConsts {
		if m.Member != "big" {
			t.Errorf("GoConsts holds %s, want big", m.Member)
		}
	}
}
