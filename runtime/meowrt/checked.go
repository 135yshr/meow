package meowrt

import (
	"math"
	"math/bits"
)

// An int is 64 bits wide and does not wrap around: an operation whose result
// does not fit is a defect, as division by zero is. The compiled program calls
// these for native int arithmetic, and the boxed operators call them too, so
// every path says the same thing.

// overflow ends the program: the result of op does not fit in an int. The
// message names the type in the program's dialect: int in meow, Int in Whisker.
func overflow(a int64, op string, b int64) {
	Defect("Hiss! Integer overflow: %d %s %d does not fit in an %s, nya~", a, op, b, Word("int"))
}

// AddInt returns a + b, or ends the program when the sum does not fit.
func AddInt(a, b int64) int64 {
	c := a + b
	if (c > a) != (b > 0) {
		overflow(a, "+", b)
	}
	return c
}

// SubInt returns a - b, or ends the program when the difference does not fit.
func SubInt(a, b int64) int64 {
	c := a - b
	if (c < a) != (b > 0) {
		overflow(a, "-", b)
	}
	return c
}

// MulInt returns a * b, or ends the program when the product does not fit.
func MulInt(a, b int64) int64 {
	if a == 0 || b == 0 {
		return 0
	}
	c := a * b
	if (a == -1 && b == math.MinInt64) || (b == -1 && a == math.MinInt64) || c/b != a {
		overflow(a, "*", b)
	}
	return c
}

// DivInt returns a / b, truncated toward zero. A zero divisor, and the one
// quotient that does not fit — the smallest int by -1 — end the program.
func DivInt(a, b int64) int64 {
	if b == 0 {
		Defect("Hiss! Division by zero, nya~")
	}
	if a == math.MinInt64 && b == -1 {
		overflow(a, "/", b)
	}
	return a / b
}

// ModInt returns a % b. A zero divisor ends the program, and so does the
// smallest int by -1, whose quotient does not fit.
func ModInt(a, b int64) int64 {
	if b == 0 {
		Defect("Hiss! Division by zero, nya~")
	}
	if a == math.MinInt64 && b == -1 {
		overflow(a, "%", b)
	}
	return a % b
}

// NegInt returns -a, or ends the program for the smallest int, whose negation
// does not fit.
func NegInt(a int64) int64 {
	if a == math.MinInt64 {
		Defect("Hiss! Integer overflow: negating %d does not fit in an %s, nya~", a, Word("int"))
	}
	return -a
}

// A uint is 64 bits wide and does not wrap around either: what does not fit is
// a defect, said the way an int's is.

func overflowU(a uint64, op string, b uint64) {
	Defect("Hiss! Integer overflow: %d %s %d does not fit in a %s, nya~", a, op, b, Word("uint"))
}

// AddUInt returns a + b, or ends the program when the sum does not fit.
func AddUInt(a, b uint64) uint64 {
	c := a + b
	if c < a {
		overflowU(a, "+", b)
	}
	return c
}

// SubUInt returns a - b, or ends the program when b is larger than a.
func SubUInt(a, b uint64) uint64 {
	if b > a {
		overflowU(a, "-", b)
	}
	return a - b
}

// MulUInt returns a * b, or ends the program when the product does not fit.
func MulUInt(a, b uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	if hi != 0 {
		overflowU(a, "*", b)
	}
	return lo
}

// DivUInt returns a / b. A zero divisor ends the program.
func DivUInt(a, b uint64) uint64 {
	if b == 0 {
		Defect("Hiss! Division by zero, nya~")
	}
	return a / b
}

// ModUInt returns a % b. A zero divisor ends the program.
func ModUInt(a, b uint64) uint64 {
	if b == 0 {
		Defect("Hiss! Division by zero, nya~")
	}
	return a % b
}
