package meowrt_test

import (
	"testing"

	meow "github.com/135yshr/meow/runtime/meowrt"
)

func TestTuplePrintsLikeAList(t *testing.T) {
	tup := meow.NewTuple(meow.NewInt(1), meow.NewString("a"), meow.NewTuple(meow.NewBool(true), meow.NewUnit()))
	if got, want := tup.String(), "(1, a, (true, ()))"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := meow.NewList(meow.NewInt(1), meow.NewString("a")).String(), "[1, a]"; got != want {
		t.Errorf("a list prints %q, want %q: a tuple prints its strings the same way", got, want)
	}
}

func TestTuplesCompareByValue(t *testing.T) {
	mk := func(a int64, s string) meow.Value { return meow.NewTuple(meow.NewInt(a), meow.NewString(s)) }
	for _, tc := range []struct {
		a, b meow.Value
		want bool
	}{
		{mk(1, "a"), mk(1, "a"), true},
		{mk(1, "a"), mk(2, "a"), false},
		{mk(1, "a"), mk(1, "b"), false},
		{meow.NewTuple(meow.NewInt(1), meow.NewInt(2)), meow.NewTuple(meow.NewInt(1), meow.NewInt(2), meow.NewInt(3)), false},
	} {
		got := meow.Equal(tc.a, tc.b).(*meow.Bool).Val
		if got != tc.want {
			t.Errorf("%s == %s is %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
	if meow.NotEqual(mk(1, "a"), mk(1, "a")).(*meow.Bool).Val {
		t.Error("equal tuples are not unequal")
	}
}

func TestMatchTupleAndElements(t *testing.T) {
	tup := meow.NewTuple(meow.NewInt(1), meow.NewInt(2))
	if !meow.MatchTuple(tup, 2) || meow.MatchTuple(tup, 3) || meow.MatchTuple(meow.NewList(meow.NewInt(1), meow.NewInt(2)), 2) {
		t.Error("a tuple matches only a tuple of its own size")
	}
	if got := meow.TupleElem(tup, 1).(*meow.Int).Val; got != 2 {
		t.Errorf("element 1 is %d", got)
	}
	if meow.TupleOf(tup, 2) != meow.Value(tup) {
		t.Error("TupleOf answers the tuple itself")
	}
	for name, f := range map[string]func(){
		"wrong size":      func() { meow.TupleOf(tup, 3) },
		"not a tuple":     func() { meow.TupleOf(meow.NewInt(1), 2) },
		"element missing": func() { meow.TupleElem(tup, 5) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: want a defect", name)
				}
			}()
			f()
		}()
	}
}

func tupleOk(n int64) meow.Value   { return meow.Ok(meow.NewInt(n)) }
func tupleErr(s string) meow.Value { return meow.Err(meow.NewString(s)) }

func TestSiftSplitsAndKeepsOrder(t *testing.T) {
	got := meow.Sift(meow.NewList(tupleOk(1), tupleErr("a"), tupleOk(2), tupleErr("b"), tupleOk(3)))
	if want := "([1, 2, 3], [a, b])"; got.String() != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if got := meow.Sift(meow.NewList()); got.String() != "([], [])" {
		t.Errorf("sift of nothing is %s", got)
	}
}

func TestSiftOfAnythingButResultsIsADefect(t *testing.T) {
	for name, v := range map[string]meow.Value{
		"a list of ints": meow.NewList(meow.NewInt(1)),
		"not a list":     meow.NewInt(1),
		"an option":      meow.Some(meow.NewInt(1)),
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: want a defect", name)
				}
			}()
			if f, ok := meow.Sift(v).(*meow.Furball); ok {
				panic(f.Msg())
			}
		}()
	}
}
