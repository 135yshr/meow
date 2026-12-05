package meowrt

import "math"

// Index evaluates the `container[key]` expression for any indexable value.
//
// It is the single implementation shared by the transpiler (pkg/codegen) and
// the tree-walking interpreter (pkg/interpreter), so `nums[0]` and `m["a"]`
// mean the same thing on both backends.
//
// Dispatch is on the runtime type of container, not on the static shape of the
// index expression:
//
//	List — key must be an Int; out-of-range is a defect (see List.Get).
//	Map  — key must be a String; a missing key is a defect (use get for an Option).
//
// Anything else, a key of the wrong kind or a failure used as one included, is
// a defect: the program asked for something that cannot be done.
func Index(container, key Value) Value {
	switch obj := container.(type) {
	case *List:
		i, f := TryAsInt(key)
		if f != nil {
			return Defect("%s", f.Msg())
		}
		// int is 32 bits on wasm, which backs the playground, so a large index
		// would wrap around and silently select a valid element.
		if i < math.MinInt || i > math.MaxInt {
			return Defect("Hiss! Index %d out of range, nya~", i)
		}
		return obj.Get(int(i))
	case *Map:
		k, f := TryAsString(key)
		if f != nil {
			return Defect("%s", f.Msg())
		}
		if v, ok := obj.Get(k); ok {
			return v
		}
		return Defect("Hiss! key %q not found, nya~", k)
	case nil:
		return Defect("Hiss! cannot index a missing value, nya~")
	default:
		return Defect("Hiss! cannot index %s, nya~", obj.Type())
	}
}
