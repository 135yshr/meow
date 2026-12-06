package meowrt_test

import (
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
)

func TestAPointerToAUIntIsReadAndKeptAndReadAgain(t *testing.T) {
	n := uint64(5)
	made := meowrt.CallGo("count", func() *uint64 { return &n })
	if made.Type() != "UInt" || made.String() != "5" {
		t.Fatalf("got %s %q", made.Type(), made.String())
	}
	n = 9
	got := meowrt.CallGo("read", func(p *uint64) uint64 { return *p }, made)
	if got.String() != "9" {
		t.Errorf("handed on: got %q", got.String())
	}
	if deref := meowrt.CallMember(made, "deref"); deref.String() != "9" {
		t.Errorf("deref: got %q", deref.String())
	}
}
