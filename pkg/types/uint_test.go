package types_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

func TestUIntType(t *testing.T) {
	u := types.UIntType{}
	if u.String() != "uint" {
		t.Errorf("String = %q", u.String())
	}
	if !u.Equals(types.UIntType{}) {
		t.Error("uint should equal uint")
	}
	if u.Equals(types.IntType{}) || (types.IntType{}).Equals(u) {
		t.Error("uint and int must not equal each other")
	}
	if !types.IsNumeric(u) {
		t.Error("uint is numeric")
	}
	if got := types.Spell(u, func(s string) string { return s + "!" }); got != "uint!" {
		t.Errorf("Spell = %q", got)
	}
}
