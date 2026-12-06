package meowrt

import (
	"fmt"
	"strings"
)

// The Result the language predeclares: Ok(value) and Err(error), an ordinary
// sum like Option. Generated code and the interpreter build one of a program's
// own sums by the name of its variant, and these build the predeclared one the
// same way, so that a builtin or a Go call can answer with a value a match
// takes apart.

// Ok is the Result that holds v.
func Ok(v Value) Value {
	return NewVariant(SumResult, VariantOk, []string{"value"}, v)
}

// Err is the Result that holds the error e.
func Err(e Value) Value {
	return NewVariant(SumResult, VariantErr, []string{"error"}, e)
}

// ErrOf is the Result of a failure that came from outside the program and has
// no type of its own, such as the error a Go function returned: an Err that
// holds the text of the failure as a string.
func ErrOf(format string, args ...any) Value {
	return Err(NewString(fmt.Sprintf(format, args...)))
}

// tryKitty reads v as a variant of the predeclared Result or Option: the two
// things `?` is applied to.
func tryKitty(v Value) (*Kitty, bool) {
	k, ok := v.(*Kitty)
	if !ok {
		return nil, false
	}
	switch {
	case k.Sum == SumResult && (k.TypeName == VariantOk || k.TypeName == VariantErr) && len(k.FieldNames) == 1,
		k.Sum == SumOption && k.TypeName == VariantSome && len(k.FieldNames) == 1,
		k.Sum == SumOption && k.TypeName == VariantNone && len(k.FieldNames) == 0:
		return k, true
	}
	return nil, false
}

// IsErr reports whether v is an Err.
func IsErr(v Value) bool {
	k, ok := v.(*Kitty)
	return ok && k.Sum == SumResult && k.TypeName == VariantErr && len(k.FieldNames) == 1
}

// TryIsErr is the test `?` makes of the value it is applied to: it is an Err or
// a None, the failure to pass on. A value that is neither a Result nor an
// Option is a defect, since `?` takes one of them.
func TryIsErr(v Value) bool {
	k, ok := tryKitty(v)
	if !ok {
		Defect("Hiss! %s needs %s or %s (%s, %s, %s or %s), got %s, nya~", "?", withArticle(Word("Result")), withArticle(Word("Option")),
			Word("Ok"), Word("Err"), Word("Some"), Word("None"), v.Type())
		return false
	}
	return k.TypeName == VariantErr || k.TypeName == VariantNone
}

// TryValue is the value inside the Ok or the Some that `?` was applied to.
func TryValue(v Value) Value {
	k, ok := tryKitty(v)
	if !ok || (k.TypeName != VariantOk && k.TypeName != VariantSome) {
		return Defect("Hiss! %s needs %s or %s to take the value out of, got %s, nya~", "?", withArticle(Word("Ok")), withArticle(Word("Some")), v.Type())
	}
	return k.Fields[k.FieldNames[0]]
}

// TryError is the error inside the Err that `?` was applied to; a None has none
// to give, and is handed on as it is.
func TryError(v Value) Value {
	k, ok := tryKitty(v)
	if !ok || (k.TypeName != VariantErr && k.TypeName != VariantNone) {
		return Defect("Hiss! %s needs %s or %s to take the error out of, got %s, nya~", "?", withArticle(Word("Err")), withArticle(Word("None")), v.Type())
	}
	if k.TypeName == VariantNone {
		return k
	}
	return k.Fields[k.FieldNames[0]]
}

// TryMapped is the error that `x ? f` passes on: f of the error an Err holds,
// and, for a None, which has none, what f makes with no arguments. A value that
// is not a function, such as a constructor with no fields, is the error itself.
func TryMapped(v, f Value) Value {
	k, ok := tryKitty(v)
	if !ok {
		return Defect("Hiss! %s needs %s or %s to take the error out of, got %s, nya~", "?", withArticle(Word("Err")), withArticle(Word("None")), v.Type())
	}
	if k.TypeName == VariantNone {
		if _, isFunc := f.(*Func); isFunc {
			return Call(f)
		}
		return f
	}
	return Call(f, k.Fields[k.FieldNames[0]])
}

// TryEnd is what `?` does to an Err or a None where there is no function to
// return it from, the top level of a program and a test: it ends the program,
// or fails the test, with the error reported. It reports as a failed assertion
// does, since both are the program saying that what it expected did not hold.
func TryEnd(e Value) Value {
	var msg string
	switch e := e.(type) {
	case *String:
		msg = "Hiss! " + e.Val
	case *Kitty:
		if e.Sum == SumOption && e.TypeName == VariantNone {
			msg = "Hiss! ? met " + Word("None") + ", with no reason to give, nya~"
			break
		}
		msg = structuredMessage(e)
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
