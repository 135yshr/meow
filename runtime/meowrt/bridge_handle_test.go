package meowrt_test

import (
	"hash/fnv"
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
)

// fnv.New64a is a pointer to a uint64 with methods. Read as a number, a write
// landed on a copy and the hash stayed that of nothing.
func TestAHashIsAHandleWhoseWritesTakeEffect(t *testing.T) {
	h := meowrt.CallGo("new64a", func() any { return fnv.New64a() })
	meowrt.CallMember(h, "write", meowrt.NewList(meowrt.NewByte('n'), meowrt.NewByte('y'), meowrt.NewByte('a'), meowrt.NewByte('n')))

	want := fnv.New64a()
	want.Write([]byte("nyan"))
	got := meowrt.CallMember(h, "sum64")
	if o, ok := got.(*meowrt.Opaque); !ok || o.V.(uint64) != want.Sum64() {
		t.Errorf("sum64 = %v, want %d", got, want.Sum64())
	}
}
