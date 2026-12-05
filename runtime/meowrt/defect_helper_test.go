package meowrt

// defectAsFurball runs fn and answers with what it gave; a defect it ends in
// is answered as a *Furball with the defect's message, so that a test can ask
// what a misuse said without a recover of its own.
func defectAsFurball(fn func() Value) (result Value) {
	defer func() {
		if r := recover(); r != nil {
			v, ok := AsViolation(r)
			if !ok || v.Kind != KindDefect {
				panic(r)
			}
			result = &Furball{Message: v.Message}
		}
	}()
	return fn()
}
