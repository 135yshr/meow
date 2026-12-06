package meowrt

import "strings"

// The Result the language predeclares: Ok(value) and Err(error), an ordinary
// sum like Option. Generated code and the interpreter build one of a program's
// own sums by the name of its variant, and these build the predeclared one the
// same way, so that a builtin or a Go call can answer with a value a match
// takes apart.

// Ok is the Result that holds v.
func Ok(v Value) Value {
	return NewVariant("Result", "Ok", []string{"value"}, v)
}

// Err is the Result that holds the error e.
func Err(e Value) Value {
	return NewVariant("Result", "Err", []string{"error"}, e)
}

// ErrOf is the Result of a failure that came from outside the program, with
// the message the runtime gives it: an error value is what it holds.
func ErrOf(format string, args ...any) Value {
	return Err(NewFurball(format, args...))
}

// resultKitty reads v as a variant of the predeclared Result.
func resultKitty(v Value) (*Kitty, bool) {
	k, ok := v.(*Kitty)
	if !ok || k.Sum != "Result" || (k.TypeName != "Ok" && k.TypeName != "Err") || len(k.FieldNames) != 1 {
		return nil, false
	}
	return k, true
}

// IsErr reports whether v is an Err.
func IsErr(v Value) bool {
	k, ok := resultKitty(v)
	return ok && k.TypeName == "Err"
}

// TryIsErr is the test `?` makes of the value it is applied to: it is an Err.
// A value that is no Result at all is a defect, since `?` takes one.
func TryIsErr(v Value) bool {
	k, ok := resultKitty(v)
	if !ok {
		Defect("Hiss! %s needs %s (%s or %s), got %s, nya~", "?", withArticle(Word("Result")), Word("Ok"), Word("Err"), v.Type())
		return false
	}
	return k.TypeName == "Err"
}

// TryValue is the value inside the Ok that `?` was applied to.
func TryValue(v Value) Value {
	k, ok := resultKitty(v)
	if !ok || k.TypeName != "Ok" {
		return Defect("Hiss! %s needs %s to take the value out of, got %s, nya~", "?", withArticle(Word("Ok")), v.Type())
	}
	return k.Fields[k.FieldNames[0]]
}

// TryError is the error inside the Err that `?` was applied to.
func TryError(v Value) Value {
	k, ok := resultKitty(v)
	if !ok || k.TypeName != "Err" {
		return Defect("Hiss! %s needs %s to take the error out of, got %s, nya~", "?", withArticle(Word("Err")), v.Type())
	}
	return k.Fields[k.FieldNames[0]]
}

// TryEnd is what `?` does to an Err where there is no function to return it
// from, the top level of a program and a test: it ends the program, or fails
// the test, with the error reported. It reports as a failed assertion does,
// since both are the program saying that what it expected did not hold.
func TryEnd(e Value) Value {
	var msg string
	switch e := e.(type) {
	case *Furball:
		msg = e.Msg()
	case *String:
		msg = "Hiss! " + e.Val
	default:
		msg = structuredMessage(e)
	}
	panic(AssertionFailure{Message: msg})
}

// withArticle puts "a" or "an" before a word: an Ok, a tumbled.
func withArticle(w string) string {
	if w != "" && strings.ContainsRune("AEIOUaeiou", rune(w[0])) {
		return "an " + w
	}
	return "a " + w
}
