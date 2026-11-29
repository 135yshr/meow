package meowrt_test

import (
	"hash/fnv"
	"testing"
	"time"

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

// flag.Duration answers a *time.Duration, held because Duration has methods.
// Asked for a Duration, it is the Duration it points at, as in Go.
func TestAHeldPointerGoesWhereItsPointeeIsAsked(t *testing.T) {
	d := 90 * time.Minute
	made := meowrt.CallGo("duration", func() *time.Duration { return &d })
	d = 2 * time.Hour
	got := meowrt.CallGo("nanos", func(x time.Duration) int64 { return int64(x) }, made)
	if got.String() != "7200000000000" {
		t.Errorf("got %q, want the current value of the duration", got.String())
	}
}
