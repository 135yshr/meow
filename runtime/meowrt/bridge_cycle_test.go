package meowrt_test

import (
	"net/netip"
	"testing"
	"time"

	"github.com/135yshr/meow/runtime/meowrt"
)

// A map or slice that holds itself is met again through its interface and must
// be held, not read to the depth limit down every branch.
func TestAContainerThatHoldsItselfIsRead(t *testing.T) {
	m := map[string]any{}
	m["a"], m["b"] = m, m
	s := make([]any, 2)
	s[0], s[1] = s, s

	done := make(chan struct{})
	go func() {
		defer close(done)
		got := meowrt.CallGo("map", func() map[string]any { return m })
		_ = got.String()
		got = meowrt.CallGo("slice", func() []any { return s })
		_ = got.String()
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("reading a self-referencing container did not end")
	}

	// A small container with nothing cyclic reads as before, shared parts included.
	shared := []any{1}
	got := meowrt.CallGo("acyclic", func() []any { return []any{shared, shared} })
	if got.String() != "[[1], [1]]" {
		t.Errorf("got %q", got.String())
	}
}

// Parts shared without any cycle still fan out to every path through them. Past
// a budget, what is left is held rather than read two to the thirtieth times.
func TestSharedPartsAreNotReadOnceForEveryPath(t *testing.T) {
	var v any = []any{1}
	for range 30 {
		v = []any{v, v}
	}
	start := time.Now()
	got := meowrt.CallGo("shared", func() any { return v })
	if got.Type() != "List" {
		t.Fatalf("got %s", got.Type())
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("took %s", d)
	}
}

// A method that needs an address, called on a value held whole, runs on a copy;
// the answer is that copy read afresh, not the handle that never changed.
func TestACopiedReceiverIsReadAfreshAfterAMethodChangedIt(t *testing.T) {
	made := meowrt.CallGo("parse", func() netip.Addr { return netip.MustParseAddr("127.0.0.1") })
	got := meowrt.CallMember(made, "unmarshal_text", meowrt.NewList(
		meowrt.NewByte('1'), meowrt.NewByte('0'), meowrt.NewByte('.'), meowrt.NewByte('0'),
		meowrt.NewByte('.'), meowrt.NewByte('0'), meowrt.NewByte('.'), meowrt.NewByte('1')))
	if got.Type() == "Furball" {
		t.Fatalf("failed: %s", got)
	}
	if got.String() == made.String() {
		t.Errorf("still says %q, want the updated address", got.String())
	}
}
