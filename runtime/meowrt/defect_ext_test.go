package meowrt_test

import "github.com/135yshr/meow/runtime/meowrt"

// defectAsFurball runs fn and answers with what it gave; a defect it ends in
// is answered as a *Furball with the defect's message, so that a test can ask
// what a misuse said without a recover of its own.
func defectAsFurball(fn func() meowrt.Value) (result meowrt.Value) {
	defer func() {
		if r := recover(); r != nil {
			v, ok := meowrt.AsViolation(r)
			if !ok || v.Kind != meowrt.KindDefect {
				panic(r)
			}
			result = &meowrt.Furball{Message: v.Message}
		}
	}()
	return fn()
}
