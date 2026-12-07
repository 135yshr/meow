// Package random exposes random values to Meow programs.
//
// Roll, Drift and Pick draw from math/rand/v2, which is fine for sampling and
// jitter. Tuft draws from crypto/rand instead, because it exists to label
// things — a marker that collides, or that an observer can predict, defeats the
// purpose of having one.
package random

import (
	crand "crypto/rand"
	"encoding/hex"
	"math/rand/v2"

	"github.com/135yshr/meow/runtime/meowrt"
)

// maxTuftBytes bounds Tuft so a mistyped length cannot ask for a huge string.
const maxTuftBytes = 1024

// misuse ends the program at a call made wrongly. A wrong number of arguments
// or an argument of the wrong kind is the program's own mistake, so it is a
// defect that nothing catches, not a failure to handle.
func misuse(format string, args ...any) meowrt.Value {
	return meowrt.Defect("Hiss! "+format+", nya~", args...)
}

// randomInt is swapped out in tests to make the outcome predictable.
var randomInt = rand.Int64N

// randomFloat is swapped out in tests to make the outcome predictable.
var randomFloat = rand.Float64

// randomBytes is swapped out in tests to make the outcome predictable.
var randomBytes = crand.Read

// Roll returns a random integer in [0, n).
func Roll(args ...meowrt.Value) meowrt.Value {
	if len(args) != 1 {
		return misuse("roll expects 1 argument, got %d", len(args))
	}
	n, fb := meowrt.TryAsInt(args[0])
	if fb != nil {
		return misuse("roll expects an %s bound, got %s", meowrt.Word("int"), kind(args[0]))
	}
	if n <= 0 {
		return misuse("roll expects a positive bound, got %d", n)
	}
	return meowrt.NewInt(randomInt(n))
}

// Drift returns a random float in [0, 1).
func Drift(args ...meowrt.Value) meowrt.Value {
	if len(args) != 0 {
		return misuse("drift expects no arguments, got %d", len(args))
	}
	return meowrt.NewFloat(randomFloat())
}

// Pick returns a random element of a litter.
func Pick(args ...meowrt.Value) meowrt.Value {
	if len(args) != 1 {
		return misuse("pick expects 1 argument, got %d", len(args))
	}
	l, fb := meowrt.TryAsList(args[0])
	if fb != nil {
		return misuse("pick expects a %s, got %s", meowrt.Word("litter"), kind(args[0]))
	}
	if l.Len() == 0 {
		return misuse("pick cannot choose from an empty %s", meowrt.Word("litter"))
	}
	return l.Get(int(randomInt(int64(l.Len()))))
}

// Tuft returns n random bytes as a lowercase hex string, so the result is
// 2n characters long. It is drawn from a cryptographic source, which makes it
// suitable for the markers and correlation IDs it is meant for.
func Tuft(args ...meowrt.Value) meowrt.Value {
	if len(args) != 1 {
		return misuse("tuft expects 1 argument, got %d", len(args))
	}
	n, fb := meowrt.TryAsInt(args[0])
	if fb != nil {
		return misuse("tuft expects an %s length, got %s", meowrt.Word("int"), kind(args[0]))
	}
	if n <= 0 {
		return misuse("tuft expects a positive length, got %d", n)
	}
	if n > maxTuftBytes {
		return misuse("tuft expects at most %d bytes, got %d", maxTuftBytes, n)
	}
	buf := make([]byte, n)
	if _, err := randomBytes(buf); err != nil {
		return misuse("%s", err)
	}
	return meowrt.NewString(hex.EncodeToString(buf))
}

// kind names what a value is, for a report about the wrong kind of argument.
func kind(v meowrt.Value) string {
	if v == nil {
		return "Unit"
	}
	return v.Type()
}
