package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A result is a value: it can sit in a variable, a list or an argument, and it
// is read where it is used. Both backends, in both dialects, treat it so.
func TestAResultIsAValueHandledWhereItIsUsed(t *testing.T) {
	tests := []struct {
		d      *dialect.Dialect
		src    string
		stdout string
	}{
		{dialect.Meow, `meow half(n int) landing[int, string] {
  sniff (n % 2 == 1) { bring tumbled("odd") }
  bring landed(n / 2)
}
nyan r = half(3)
nyan xs = [half(2), half(3), half(4)]
nya(settle(r, -1))
nya(settle(xs[0], -1), settle(xs[1], -1), settle(xs[2], -1))
nya(len(xs))
nya(lick([2, 3, 4], half))
nyan show = paw(x) { nya(settle(x, 0)) }
show(half(5))
show(half(6))
`, "-1\n1 -1 2\n3\n[landed(1), tumbled(odd), landed(2)]\n0\n3\n"},
		{dialect.Whisker, `fn half(n Int) Result[Int, String] {
  if n % 2 == 1 { return Err("odd") }
  return Ok(n / 2)
}
r := half(3)
xs := [half(2), half(3), half(4)]
print(unwrapOr(r, -1))
print(unwrapOr(xs[0], -1), unwrapOr(xs[1], -1), unwrapOr(xs[2], -1))
print(len(xs))
print(map([2, 3, 4], half))
show := fn(x) { print(unwrapOr(x, 0)) }
show(half(5))
show(half(6))
`, "-1\n1 -1 2\n3\n[Ok(1), Err(odd), Ok(2)]\n0\n3\n"},
	}
	for _, tt := range tests {
		for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
			got := run(t, tt.d, tt.src)
			if got.status != 0 || got.stdout != tt.stdout {
				t.Errorf("%s %s: status %d, stdout %q, want %q (stderr %q)", tt.d.Name, name, got.status, got.stdout, tt.stdout, got.stderr)
			}
		}
	}
}

// A `?` in the middle of a statement hands the Err on at that point: what is
// written before it has run, in order, and what is written after it has not.
func TestATryInTheMiddleOfAStatementKeepsTheOrderOfEvaluation(t *testing.T) {
	tests := []struct {
		d      *dialect.Dialect
		src    string
		stdout string
	}{
		{dialect.Meow, `pounce meow ok(n int) landing[int, string] {
  nya("ok")
  sniff (n < 0) { bring tumbled("neg") }
  bring landed(n)
}
pounce meow say(s string) string {
  nya(s)
  bring s
}
pounce meow g(n int) landing[string, string] {
  bring landed(say("first") + voice(ok(n)?) + say("last"))
}
nya(settle(g(1), "failed"))
nya(settle(g(-1), "failed"))
`, "first\nok\nlast\nfirst1last\nfirst\nok\nfailed\n"},
		{dialect.Whisker, `effect fn ok(n Int) Result[Int, String] {
  print("ok")
  if n < 0 { return Err("neg") }
  return Ok(n)
}
effect fn say(s String) String {
  print(s)
  return s
}
effect fn g(n Int) Result[String, String] {
  return Ok(say("first") + toString(ok(n)?) + say("last"))
}
print(unwrapOr(g(1), "failed"))
print(unwrapOr(g(-1), "failed"))
`, "first\nok\nlast\nfirst1last\nfirst\nok\nfailed\n"},
	}
	for _, tt := range tests {
		for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
			got := run(t, tt.d, tt.src)
			if got.status != 0 || got.stdout != tt.stdout {
				t.Errorf("%s %s: status %d, stdout %q, want %q (stderr %q)", tt.d.Name, name, got.status, got.stdout, tt.stdout, got.stderr)
			}
		}
	}
}

// A `?` among a method call's arguments runs after the receiver is worked out
// and before the call, and an Err in it ends the caller with that Err.
func TestATryInAMethodCallsArgumentsKeepsOrder(t *testing.T) {
	src := `meow f(n int) landing[int, string] {
  sniff (n < 0) { bring tumbled("neg") }
  bring landed(n)
}
kitty Box { v: int }
groom Box { meow plus(k int) int { bring self.v + k } }
pounce meow mk() Box {
  nya("mk")
  bring Box(1)
}
pounce meow t(n int) landing[int, string] {
  bring landed(mk().plus(f(n)?))
}
nya(settle(t(2), -1))
nya(settle(t(-2), -1))
`
	for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
		got := run(t, dialect.Meow, src)
		if got.status != 0 || got.stdout != "mk\n3\nmk\n-1\n" {
			t.Errorf("%s: status %d, stdout %q, stderr %q", name, got.status, got.stdout, got.stderr)
		}
	}
}

// An index out of range is a defect in either dialect and on both backends;
// nothing can catch it.
func TestIndexMisuseIsADefect(t *testing.T) {
	tests := []struct {
		d    *dialect.Dialect
		src  string
		want string
	}{
		{dialect.Meow, "nyan xs = [1, 2]\nnya(xs[5])\n", "out of range"},
		{dialect.Whisker, "xs := [1, 2]\nprint(xs[5])\n", "error: Index 5 out of range"},
	}
	for _, tt := range tests {
		for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
			got := run(t, tt.d, tt.src)
			if got.status != 3 || got.stdout != "" || !strings.Contains(got.stderr, tt.want) {
				t.Errorf("%s %s %q: status %d, stdout %q, stderr %q", tt.d.Name, name, tt.src, got.status, got.stdout, got.stderr)
			}
		}
	}
}

// A fully typed function that binds a Result keeps it until it is read.
func TestATypedFunctionKeepsABoundResultUntilItIsHandled(t *testing.T) {
	src := `meow f(n int) landing[int, string] {
  sniff (n < 0) { bring tumbled("neg") }
  bring landed(n)
}
meow g(n int) int {
  nyan r = f(n)
  bring settle(r, -1)
}
meow h(n int) landing[int, string] {
  nyan r = f(n)
  bring landed(r? + 1)
}
nya(g(2))
nya(g(-2))
nya(settle(h(2), 0))
nya(settle(h(-2), 0))
`
	for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
		got := run(t, dialect.Meow, src)
		if got.status != 0 || got.stdout != "2\n-1\n3\n0\n" {
			t.Errorf("%s: status %d, stdout %q, stderr %q", name, got.status, got.stdout, got.stderr)
		}
	}
}
