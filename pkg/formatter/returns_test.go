package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

func runStyle(t *testing.T, cases map[string]migrateCase) {
	t.Helper()
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			want := tc.want
			if want == "" {
				want = tc.in
			}
			got := FormatSourceIn(tc.d, tc.in, "t")
			if got != want {
				t.Errorf("formatted\n%s\nwant\n%s", got, want)
			}
			if again := FormatSourceIn(tc.d, got, "t"); again != got {
				t.Errorf("not idempotent:\n%s\nthen\n%s", got, again)
			}
		})
	}
}

// A `return` that ends a body is the value of the body already.
func TestFormatDropsATrailingReturn(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"whisker": {dialect.Whisker,
			"fn f(x int) int {\n  y := x + 1\n  return y * 2\n}\n",
			"fn f(x int) int {\n  y := x + 1\n  y * 2\n}\n"},
		"meow": {dialect.Meow,
			"meow f(x int) int {\n  nyan y = x + 1\n  bring y * 2\n}\n",
			"meow f(x int) int {\n  nyan y = x + 1\n  y * 2\n}\n"},
		"a method": {dialect.Whisker,
			"type Box struct { n int }\nfn (b Box) get() int {\n  return b.n\n}\n",
			"type Box struct { n int }\nfn (b Box) get() int {\n  b.n\n}\n"},
		"a failing function": {dialect.Whisker,
			"fn f(x int) int | error {\n  return x\n}\n",
			"fn f(x int) int | error {\n  x\n}\n"},
		"a one line body": {dialect.Whisker,
			"fn f(x int) int { return x }\n",
			"fn f(x int) int { x }\n"},
		"a catch with a handler": {dialect.Whisker,
			"fn f(x int) int | error {\n  return g(x) catch e {\n    return 0\n  }\n}\n",
			"fn f(x int) int | error {\n  g(x) catch e {\n    return 0\n  }\n}\n"},
	})
}

// The branches of an if/else or a match that ends the body give its value.
func TestFormatDropsTheReturnsOfATrailingIfOrMatch(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"if else": {dialect.Whisker,
			"fn f(x int) int {\n  if x > 0 {\n    return 1\n  } else {\n    return 2\n  }\n}\n",
			"fn f(x int) int {\n  if x > 0 {\n    1\n  } else {\n    2\n  }\n}\n"},
		"meow if else": {dialect.Meow,
			"meow f(x int) int {\n  sniff (x > 0) {\n    bring 1\n  } scratch {\n    bring 2\n  }\n}\n",
			"meow f(x int) int {\n  sniff (x > 0) {\n    1\n  } scratch {\n    2\n  }\n}\n"},
		"an else if chain": {dialect.Whisker,
			"fn f(x int) int {\n  if x > 0 {\n    return 1\n  } else if x < 0 {\n    return 2\n  } else {\n    return 3\n  }\n}\n",
			"fn f(x int) int {\n  if x > 0 {\n    1\n  } else if x < 0 {\n    2\n  } else {\n    3\n  }\n}\n"},
		"one branch already a value": {dialect.Whisker,
			"fn f(x int) int {\n  if x > 0 {\n    return 1\n  } else {\n    2\n  }\n}\n",
			"fn f(x int) int {\n  if x > 0 {\n    1\n  } else {\n    2\n  }\n}\n"},
		"statements before the return": {dialect.Whisker,
			"fn f(x int) int {\n  if x > 0 {\n    y := x * 2\n    return y\n  } else {\n    return 0\n  }\n}\n",
			"fn f(x int) int {\n  if x > 0 {\n    y := x * 2\n    y\n  } else {\n    0\n  }\n}\n"},
		"a match": {dialect.Whisker,
			"fn f(x int) int {\n  match x {\n    0 => {\n      return 1\n    }\n    _ => {\n      return 2\n    }\n  }\n}\n",
			"fn f(x int) int {\n  match x {\n    0 => {\n      1\n    }\n    _ => {\n      2\n    }\n  }\n}\n"},
		"an if in a match arm": {dialect.Whisker,
			"fn f(x int) int {\n  match x {\n    0 => {\n      if x > 1 {\n        return 1\n      } else {\n        return 2\n      }\n    }\n    _ => 3\n  }\n}\n",
			"fn f(x int) int {\n  match x {\n    0 => {\n      if x > 1 {\n        1\n      } else {\n        2\n      }\n    }\n    _ => 3\n  }\n}\n"},
	})
}

// `if c { return a }` and the rest of the body is an if with an else.
func TestFormatTurnsAnEarlyExitIntoAnElse(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"whisker": {dialect.Whisker,
			"fn f(x int) int {\n  if x < 2 {\n    return x\n  }\n  y := f(x - 1)\n  return y + 1\n}\n",
			"fn f(x int) int {\n  if x < 2 {\n    x\n  } else {\n    y := f(x - 1)\n    y + 1\n  }\n}\n"},
		"meow": {dialect.Meow,
			"meow f(x int) int {\n  sniff (x < 2) {\n    bring x\n  }\n  nyan y = f(x - 1)\n  bring y + 1\n}\n",
			"meow f(x int) int {\n  sniff (x < 2) {\n    x\n  } scratch {\n    nyan y = f(x - 1)\n    y + 1\n  }\n}\n"},
		"the rest ends in a value": {dialect.Whisker,
			"fn f(x int) int {\n  if x < 2 {\n    return x\n  }\n  f(x - 1) + 1\n}\n",
			"fn f(x int) int {\n  if x < 2 {\n    x\n  } else {\n    f(x - 1) + 1\n  }\n}\n"},
		"two early exits": {dialect.Whisker,
			"fn f(x int) int {\n  if x < 0 {\n    return 0\n  }\n  if x < 2 {\n    return x\n  }\n  return f(x - 1)\n}\n",
			"fn f(x int) int {\n  if x < 0 {\n    0\n  } else {\n    if x < 2 {\n      x\n    } else {\n      f(x - 1)\n    }\n  }\n}\n"},
		"a comment after the exit": {dialect.Whisker,
			"fn f(x int) int {\n  if x < 2 {\n    return x\n  } // base\n  return f(x - 1)\n}\n",
			"fn f(x int) int {\n  if x < 2 {\n    x\n  } else {\n    // base\n    f(x - 1)\n  }\n}\n"},
		"the rest ends in an if with returns": {dialect.Whisker,
			"fn f(x int) int {\n  if x < 0 {\n    return 0\n  }\n  if x > 9 {\n    return 9\n  } else {\n    return x\n  }\n}\n",
			"fn f(x int) int {\n  if x < 0 {\n    0\n  } else {\n    if x > 9 {\n      9\n    } else {\n      x\n    }\n  }\n}\n"},
	})
}

// A bare return that ends a function that gives no value is dropped.
func TestFormatDropsABareReturnAtTheEnd(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"unit": {dialect.Whisker,
			"effect fn f() unit {\n  print(1)\n  return\n}\n",
			"effect fn f() unit {\n  print(1)\n}\n"},
		"error": {dialect.Whisker,
			"effect fn f() error {\n  print(1)\n  return\n}\n",
			"effect fn f() error {\n  print(1)\n}\n"},
		"no result type": {dialect.Whisker,
			"effect fn f() {\n  print(1)\n  return\n}\n",
			"effect fn f() {\n  print(1)\n}\n"},
		"meow": {dialect.Meow,
			"pounce meow f() {\n  nya(1)\n  bring\n}\n",
			"pounce meow f() {\n  nya(1)\n}\n"},
		"a bare return that is not at the end": {dialect.Whisker,
			"effect fn f(x int) {\n  if x > 0 {\n    return\n  }\n  print(x)\n}\n", ""},
	})
}

// Whatever is not certain is left as written.
func TestFormatLeavesAReturnItCannotRemove(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"no result type, a value": {dialect.Whisker,
			"fn f(x int) {\n  return x\n}\n", ""},
		"a lambda passed to a call": {dialect.Whisker,
			"fn f(xs list[int]) list[int] {\n  return map(xs, fn(x) {\n    return x + 1\n  })\n}\n",
			"fn f(xs list[int]) list[int] {\n  map(xs, fn(x) {\n    return x + 1\n  })\n}\n"},
		"a lambda in a binding": {dialect.Whisker,
			"fn f(n int) int {\n  g := fn(x) {\n    return x\n  }\n  return g(n)\n}\n",
			"fn f(n int) int {\n  g := fn(x) {\n    return x\n  }\n  g(n)\n}\n"},
		"an if without an else that is last": {dialect.Whisker,
			"fn f(x int) int {\n  if x > 0 {\n    return 1\n  }\n}\n", ""},
		"an early exit that is not at the top": {dialect.Whisker,
			"fn f(x int) int {\n  if x > 0 {\n    if x > 5 {\n      return 5\n    }\n    return 1\n  } else {\n    return 0\n  }\n}\n", ""},
		"an early exit whose body goes on": {dialect.Whisker,
			"fn f(x int) int {\n  if x > 0 {\n    y := 1\n  }\n  return 2\n}\n",
			"fn f(x int) int {\n  if x > 0 {\n    y := 1\n  }\n  2\n}\n"},
		"an early exit that may not return": {dialect.Whisker,
			"fn f(x int) int {\n  if x > 0 {\n    if x > 3 {\n      return 1\n    }\n  }\n  return 2\n}\n", ""},
		"an early exit that is an else if": {dialect.Whisker,
			"fn f(x int) int {\n  if x > 0 {\n    return 1\n  } else if x < 0 {\n    return 2\n  }\n  return 3\n}\n", ""},
		"a rest that cannot be rewritten": {dialect.Whisker,
			"fn f(x int) int {\n  if x > 0 {\n    return 1\n  }\n  y := 2\n}\n", ""},
		"a return in a binding": {dialect.Whisker,
			"fn f(x int) int {\n  y := if x > 0 {\n    return 1\n  } else {\n    2\n  }\n  return y\n}\n", ""},
		"a function with a contract": {dialect.Whisker,
			"fn f(x int) int\n  requires x > 0\n  ensures result > 0\n{\n  return x\n}\n", ""},
		"a meow contract": {dialect.Meow,
			"meow f(x int) int\n  beg x > 0\n  vow prey > 0\n{\n  bring x\n}\n", ""},
	})
}

// A return in the handler of a catch is the handler's.
func TestFormatLeavesTheReturnOfAHandler(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"a handler": {dialect.Whisker,
			"fn f(x int) int | error {\n  y := g(x) catch e {\n    return 0\n  }\n  return y\n}\n",
			"fn f(x int) int | error {\n  y := g(x) catch e {\n    return 0\n  }\n  y\n}\n"},
	})
}

// The marker for a pure function is gone, and means nothing.
func TestFormatRemovesTheRetiredPureMarkers(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"pure fn": {dialect.Whisker,
			"pure fn f(x int) int {\n  x\n}\n",
			"fn f(x int) int {\n  x\n}\n"},
		"pure method": {dialect.Whisker,
			"type Box struct { n int }\npure fn (b Box) get() int {\n  b.n\n}\n",
			"type Box struct { n int }\nfn (b Box) get() int {\n  b.n\n}\n"},
		"pure effect fn is left to the parser": {dialect.Whisker,
			"pure fn f() {\n}\n",
			"fn f() {\n}\n"},
		"trill": {dialect.Meow,
			"trill meow f(x int) int {\n  x\n}\n",
			"meow f(x int) int {\n  x\n}\n"},
		"a variable called pure": {dialect.Whisker,
			"pure fn(int) int := f\n", ""},
	})
}

// Whisker's reduce is fold.
func TestFormatWritesReduceAsFold(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"a call": {dialect.Whisker,
			"total := reduce([1, 2], 0, fn(a, b) { a + b })\n",
			"total := fold([1, 2], 0, fn(a, b) { a + b })\n"},
		"a name the program declares": {dialect.Whisker,
			"fn reduce(x int) int {\n  x\n}\nprint(reduce(1))\n", ""},
		"a method": {dialect.Whisker,
			"x := s.reduce(1)\n", ""},
		"meow is untouched": {dialect.Meow,
			"nyan reduce = 1\n", ""},
	})
}

// A source that does not parse is left alone.
func TestFormatLeavesReturnsInASourceThatDoesNotParse(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"unfinished": {dialect.Whisker, "fn f(x int) int {\n  return x\n", ""},
	})
}
