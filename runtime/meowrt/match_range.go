package meowrt

// MatchRangeValue checks whether v lies within the inclusive range [low, high]
// where the bounds are arbitrary expressions (negative numbers, variables)
// evaluated at the match site. A bound that is not a number, or a subject that
// is not a number, never matches.
func MatchRangeValue(v, low, high Value) bool {
	// A UInt compares with UInts alone, and exactly: a float cannot tell
	// neighbours apart past 2^53, and an Int is no UInt.
	if vu, ok := v.(*UInt); ok {
		lu, lok := low.(*UInt)
		hu, hok := high.(*UInt)
		return lok && hok && vu.Val >= lu.Val && vu.Val <= hu.Val
	}
	lo, ok := numericBound(low)
	if !ok {
		return false
	}
	hi, ok := numericBound(high)
	if !ok {
		return false
	}
	// Integers compare exactly; anything involving a float compares as float.
	if vi, ok := v.(*Int); ok {
		if li, ok := low.(*Int); ok {
			if hi2, ok := high.(*Int); ok {
				return vi.Val >= li.Val && vi.Val <= hi2.Val
			}
		}
	}
	switch x := v.(type) {
	case *Int:
		return float64(x.Val) >= lo && float64(x.Val) <= hi
	case *Float:
		return x.Val >= lo && x.Val <= hi
	default:
		return false
	}
}

func numericBound(v Value) (float64, bool) {
	switch x := v.(type) {
	case *Int:
		return float64(x.Val), true
	case *Float:
		return x.Val, true
	default:
		return 0, false
	}
}
