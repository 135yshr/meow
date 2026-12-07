package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// migrateCase is a source and what fmt makes of it; want is empty when nothing
// should change.
type migrateCase struct {
	in, want string
}

func runStyle(t *testing.T, cases map[string]migrateCase) {
	t.Helper()
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			want := tc.want
			if want == "" {
				want = tc.in
			}
			got := FormatSource(tc.in, "t")
			if got != want {
				t.Errorf("formatted\n%s\nwant\n%s", got, want)
			}
			if parseSource(dialect.Meow, tc.in, "t") != nil && parseSource(dialect.Meow, got, "t") == nil {
				t.Errorf("the result does not parse:\n%s", got)
			}
			if again := FormatSource(got, "t"); again != got {
				t.Errorf("not idempotent:\n%s\nthen\n%s", got, again)
			}
		})
	}
}

// A `return` that ends a body is the value of the body already.
func TestFormatDropsATrailingReturn(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"meow": {
			"meow f(x int) int {\n  nyan y = x + 1\n  bring y * 2\n}\n",
			"meow f(x int) int {\n  nyan y = x + 1\n  y * 2\n}\n"},
	})
}

// The branches of an if/else or a match that ends the body give its value.
func TestFormatDropsTheReturnsOfATrailingIfOrMatch(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"meow if else": {
			"meow f(x int) int {\n  sniff (x > 0) {\n    bring 1\n  } scratch {\n    bring 2\n  }\n}\n",
			"meow f(x int) int {\n  sniff (x > 0) {\n    1\n  } scratch {\n    2\n  }\n}\n"},
	})
}

// `if c { return a }` and the rest of the body is an if with an else.
func TestFormatTurnsAnEarlyExitIntoAnElse(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"meow": {
			"meow f(x int) int {\n  sniff (x < 2) {\n    bring x\n  }\n  nyan y = f(x - 1)\n  bring y + 1\n}\n",
			"meow f(x int) int {\n  sniff (x < 2) {\n    x\n  } scratch {\n    nyan y = f(x - 1)\n    y + 1\n  }\n}\n"},
	})
}

// A bare return that ends a function that gives no value is dropped.
func TestFormatDropsABareReturnAtTheEnd(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"meow": {
			"pounce meow f() {\n  nya(1)\n  bring\n}\n",
			"pounce meow f() {\n  nya(1)\n}\n"},
	})
}

// In a function that gives no value, `if c { a; return }` and the rest of the
// block is an if with an else, and a return with a value loses its keyword.
func TestFormatTurnsAnEarlyExitOfAUnitFunctionIntoAnElse(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"meow": {
			"pounce meow f(x int) {\n  sniff (x > 0) {\n    nya(1)\n    bring\n  }\n  nya(x)\n}\n",
			"pounce meow f(x int) {\n  sniff (x > 0) {\n    nya(1)\n  } scratch {\n    nya(x)\n  }\n}\n"},
		"meow, an exit that has nothing else to do": {
			"pounce meow f(x int) {\n  sniff (x > 0) {\n    bring\n  }\n  nya(x)\n}\n",
			"pounce meow f(x int) {\n  sniff (x > 0) {\n  } scratch {\n    nya(x)\n  }\n}\n"},
	})
}

// An early exit is turned into an else in any block whose end is known.
func TestFormatTurnsAnEarlyExitAtDepthIntoAnElse(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"meow, in an else": {
			"meow f(x int) int {\n  sniff (x > 0) {\n    bring 1\n  } scratch {\n    sniff (x < -5) {\n      bring -5\n    }\n    bring 0\n  }\n}\n",
			"meow f(x int) int {\n  sniff (x > 0) {\n    1\n  } scratch {\n    sniff (x < -5) {\n      -5\n    } scratch {\n      0\n    }\n  }\n}\n"},
	})
}

// An else-if chain whose every branch exits is one early exit.
func TestFormatTurnsAnElseIfChainIntoAnElse(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"meow": {
			"meow f(x int) int {\n  sniff (x > 0) {\n    bring 1\n  } scratch sniff (x < 0) {\n    bring 2\n  }\n  bring 3\n}\n",
			"meow f(x int) int {\n  sniff (x > 0) {\n    1\n  } scratch sniff (x < 0) {\n    2\n  } scratch {\n    3\n  }\n}\n"},
	})
}

// A return in a lambda belongs to the lambda: it is planned apart from the
// function around it.
func TestFormatDropsTheReturnsOfALambda(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"meow": {
			"meow f(xs litter[int]) litter[int] {\n  bring lick(xs, paw(x) {\n    bring x + 1\n  })\n}\n",
			"meow f(xs litter[int]) litter[int] {\n  lick(xs, paw(x) {\n    x + 1\n  })\n}\n"},
		"a meow lambda with a bare return": {
			"lick([1], pounce paw(x) {\n  nya(x)\n  bring\n})\n", ""},
		"a meow lambda of one kind of literal": {
			"nyan classify = paw(n) { sniff (n > 10) { bring \"big\" } scratch { bring \"small\" } }\n",
			"nyan classify = paw(n) { sniff (n > 10) { \"big\" } scratch { \"small\" } }\n"},
		"a meow lambda of booleans": {
			"nyan big = paw(n) {\n  sniff (n > 10) {\n    bring yarn\n  }\n  bring hairball\n}\n",
			"nyan big = paw(n) {\n  sniff (n > 10) {\n    yarn\n  } scratch {\n    hairball\n  }\n}\n"},
		"a meow lambda that ends in a return, and nothing else": {
			"nyan inc = paw(x) {\n  nyan y = x\n  bring y + 1\n}\n",
			"nyan inc = paw(x) {\n  nyan y = x\n  y + 1\n}\n"},
		"branches of two types": {
			"nyan ys = lick([1, 2], paw(x) { sniff (x > 1) { bring 10 } scratch { bring \"small\" } })\n", ""},
		"a unit lambda with a value after the exit": {
			"nyan f = paw(x) {\n  sniff (x > 1) {\n    bring\n  }\n  x + 1\n}\n", ""},
	})
}

// A contract does not keep a function from being rewritten.
func TestFormatDropsTheReturnsOfAFunctionWithAContract(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"meow": {
			"meow f(x int) int\n  beg x > 0\n  vow prey > 0\n{\n  bring x\n}\n",
			"meow f(x int) int\n  beg x > 0\n  vow prey > 0\n{\n  x\n}\n"},
	})
}

// The marker for a pure function is gone, and means nothing.
func TestFormatRemovesTheRetiredPureMarkers(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"trill": {
			"trill meow f(x int) int {\n  x\n}\n",
			"meow f(x int) int {\n  x\n}\n"},
	})
}

// A name reduce is meow's own, and is left as written.
func TestFormatLeavesReduceAlone(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"meow is untouched": {
			"nyan reduce = 1\n", ""},
	})
}
