package compiler_test

import (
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
		{dialect.Meow, `meow ok(n int) int | furball {
  nya("ok")
  sniff (n < 0) { bring hiss("neg") }
  bring n
}
meow say(s string) string {
  nya(s)
  bring s
}
meow g(n int) string | furball {
  bring say("first") + to_string(ok(n)?) + say("last")
}
nya(g(1) ~> "failed")
nya(g(-1) ~> "failed")
`, "first\nok\nlast\nfirst1last\nfirst\nok\nfailed\n"},
		{dialect.Whisker, `fn ok(n int) int | error {
  print("ok")
  if n < 0 { return err("neg") }
  return n
}
fn say(s string) string {
  print(s)
  return s
}
fn g(n int) string | error {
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
