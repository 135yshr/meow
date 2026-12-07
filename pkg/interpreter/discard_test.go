package interpreter

import "testing"

// `_` runs its value and binds nothing: it may be written again in one scope,
// at the top level and in a function, and nothing is left behind to read.
func TestDiscardRunsItsValueAndBindsNothing(t *testing.T) {
	const src = `pounce meow note(n int) int {
  nya("noted", n)
  n
}

pounce meow f() {
  nyan _ = note(1)
  nyan _ = note(2)
}

nyan _ = note(3)
nyan _ = note(4)
f()
`
	if got, want := runMeow(t, src), "noted 3\nnoted 4\nnoted 1\nnoted 2\n"; got != want {
		t.Errorf("meow printed %q, want %q", got, want)
	}
}
