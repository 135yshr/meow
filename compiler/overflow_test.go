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
		src  string
	}{
		{"typed add", "meow f(a int, b int) int { a + b }\nnya(f(" + maxInt + ", 1))\n"},
		{"untyped add", "nyan f = paw(a, b) { a + b }\nnya(f(" + maxInt + ", 1))\n"},
		{"top-level add", "nya(" + maxInt + " + 1)\n"},
		{"top-level mul", "nya(" + maxInt + " * 2)\n"},
		{"typed sub", "meow f(a int, b int) int { a - b }\nnya(f(" + minInt + ", 1))\n"},
		{"untyped sub", "nyan f = paw(a, b) { a - b }\nnya(f(" + minInt + ", 1))\n"},
		{"typed mul", "meow f(a int, b int) int { a * b }\nnya(f(" + maxInt + ", 2))\n"},
		{"untyped mul", "nyan f = paw(a, b) { a * b }\nnya(f(" + maxInt + ", 2))\n"},
		{"typed div", "meow f(a int, b int) int { a / b }\nnya(f(" + minInt + ", -1))\n"},
		{"untyped div", "nyan f = paw(a, b) { a / b }\nnya(f(" + minInt + ", -1))\n"},
		{"typed div by a literal", "meow f(a int) int { a / -1 }\nnya(f(" + minInt + "))\n"},
		{"typed mod", "meow f(a int, b int) int { a % b }\nnya(f(" + minInt + ", -1))\n"},
		{"untyped mod", "nyan f = paw(a, b) { a % b }\nnya(f(" + minInt + ", -1))\n"},
		{"typed negation", "meow f(a int) int { -a }\nnya(f(" + minInt + "))\n"},
		{"untyped negation", "nyan f = paw(a) { -a }\nnya(f(" + minInt + "))\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for backend, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
				got := run(t, dialect.Meow, tt.src)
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
		"meow f(a int, b int) int { a / b }\nnya(f(1, 0))\n",
		"nyan f = paw(a, b) { a % b }\nnya(f(1, 0))\n",
	} {
		for backend, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
			got := run(t, dialect.Meow, src)
			if got.status != 3 || !strings.Contains(got.stderr, "Division by zero") {
				t.Errorf("%s %q: status %d, stderr %q; want a division by zero defect", backend, src, got.status, got.stderr)
			}
		}
	}
}

// The edges of the range are ordinary numbers: nothing short of overflowing
// is refused, and the two backends print the same.
func TestIntArithmeticAtTheEdgesOfTheRange(t *testing.T) {
	const src = `nyan max = 9223372036854775807
nyan min = -max - 1
meow add(a int, b int) int { a + b }
meow neg(a int) int { -a }
nya(add(max - 1, 1), add(min + 1, -1))
nya(neg(max), min / 1, max / -1, min % 2)
nya(max / 2 * 2 + 1 == max)
`
	const want = "9223372036854775807 -9223372036854775808\n-9223372036854775807 -9223372036854775808 -9223372036854775807 0\ntrue\n"
	for backend, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
		got := run(t, dialect.Meow, src)
		if got.status != 0 || got.stdout != want {
			t.Errorf("%s: status %d, stdout %q (stderr %q), want %q", backend, got.status, got.stdout, got.stderr, want)
		}
	}
}
