package meowrt

// MatchRange checks if a value is within an integer range [low, high].
func MatchRange(v Value, low, high int64) bool {
	switch v := v.(type) {
	case *Int:
		return v.Val >= low && v.Val <= high
	case *Float:
		return v.Val >= float64(low) && v.Val <= float64(high)
	default:
		return false
	}
}

// MatchValue checks if two values are equal.
func MatchValue(v, pattern Value) bool {
	return Equal(v, pattern).IsTruthy()
}

// MatchConstructor reports whether v was built by the named constructor with
// the given number of fields — a variant, a kitty or a collar. It is the test a
// constructor pattern such as Some(x) makes before its fields are looked at.
func MatchConstructor(v Value, name string, arity int) bool {
	k, ok := v.(*Kitty)
	return ok && k.TypeName == name && len(k.FieldNames) == arity
}

// ConstructorField returns the i-th field of a value MatchConstructor has
// accepted, in declaration order.
func ConstructorField(v Value, i int) Value {
	k, ok := v.(*Kitty)
	if !ok || i < 0 || i >= len(k.FieldNames) {
		return NewFurball("Hiss! no field %d to match, nya~", i)
	}
	return k.Fields[k.FieldNames[i]]
}
