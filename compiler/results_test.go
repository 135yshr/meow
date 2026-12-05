package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A result is a value: it can sit in a variable, a list or an argument, and it
// is handled where it is used. Both backends, in both dialects, treat it so.
func TestAResultIsAValueHandledWhereItIsUsed(t *testing.T) {
	tests := []struct {
		d      *dialect.Dialect
		src    string
		stdout string
	}{
		{dialect.Meow, `meow half(n int) int | furball {
  sniff (n % 2 == 1) { bring hiss("odd") }
  bring n / 2
}
nyan r = half(3)
nyan xs = [half(2), half(3), half(4)]
nya(r ~> -1)
nya(xs[0] ~> -1, xs[1] ~> -1, xs[2] ~> -1)
nya(len(xs))
nya(lick([2, 3, 4], half))
nyan show = paw(x) { nya(x ~> "failed") }
show(half(5))
show(half(6))
`, "-1\n1 -1 2\n3\n[1, Hiss! odd, 2]\nfailed\n3\n"},
		{dialect.Whisker, `fn half(n int) int | error {
  if n % 2 == 1 { return err("odd") }
  return n / 2
}
r := half(3)
xs := [half(2), half(3), half(4)]
print(r catch -1)
print(xs[0] catch -1, xs[1] catch -1, xs[2] catch -1)
print(len(xs))
print(map([2, 3, 4], half))
show := fn(x) { print(x catch "failed") }
show(half(5))
show(half(6))
`, "-1\n1 -1 2\n3\n[1, error: odd, 2]\nfailed\n3\n"},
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

// An error whose type says how it reads (mew() in meow, message() in whisker)
// is shown by what that says; one that does not is shown as it is written.
func TestAnErrorIsShownByItsOwnWordsWhenItHasThem(t *testing.T) {
	tests := []struct {
		d      *dialect.Dialect
		src    string
		stdout string
	}{
		{dialect.Meow, `kitty Bad {
  Oops(code: int)
}
groom Bad {
  meow mew() string {
    bring "oops with code"
  }
}
kitty Plain {
  Plainly(code: int)
}
meow f(x int) int | furball {
  sniff (x < 0) { bring Oops(x) }
  sniff (x == 0) { bring hiss(Plainly(x)) }
  bring x
}
nya(f(-1) ~> err { to_string(err) })
nya(f(0) ~> err { to_string(err) })
`, "Hiss! oops with code\nHiss! Plainly(0)\n"},
		{dialect.Whisker, `type Bad struct {
  Oops(code int)
}
fn (e Bad) message() string {
  return "oops with code"
}
type Plain struct {
  Plainly(code int)
}
fn f(x int) int | error {
  if x < 0 { return Oops(x) }
  if x == 0 { return err(Plainly(x)) }
  return x
}
print(f(-1) catch e { string(e) })
print(f(0) catch e { string(e) })
`, "error: oops with code\nerror: Plainly(0)\n"},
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

// A `?` in the middle of a statement leaves the function at that point: what is
// written before it has run, in order, and what is written after it has not.
func TestATryInTheMiddleOfAStatementKeepsTheOrderOfEvaluation(t *testing.T) {
	tests := []struct {
		d      *dialect.Dialect
		src    string
		stdout string
	}{
		{dialect.Meow, `pounce meow ok(n int) int | furball {
  nya("ok")
  sniff (n < 0) { bring hiss("neg") }
  bring n
}
pounce meow say(s string) string {
  nya(s)
  bring s
}
pounce meow g(n int) string | furball {
  bring say("first") + to_string(ok(n)?) + say("last")
}
nya(g(1) ~> "failed")
nya(g(-1) ~> "failed")
`, "first\nok\nlast\nfirst1last\nfirst\nok\nfailed\n"},
		{dialect.Whisker, `effect fn ok(n int) int | error {
  print("ok")
  if n < 0 { return err("neg") }
  return n
}
effect fn say(s string) string {
  print(s)
  return s
}
effect fn g(n int) string | error {
  return say("first") + string(ok(n)?) + say("last")
}
print(g(1) catch "failed")
print(g(-1) catch "failed")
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
// and before the call, and a failure in it ends the caller with that failure.
func TestATryInAMethodCallsArgumentsKeepsOrder(t *testing.T) {
	tests := []struct {
		d      *dialect.Dialect
		src    string
		stdout string
	}{
		{dialect.Meow, `meow f(n int) int | furball {
  sniff (n < 0) { bring hiss("neg") }
  bring n
}
kitty Box { v: int }
groom Box { meow plus(k int) int { bring self.v + k } }
pounce meow mk() Box {
  nya("mk")
  bring Box(1)
}
pounce meow t(n int) int | furball {
  bring mk().plus(f(n)?)
}
nya(t(2) ~> -1)
nya(t(-2) ~> -1)
`, "mk\n3\nmk\n-1\n"},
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

// A failure is neither true nor false: used as a condition, or as the left of
// || or &&, it is a defect that ends the program with status 3 on both backends.
func TestAFailureUsedAsAConditionIsADefect(t *testing.T) {
	for _, cond := range []string{`hiss("nope") || yarn`, `hiss("nope") && yarn`, "sniff"} {
		src := `nya("before")
`
		switch cond {
		case "sniff":
			src += `sniff (hiss("nope")) { nya("yes") } scratch { nya("no") }` + "\n"
		default:
			src += "nya(" + cond + ")\n"
		}
		for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
			got := run(t, dialect.Meow, src)
			if got.status != 3 || got.stdout != "before\n" || !strings.Contains(got.stderr, "cannot be used as a condition") {
				t.Errorf("%s %q: status %d, stdout %q, stderr %q", name, cond, got.status, got.stdout, got.stderr)
			}
		}
	}
}

// An index out of range, or a failure used as an index, is a defect in either
// dialect and on both backends; nothing can catch it.
func TestIndexMisuseIsADefect(t *testing.T) {
	tests := []struct {
		d    *dialect.Dialect
		src  string
		want string
	}{
		{dialect.Meow, "nyan xs = [1, 2]\nnya(xs[5])\n", "out of range"},
		{dialect.Meow, "nyan xs = [1, 2]\nnya(xs[hiss(\"k\")])\n", "k"},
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

// A failure called as a function, or handed to a conversion, is a defect on
// both backends rather than being passed on as a value.
func TestAFailureCalledOrConvertedIsADefect(t *testing.T) {
	pre := `nyan id = paw(x) { bring x }
meow f(n int) int | furball { sniff (n < 0) { bring hiss("neg") } bring n }
nyan e = id(f(-1))
`
	for _, body := range []string{"nya(e(1))", "nya(to_int(e))"} {
		for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
			got := run(t, dialect.Meow, pre+body+"\n")
			if got.status != 3 || got.stdout != "" {
				t.Errorf("%s %q: status %d, stdout %q, stderr %q", name, body, got.status, got.stdout, got.stderr)
			}
		}
	}
}

// A fully typed function that binds a fallible call keeps the result until it
// is handled: the failure reaches `~>` instead of ending the program as a
// failed unboxing.
func TestATypedFunctionKeepsABoundResultUntilItIsHandled(t *testing.T) {
	src := `meow f(n int) int | furball {
  sniff (n < 0) { bring hiss("neg") }
  bring n
}
meow g(n int) int {
  nyan r = f(n)
  bring r ~> -1
}
meow h(n int) int | furball {
  nyan r = f(n)
  bring r? + 1
}
nya(g(2))
nya(g(-2))
nya(h(2) ~> 0)
nya(h(-2) ~> 0)
`
	for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
		got := run(t, dialect.Meow, src)
		if got.status != 0 || got.stdout != "2\n-1\n3\n0\n" {
			t.Errorf("%s: status %d, stdout %q, stderr %q", name, got.status, got.stdout, got.stderr)
		}
	}
}
