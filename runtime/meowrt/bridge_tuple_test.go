package meowrt_test

import (
	"net"
	"strings"
	"testing"

	meow "github.com/135yshr/meow/runtime/meowrt"
)

// Several results of a Go function, with no out-parameter, come back as a
// tuple: the same shape the out-parameters give, and the one the checker types.
func TestSeveralGoResultsAreATuple(t *testing.T) {
	got := meow.CallGo("strings.Cut", strings.Cut, meow.NewString("a=b"), meow.NewString("="))
	tup, ok := got.(*meow.Tuple)
	if !ok {
		t.Fatalf("got a %s, want a Tuple", got.Type())
	}
	if len(tup.Elems) != 3 || tup.Elems[0].String() != "a" || tup.Elems[1].String() != "b" || tup.Elems[2].String() != "true" {
		t.Errorf("got %s", tup)
	}
}

func TestSeveralGoResultsAndAnErrorAreAnOkOfATuple(t *testing.T) {
	got := meow.CallGo("net.SplitHostPort", net.SplitHostPort, meow.NewString("example.com:80"))
	inner := meow.UnwrapOr(got, meow.NewUnit())
	tup, ok := inner.(*meow.Tuple)
	if !ok {
		t.Fatalf("got a %s inside the Ok, want a Tuple", inner.Type())
	}
	if len(tup.Elems) != 2 || tup.Elems[0].String() != "example.com" || tup.Elems[1].String() != "80" {
		t.Errorf("got %s", tup)
	}
}
