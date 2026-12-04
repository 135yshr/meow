package meowtest

import (
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
)

func ints(xs ...int64) []meowrt.Value {
	out := make([]meowrt.Value, len(xs))
	for i, x := range xs {
		out[i] = meowrt.NewInt(x)
	}
	return out
}

func failIf(cond bool) *Failure {
	if cond {
		return &Failure{Kind: FailAssert, Msg: "failed"}
	}
	return nil
}

func TestShrinkIntToBoundary(t *testing.T) {
	prop := func(a []meowrt.Value) *Failure { return failIf(a[0].(*meowrt.Int).Val >= 10) }
	got, _, _ := Shrink(prop, []Gen{IntGen()}, ints(98765), &Failure{Kind: FailAssert})
	if got[0].String() != "10" {
		t.Errorf("shrunk to %s, want 10", got[0])
	}
}

func TestShrinkListToMinimalLength(t *testing.T) {
	prop := func(a []meowrt.Value) *Failure { return failIf(len(a[0].(*meowrt.List).Items) >= 3) }
	in := meowrt.NewList(ints(9, 8, 7, 6, 5, 4, 3, 2, 1, 100, 200, 300, 400, 500, 600)...)
	got, _, _ := Shrink(prop, []Gen{ListGen(IntGen())}, []meowrt.Value{in}, &Failure{Kind: FailAssert})
	if s := got[0].String(); len(got[0].(*meowrt.List).Items) != 3 {
		t.Fatalf("shrunk to %s, want 3 elements", s)
	}
	for _, e := range got[0].(*meowrt.List).Items {
		if e.String() != "0" {
			t.Errorf("element %s did not shrink to 0", e)
		}
	}
}

func TestShrinkArgsIndependently(t *testing.T) {
	prop := func(a []meowrt.Value) *Failure {
		return failIf(a[0].(*meowrt.Int).Val >= 5 && a[1].(*meowrt.Int).Val >= 7)
	}
	got, _, _ := Shrink(prop, []Gen{IntGen(), IntGen()}, ints(1000, 2000), &Failure{Kind: FailAssert})
	if got[0].String() != "5" || got[1].String() != "7" {
		t.Errorf("shrunk to %s, %s; want 5, 7", got[0], got[1])
	}
}

func TestShrinkStopsAtStepLimit(t *testing.T) {
	// A shrinker that always offers a "simpler" value that still fails.
	endless := Gen{Name: "endless", Shrink: func(v meowrt.Value) []meowrt.Value {
		return []meowrt.Value{meowrt.NewInt(v.(*meowrt.Int).Val + 1)}
	}}
	prop := func([]meowrt.Value) *Failure { return failIf(true) }
	got, _, steps := Shrink(prop, []Gen{endless}, ints(0), &Failure{Kind: FailAssert})
	if steps != MaxShrinkSteps {
		t.Errorf("steps = %d, want %d", steps, MaxShrinkSteps)
	}
	if got[0].String() != "1000" {
		t.Errorf("returned %s, want the last failing input 1000", got[0])
	}
}

func TestShrinkAlwaysFailingReachesMinimum(t *testing.T) {
	prop := func([]meowrt.Value) *Failure { return failIf(true) }
	got, _, steps := Shrink(prop, []Gen{IntGen()}, ints(98765), &Failure{Kind: FailAssert})
	if got[0].String() != "0" || steps > MaxShrinkSteps {
		t.Errorf("got %s in %d steps", got[0], steps)
	}
}

func TestShrinkKeepsFailureKind(t *testing.T) {
	// Fails by assertion above 100, but panics for 0 <= x < 50.
	prop := func(a []meowrt.Value) *Failure {
		x := a[0].(*meowrt.Int).Val
		switch {
		case x >= 100:
			return &Failure{Kind: FailAssert}
		case x < 50:
			return &Failure{Kind: FailPanic}
		}
		return nil
	}
	got, f, _ := Shrink(prop, []Gen{IntGen()}, ints(5000), &Failure{Kind: FailAssert})
	if got[0].String() != "100" || f.Kind != FailAssert {
		t.Errorf("got %s kind %d; want 100 by assertion", got[0], f.Kind)
	}
}

func TestShrinkStringAndSized(t *testing.T) {
	prop := func(a []meowrt.Value) *Failure { return failIf(len([]rune(a[0].(*meowrt.String).Val)) >= 2) }
	got, _, _ := Shrink(prop, []Gen{StringGen()}, []meowrt.Value{meowrt.NewString("日本語猫")}, &Failure{Kind: FailAssert})
	if got[0].String() != "aa" {
		t.Errorf("string shrunk to %q, want aa", got[0])
	}
	g, _ := GenFor("int8")
	prop = func(a []meowrt.Value) *Failure { return failIf(meowrt.AsSized[int64](a[0]) <= -20) }
	got, _, _ = Shrink(prop, []Gen{g}, []meowrt.Value{meowrt.NewSized(meowrt.KInt8, int64(-128))}, &Failure{Kind: FailAssert})
	if got[0].String() != "-20" {
		t.Errorf("int8 shrunk to %s, want -20", got[0])
	}
}
