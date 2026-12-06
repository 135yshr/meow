package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

var uintBackends = map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp}

// A UInt program prints the same compiled and interpreted, whether the checker
// typed a function (native uint64) or left it boxed.
func TestUIntArithmeticAndConversions(t *testing.T) {
	const wsk = `big := 18446744073709551615u
fn hash(h UInt, c UInt) UInt { return (h * 31u + c) % 1000003u }
fn bump(n UInt) UInt { return n + 1u }
untyped := fn(a, b) { a * b - 1u }
print(hash(7u, 9u), bump(41u), untyped(6u, 7u))
print(big, big / 2u, big % 10u, 1u < 2u, big >= big, 3u == 3u)
print(toUInt(5), toUInt(-5), toInt(7u), toInt(big))
print(toString(big), toFloat(10u))
`
	const wskWant = "226 42 41\n18446744073709551615 9223372036854775807 5 true true true\nSome(5) None Some(7) None\n18446744073709551615 10\n"
	const meow = `nyan big = 18446744073709551615u
meow hash(h uint, c uint) uint { bring (h * 31u + c) % 1000003u }
meow bump(n uint) uint { bring n + 1u }
nyan untyped = paw(a, b) { a * b - 1u }
nya(hash(7u, 9u), bump(41u), untyped(6u, 7u))
nya(big, big / 2u, big % 10u, 1u < 2u, big >= big, 3u == 3u)
nya(sheathe(5), sheathe(-5), unsheathe(7u), unsheathe(big))
nya(voice(big), fluff(10u))
`
	const meowWant = "226 42 41\n18446744073709551615 9223372036854775807 5 true true true\ncaught(5) missed caught(7) missed\n18446744073709551615 10\n"
	for backend, run := range uintBackends {
		if got := run(t, dialect.Whisker, wsk); got.status != 0 || got.stdout != wskWant {
			t.Errorf("whisker %s: status %d, stdout %q (stderr %q), want %q", backend, got.status, got.stdout, got.stderr, wskWant)
		}
		if got := run(t, dialect.Meow, meow); got.status != 0 || got.stdout != meowWant {
			t.Errorf("meow %s: status %d, stdout %q (stderr %q), want %q", backend, got.status, got.stdout, got.stderr, meowWant)
		}
	}
}

// Leaving the range is a defect, as it is for an Int.
func TestUIntOverflowIsADefectWithStatus3(t *testing.T) {
	const maxU = "18446744073709551615u"
	for name, src := range map[string]string{
		"typed add":      "fn f(a UInt, b UInt) UInt { return a + b }\nprint(f(" + maxU + ", 1u))\n",
		"untyped add":    "f := fn(a, b) { a + b }\nprint(f(" + maxU + ", 1u))\n",
		"typed sub":      "fn f(a UInt, b UInt) UInt { return a - b }\nprint(f(0u, 1u))\n",
		"untyped sub":    "f := fn(a, b) { a - b }\nprint(f(0u, 1u))\n",
		"typed mul":      "fn f(a UInt, b UInt) UInt { return a * b }\nprint(f(" + maxU + ", 2u))\n",
		"untyped mul":    "f := fn(a, b) { a * b }\nprint(f(" + maxU + ", 2u))\n",
		"top-level sub":  "print(0u - 1u)\n",
		"typed div by 0": "fn f(a UInt, b UInt) UInt { return a / b }\nprint(f(1u, 0u))\n",
		"typed mod by 0": "fn f(a UInt, b UInt) UInt { return a % b }\nprint(f(1u, 0u))\n",
	} {
		for backend, run := range uintBackends {
			got := run(t, dialect.Whisker, src)
			want := "Integer overflow"
			if strings.Contains(name, "by 0") {
				want = "Division by zero"
			}
			if got.status != 3 || got.stdout != "" || !strings.Contains(got.stderr, want) {
				t.Errorf("%s %s: status %d, stdout %q, stderr %q; want status 3 and %q", name, backend, got.status, got.stdout, got.stderr, want)
			}
		}
	}
}

// Go's uint64 is a UInt: it goes in and comes out as one, whatever its size,
// and an Int is refused where a UInt is asked for.
func TestGoUnsignedValuesAreUInt(t *testing.T) {
	const wsk = `import go "strconv"
import go "math"
x := strconv.formatUint(18446744073709551615u, 10)
print(x, strconv.formatUint(255u, 2))
print(math.float64bits(1.5) % 1000u)
`
	const want = "18446744073709551615 11111111\n656\n"
	// The playground reaches no Go package (the interpreter's own test covers
	// its bridge), so this one builds.
	if got := runBinary(t, dialect.Whisker, wsk); got.status != 0 || got.stdout != want {
		t.Errorf("status %d, stdout %q (stderr %q), want %q", got.status, got.stdout, got.stderr, want)
	}
	_, err := compiler.New(nil).CompileToGo("nab go \"strconv\"\nnya(strconv.format_uint(5, 10))\n", "p.nyan")
	if err == nil || !strings.Contains(err.Error(), "expected uint but got int") {
		t.Errorf("an Int for a uint64 parameter: got %v", err)
	}
}

// -1u is refused: an unsigned integer has no negative.
func TestNegatingAUIntIsRefused(t *testing.T) {
	_, err := compiler.New(nil).CompileToGo("nya(-1u)\n", "p.nyan")
	if err == nil || !strings.Contains(err.Error(), "Cannot negate uint") {
		t.Errorf("got %v", err)
	}
}

// The typed output uses Go's uint64 and the checked helpers.
func TestUIntTranspilesToUint64(t *testing.T) {
	c := compiler.New(nil)
	out, err := c.CompileToGo("meow f(a uint, b uint) uint { bring a * b + 1u }\nnya(f(2u, 3u))\n", "u.nyan")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"func f(a uint64, b uint64) uint64", "meow.AddUInt(meow.MulUInt(a, b), uint64(1))"} {
		if !strings.Contains(out, want) {
			t.Errorf("generated Go lacks %q:\n%s", want, out)
		}
	}
	// An untyped function is boxed: a literal is a meow.UInt.
	out, err = c.CompileToGo("nyan g = paw(a) { a + 1u }\nnya(g(2u))\n", "u.nyan")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "meow.NewUInt(1)") {
		t.Errorf("boxed output lacks meow.NewUInt(1):\n%s", out)
	}
	// Whisker spells it the same way and generates the same Go.
	c.SetDialect(dialect.Whisker)
	out, err = c.CompileToGo("fn f(a UInt, b UInt) UInt { return a * b + 1u }\nprint(f(2u, 3u))\n", "u.wsk")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "func f(a uint64, b uint64) uint64") {
		t.Errorf("whisker output:\n%s", out)
	}
}
