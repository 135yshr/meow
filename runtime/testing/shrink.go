package meowtest

import "github.com/135yshr/meow/runtime/meowrt"

// MaxShrinkSteps is how many candidates Shrink tries before it gives up and
// returns the smallest failing input it has found so far.
const MaxShrinkSteps = 1000

// FailKind tells apart the ways a property can fail. Shrinking follows only
// one kind: an input that fails another way is a different bug.
type FailKind int

const (
	// FailAssert is a failed assertion.
	FailAssert FailKind = iota + 1
	// FailPanic is a panic inside the property.
	FailPanic
	// FailViolation is a contract that broke inside the property: a defect, not
	// an error, so it is its own kind and shrinking does not wander from it
	// into an ordinary failure or the other way.
	FailViolation
)

// Failure is what a property reports when an input fails it.
type Failure struct {
	Kind FailKind
	Msg  string
	// Said is Msg in the program's voice, for the report; empty means Msg.
	Said string
	// Violation is the broken contract, for a FailViolation.
	Violation *meowrt.Violation
}

// said is what the report shows for f.
func (f *Failure) said() string {
	if f.Said != "" {
		return f.Said
	}
	return meowrt.Say(f.Msg)
}

// Property runs the property on one input. It returns nil when the input
// passes.
type Property func(args []meowrt.Value) *Failure

// Shrink makes a failing input smaller. args failed prop with first; gens
// shrink each argument on its own, in turn, and a candidate is kept only if
// prop still fails it with the same kind of failure as first. It stops when
// no argument can be made smaller, or after MaxShrinkSteps candidates, and
// returns the smallest failing input, the failure it gave, and the number of
// candidates tried.
func Shrink(prop Property, gens []Gen, args []meowrt.Value, first *Failure) ([]meowrt.Value, *Failure, int) {
	cur := append([]meowrt.Value(nil), args...)
	curFail := first
	steps := 0
	for progress := true; progress; {
		progress = false
		for i := range cur {
			for improved := true; improved; {
				improved = false
				for _, cand := range gens[i].Shrink(cur[i]) {
					if steps >= MaxShrinkSteps {
						return cur, curFail, steps
					}
					if cand.String() == cur[i].String() {
						continue // not simpler: a wrapped-around candidate
					}
					steps++
					trial := append([]meowrt.Value(nil), cur...)
					trial[i] = cand
					if f := prop(trial); f != nil && f.Kind == first.Kind {
						cur, curFail = trial, f
						improved, progress = true, true
						break
					}
				}
			}
		}
	}
	return cur, curFail, steps
}

// shrinkInt64 lists integers nearer 0 than x, the nearest first: 0, the
// negation of a negative x, then x moved toward 0 by halves of its size.
func shrinkInt64(x int64) []int64 {
	if x == 0 {
		return nil
	}
	out := []int64{0}
	if x < 0 && -x > 0 {
		out = append(out, -x)
	}
	for d := x / 2; d != 0; d /= 2 {
		out = append(out, x-d)
	}
	return out
}

// shrinkUint64 lists unsigned integers nearer 0 than x, the nearest first: 0,
// then x moved toward 0 by halves of its size. Nothing goes below 0.
func shrinkUint64(x uint64) []uint64 {
	if x == 0 {
		return nil
	}
	out := []uint64{0}
	for d := x / 2; d != 0; d /= 2 {
		out = append(out, x-d)
	}
	return out
}
