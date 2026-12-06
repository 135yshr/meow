package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// An int is 64 bits and does not wrap around: an operation whose result does
// not fit ends the program as a defect, status 3, as dividing by zero does.
// The compiled program and the interpreter say the same, in a function the
// checker has typed (native int64 arithmetic) and one it has not (boxed).
func TestIntOverflowIsADefectWithStatus3(t *testing.T) {
	const maxInt = "9223372036854775807"
	const minInt = "(-9223372036854775807 - 1)"
	tests := []struct {
		name string
		d    *dialect.Dialect
		src  string
	}{
		{"typed add", dialect.Whisker, "fn f(a Int, b Int) Int { return a + b }\nprint(f(" + maxInt + ", 1))\n"},
		{"untyped add", dialect.Whisker, "f := fn(a, b) { a + b }\nprint(f(" + maxInt + ", 1))\n"},
		{"top-level add", dialect.Whisker, "print(" + maxInt + " + 1)\n"},
		{"typed sub", dialect.Whisker, "fn f(a Int, b Int) Int { return a - b }\nprint(f(" + minInt + ", 1))\n"},
		{"untyped sub", dialect.Whisker, "f := fn(a, b) { a - b }\nprint(f(" + minInt + ", 1))\n"},
		{"typed mul", dialect.Whisker, "fn f(a Int, b Int) Int { return a * b }\nprint(f(" + maxInt + ", 2))\n"},
		{"untyped mul", dialect.Whisker, "f := fn(a, b) { a * b }\nprint(f(" + maxInt + ", 2))\n"},
		{"typed div", dialect.Whisker, "fn f(a Int, b Int) Int { return a / b }\nprint(f(" + minInt + ", -1))\n"},
		{"untyped div", dialect.Whisker, "f := fn(a, b) { a / b }\nprint(f(" + minInt + ", -1))\n"},
		{"typed div by a literal", dialect.Whisker, "fn f(a Int) Int { return a / -1 }\nprint(f(" + minInt + "))\n"},
		{"typed mod", dialect.Whisker, "fn f(a Int, b Int) Int { return a % b }\nprint(f(" + minInt + ", -1))\n"},
		{"untyped mod", dialect.Whisker, "f := fn(a, b) { a % b }\nprint(f(" + minInt + ", -1))\n"},
		{"typed negation", dialect.Whisker, "fn f(a Int) Int { return -a }\nprint(f(" + minInt + "))\n"},
		{"untyped negation", dialect.Whisker, "f := fn(a) { -a }\nprint(f(" + minInt + "))\n"},
		{"meow typed add", dialect.Meow, "meow f(a int, b int) int { bring a + b }\nnya(f(" + maxInt + ", 1))\n"},
		{"meow untyped add", dialect.Meow, "nyan f = paw(a, b) { a + b }\nnya(f(" + maxInt + ", 1))\n"},
		{"meow top-level mul", dialect.Meow, "nya(" + maxInt + " * 2)\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for backend, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
				got := run(t, tt.d, tt.src)
				if got.status != 3 || got.stdout != "" || !strings.Contains(got.stderr, "Integer overflow") {
					t.Errorf("%s: status %d, stdout %q, stderr %q; want status 3, nothing printed, an integer overflow", backend, got.status, got.stdout, got.stderr)
				}
			}
		})
	}
}

// Dividing by zero is still reported as it was, beside the new defects.
func TestIntDivisionByZeroIsStillADefect(t *testing.T) {
	for _, src := range []string{
		"fn f(a Int, b Int) Int { return a / b }\nprint(f(1, 0))\n",
		"f := fn(a, b) { a % b }\nprint(f(1, 0))\n",
	} {
		for backend, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
			got := run(t, dialect.Whisker, src)
			if got.status != 3 || !strings.Contains(got.stderr, "Division by zero") {
				t.Errorf("%s %q: status %d, stderr %q; want a division by zero defect", backend, src, got.status, got.stderr)
			}
		}
	}
}

// The edges of the range are ordinary numbers: nothing short of overflowing
// is refused, and the two backends print the same.
func TestIntArithmeticAtTheEdgesOfTheRange(t *testing.T) {
	const src = `max := 9223372036854775807
min := -max - 1
fn add(a Int, b Int) Int { return a + b }
fn neg(a Int) Int { return -a }
print(add(max - 1, 1), add(min + 1, -1))
print(neg(max), min / 1, max / -1, min % 2)
print(max / 2 * 2 + 1 == max)
`
	const want = "9223372036854775807 -9223372036854775808\n-9223372036854775807 -9223372036854775808 -9223372036854775807 0\ntrue\n"
	for backend, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
		got := run(t, dialect.Whisker, src)
		if got.status != 0 || got.stdout != want {
			t.Errorf("%s: status %d, stdout %q (stderr %q), want %q", backend, got.status, got.stdout, got.stderr, want)
		}
	}
}
