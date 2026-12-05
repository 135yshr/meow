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
		{dialect.Meow, `meow half(n int) Result[int, string] {
  sniff (n % 2 == 1) { bring Err("odd") }
  bring Ok(n / 2)
}
nyan r = half(3)
nyan xs = [half(2), half(3), half(4)]
nya(unwrap_or(r, -1))
nya(unwrap_or(xs[0], -1), unwrap_or(xs[1], -1), unwrap_or(xs[2], -1))
nya(len(xs))
nya(lick([2, 3, 4], half))
nyan show = paw(x) { nya(unwrap_or(x, 0)) }
show(half(5))
show(half(6))
`, "-1\n1 -1 2\n3\n[Ok(1), Err(odd), Ok(2)]\n0\n3\n"},
		{dialect.Whisker, `fn half(n int) Result[int, string] {
  if n % 2 == 1 { return Err("odd") }
  return Ok(n / 2)
}
r := half(3)
xs := [half(2), half(3), half(4)]
print(unwrap_or(r, -1))
print(unwrap_or(xs[0], -1), unwrap_or(xs[1], -1), unwrap_or(xs[2], -1))
print(len(xs))
print(map([2, 3, 4], half))
show := fn(x) { print(unwrap_or(x, 0)) }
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
		{dialect.Meow, `pounce meow ok(n int) Result[int, string] {
  nya("ok")
  sniff (n < 0) { bring Err("neg") }
  bring Ok(n)
}
pounce meow say(s string) string {
  nya(s)
  bring s
}
pounce meow g(n int) Result[string, string] {
  bring Ok(say("first") + to_string(ok(n)?) + say("last"))
}
nya(unwrap_or(g(1), "failed"))
nya(unwrap_or(g(-1), "failed"))
`, "first\nok\nlast\nfirst1last\nfirst\nok\nfailed\n"},
		{dialect.Whisker, `effect fn ok(n int) Result[int, string] {
  print("ok")
  if n < 0 { return Err("neg") }
  return Ok(n)
}
effect fn say(s string) string {
  print(s)
  return s
}
effect fn g(n int) Result[string, string] {
  return Ok(say("first") + string(ok(n)?) + say("last"))
}
print(unwrap_or(g(1), "failed"))
print(unwrap_or(g(-1), "failed"))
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
	src := `meow f(n int) Result[int, string] {
  sniff (n < 0) { bring Err("neg") }
  bring Ok(n)
}
kitty Box { v: int }
groom Box { meow plus(k int) int { bring self.v + k } }
pounce meow mk() Box {
  nya("mk")
  bring Box(1)
}
pounce meow t(n int) Result[int, string] {
  bring Ok(mk().plus(f(n)?))
}
nya(unwrap_or(t(2), -1))
nya(unwrap_or(t(-2), -1))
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
	src := `meow f(n int) Result[int, string] {
  sniff (n < 0) { bring Err("neg") }
  bring Ok(n)
}
meow g(n int) int {
  nyan r = f(n)
  bring unwrap_or(r, -1)
}
meow h(n int) Result[int, string] {
  nyan r = f(n)
  bring Ok(r? + 1)
}
nya(g(2))
nya(g(-2))
nya(unwrap_or(h(2), 0))
nya(unwrap_or(h(-2), 0))
`
	for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
		got := run(t, dialect.Meow, src)
		if got.status != 0 || got.stdout != "2\n-1\n3\n0\n" {
			t.Errorf("%s: status %d, stdout %q, stderr %q", name, got.status, got.stdout, got.stderr)
		}
	}
}
