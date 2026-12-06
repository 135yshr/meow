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
			if parseSource(tc.d, tc.in, "t") != nil && parseSource(tc.d, got, "t") == nil {
				t.Errorf("the result does not parse:\n%s", got)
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
			"fn f(x Int) Int {\n  y := x + 1\n  return y * 2\n}\n",
			"fn f(x Int) Int {\n  y := x + 1\n  y * 2\n}\n"},
		"meow": {dialect.Meow,
			"meow f(x int) int {\n  nyan y = x + 1\n  bring y * 2\n}\n",
			"meow f(x int) int {\n  nyan y = x + 1\n  y * 2\n}\n"},
		"a function over a record": {dialect.Whisker,
			"type Box struct { n Int }\nfn get(b Box) Int {\n  return b.n\n}\n",
			"type Box struct { n Int }\nfn get(b Box) Int {\n  b.n\n}\n"},
		"a failing function": {dialect.Whisker,
			"fn f(x Int) Result[Int, String] {\n  return x\n}\n",
			"fn f(x Int) Result[Int, String] {\n  x\n}\n"},
		"a one line body": {dialect.Whisker,
			"fn f(x Int) Int { return x }\n",
			"fn f(x Int) Int { x }\n"},
	})
}

// The branches of an if/else or a match that ends the body give its value.
func TestFormatDropsTheReturnsOfATrailingIfOrMatch(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"if else": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    return 1\n  } else {\n    return 2\n  }\n}\n",
			"fn f(x Int) Int {\n  if x > 0 {\n    1\n  } else {\n    2\n  }\n}\n"},
		"meow if else": {dialect.Meow,
			"meow f(x int) int {\n  sniff (x > 0) {\n    bring 1\n  } scratch {\n    bring 2\n  }\n}\n",
			"meow f(x int) int {\n  sniff (x > 0) {\n    1\n  } scratch {\n    2\n  }\n}\n"},
		"an else if chain": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    return 1\n  } else if x < 0 {\n    return 2\n  } else {\n    return 3\n  }\n}\n",
			"fn f(x Int) Int {\n  if x > 0 {\n    1\n  } else if x < 0 {\n    2\n  } else {\n    3\n  }\n}\n"},
		"one branch already a value": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    return 1\n  } else {\n    2\n  }\n}\n",
			"fn f(x Int) Int {\n  if x > 0 {\n    1\n  } else {\n    2\n  }\n}\n"},
		"statements before the return": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    y := x * 2\n    return y\n  } else {\n    return 0\n  }\n}\n",
			"fn f(x Int) Int {\n  if x > 0 {\n    y := x * 2\n    y\n  } else {\n    0\n  }\n}\n"},
		"a match": {dialect.Whisker,
			"fn f(x Int) Int {\n  match x {\n    0 => {\n      return 1\n    }\n    _ => {\n      return 2\n    }\n  }\n}\n",
			"fn f(x Int) Int {\n  match x {\n    0 => {\n      1\n    }\n    _ => {\n      2\n    }\n  }\n}\n"},
		"an if in a match arm": {dialect.Whisker,
			"fn f(x Int) Int {\n  match x {\n    0 => {\n      if x > 1 {\n        return 1\n      } else {\n        return 2\n      }\n    }\n    _ => 3\n  }\n}\n",
			"fn f(x Int) Int {\n  match x {\n    0 => {\n      if x > 1 {\n        1\n      } else {\n        2\n      }\n    }\n    _ => 3\n  }\n}\n"},
	})
}

// `if c { return a }` and the rest of the body is an if with an else.
func TestFormatTurnsAnEarlyExitIntoAnElse(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"whisker": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x < 2 {\n    return x\n  }\n  y := f(x - 1)\n  return y + 1\n}\n",
			"fn f(x Int) Int {\n  if x < 2 {\n    x\n  } else {\n    y := f(x - 1)\n    y + 1\n  }\n}\n"},
		"meow": {dialect.Meow,
			"meow f(x int) int {\n  sniff (x < 2) {\n    bring x\n  }\n  nyan y = f(x - 1)\n  bring y + 1\n}\n",
			"meow f(x int) int {\n  sniff (x < 2) {\n    x\n  } scratch {\n    nyan y = f(x - 1)\n    y + 1\n  }\n}\n"},
		"the rest ends in a value": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x < 2 {\n    return x\n  }\n  f(x - 1) + 1\n}\n",
			"fn f(x Int) Int {\n  if x < 2 {\n    x\n  } else {\n    f(x - 1) + 1\n  }\n}\n"},
		"two early exits": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x < 0 {\n    return 0\n  }\n  if x < 2 {\n    return x\n  }\n  return f(x - 1)\n}\n",
			"fn f(x Int) Int {\n  if x < 0 {\n    0\n  } else {\n    if x < 2 {\n      x\n    } else {\n      f(x - 1)\n    }\n  }\n}\n"},
		"a comment after the exit": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x < 2 {\n    return x\n  } // base\n  return f(x - 1)\n}\n",
			"fn f(x Int) Int {\n  if x < 2 {\n    x\n  } else {\n    // base\n    f(x - 1)\n  }\n}\n"},
		"the rest ends in an if with returns": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x < 0 {\n    return 0\n  }\n  if x > 9 {\n    return 9\n  } else {\n    return x\n  }\n}\n",
			"fn f(x Int) Int {\n  if x < 0 {\n    0\n  } else {\n    if x > 9 {\n      9\n    } else {\n      x\n    }\n  }\n}\n"},
	})
}

// A bare return that ends a function that gives no value is dropped.
func TestFormatDropsABareReturnAtTheEnd(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"unit": {dialect.Whisker,
			"effect fn f() Unit {\n  print(1)\n  return\n}\n",
			"effect fn f() Unit {\n  print(1)\n}\n"},
		"no result type": {dialect.Whisker,
			"effect fn f() {\n  print(1)\n  return\n}\n",
			"effect fn f() {\n  print(1)\n}\n"},
		"meow": {dialect.Meow,
			"pounce meow f() {\n  nya(1)\n  bring\n}\n",
			"pounce meow f() {\n  nya(1)\n}\n"},
		"only a return": {dialect.Whisker,
			"effect fn f() {\n  return\n}\n",
			"effect fn f() {\n}\n"},
		"a branch that ends in one": {dialect.Whisker,
			"effect fn f(x Int) {\n  if x > 0 {\n    print(1)\n    return\n  } else {\n    print(2)\n    return\n  }\n}\n",
			"effect fn f(x Int) {\n  if x > 0 {\n    print(1)\n  } else {\n    print(2)\n  }\n}\n"},
		"an if without an else that ends the body": {dialect.Whisker,
			"effect fn f(x Int) {\n  if x > 0 {\n    print(1)\n    return\n  }\n}\n",
			"effect fn f(x Int) {\n  if x > 0 {\n    print(1)\n  }\n}\n"},
		"a match arm that ends in one": {dialect.Whisker,
			"effect fn f(x Int) {\n  match x {\n    0 => {\n      print(0)\n      return\n    }\n    _ => print(1)\n  }\n}\n",
			"effect fn f(x Int) {\n  match x {\n    0 => {\n      print(0)\n    }\n    _ => print(1)\n  }\n}\n"},
	})
}

// In a function that gives no value, `if c { a; return }` and the rest of the
// block is an if with an else, and a return with a value loses its keyword.
func TestFormatTurnsAnEarlyExitOfAUnitFunctionIntoAnElse(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"a bare return": {dialect.Whisker,
			"effect fn f(x Int) {\n  if x > 0 {\n    print(1)\n    return\n  }\n  print(x)\n}\n",
			"effect fn f(x Int) {\n  if x > 0 {\n    print(1)\n  } else {\n    print(x)\n  }\n}\n"},
		"meow": {dialect.Meow,
			"pounce meow f(x int) {\n  sniff (x > 0) {\n    nya(1)\n    bring\n  }\n  nya(x)\n}\n",
			"pounce meow f(x int) {\n  sniff (x > 0) {\n    nya(1)\n  } scratch {\n    nya(x)\n  }\n}\n"},
		"meow, an exit that has nothing else to do": {dialect.Meow,
			"pounce meow f(x int) {\n  sniff (x > 0) {\n    bring\n  }\n  nya(x)\n}\n",
			"pounce meow f(x int) {\n  sniff (x > 0) {\n  } scratch {\n    nya(x)\n  }\n}\n"},
		"unit": {dialect.Whisker,
			"effect fn f(x Int) Unit {\n  if x > 0 {\n    print(1)\n    return\n  }\n  print(x)\n}\n",
			"effect fn f(x Int) Unit {\n  if x > 0 {\n    print(1)\n  } else {\n    print(x)\n  }\n}\n"},
		"an exit that has nothing else to do": {dialect.Whisker,
			"effect fn f(x Int) {\n  if x > 0 {\n    return\n  }\n  print(x)\n}\n",
			"effect fn f(x Int) {\n  if x > 0 {\n  } else {\n    print(x)\n  }\n}\n"},
		"a rest that does not end in a value": {dialect.Whisker,
			"effect fn f(x Int) {\n  if x > 0 {\n    return\n  }\n  y := x + 1\n}\n",
			"effect fn f(x Int) {\n  if x > 0 {\n  } else {\n    y := x + 1\n  }\n}\n"},
		"an else if chain": {dialect.Whisker,
			"effect fn f(x Int) {\n  if x > 0 {\n    return\n  } else if x < 0 {\n    print(1)\n    return\n  }\n  print(x)\n}\n",
			"effect fn f(x Int) {\n  if x > 0 {\n  } else if x < 0 {\n    print(1)\n  } else {\n    print(x)\n  }\n}\n"},
		"two early exits": {dialect.Whisker,
			"effect fn f(x Int) {\n  if x < 0 {\n    return\n  }\n  if x > 9 {\n    return\n  }\n  print(x)\n}\n",
			"effect fn f(x Int) {\n  if x < 0 {\n  } else {\n    if x > 9 {\n    } else {\n      print(x)\n    }\n  }\n}\n"},
		"a value, no result type": {dialect.Whisker,
			"fn f(x Int) {\n  return x\n}\n",
			"fn f(x Int) {\n  x\n}\n"},
		"a value in an early exit": {dialect.Whisker,
			"effect fn f(x Int) {\n  if x > 0 {\n    return print(1)\n  }\n  print(x)\n}\n",
			"effect fn f(x Int) {\n  if x > 0 {\n    print(1)\n  } else {\n    print(x)\n  }\n}\n"},
		"a value, a result type of unit": {dialect.Whisker,
			"effect fn f(x Int) Unit {\n  return print(x)\n}\n", ""},
		"an exit at depth": {dialect.Whisker,
			"effect fn f(x Int) {\n  if x > 0 {\n    if x > 5 {\n      return\n    }\n    print(1)\n  } else {\n    print(2)\n  }\n}\n",
			"effect fn f(x Int) {\n  if x > 0 {\n    if x > 5 {\n    } else {\n      print(1)\n    }\n  } else {\n    print(2)\n  }\n}\n"},
		"an exit that may not return": {dialect.Whisker,
			"effect fn f(x Int) {\n  if x > 0 {\n    if x > 3 {\n      return\n    }\n  }\n  print(x)\n}\n", ""},
	})
}

// An early exit is turned into an else in any block whose end is known.
func TestFormatTurnsAnEarlyExitAtDepthIntoAnElse(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"in an if branch": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    if x > 5 {\n      return 5\n    }\n    return 1\n  } else {\n    return 0\n  }\n}\n",
			"fn f(x Int) Int {\n  if x > 0 {\n    if x > 5 {\n      5\n    } else {\n      1\n    }\n  } else {\n    0\n  }\n}\n"},
		"meow, in an else": {dialect.Meow,
			"meow f(x int) int {\n  sniff (x > 0) {\n    bring 1\n  } scratch {\n    sniff (x < -5) {\n      bring -5\n    }\n    bring 0\n  }\n}\n",
			"meow f(x int) int {\n  sniff (x > 0) {\n    1\n  } scratch {\n    sniff (x < -5) {\n      -5\n    } scratch {\n      0\n    }\n  }\n}\n"},
		"in a match arm": {dialect.Whisker,
			"fn f(x Int) Int {\n  match x {\n    0 => {\n      if x > 5 {\n        return 5\n      }\n      return 1\n    }\n    _ => 3\n  }\n}\n",
			"fn f(x Int) Int {\n  match x {\n    0 => {\n      if x > 5 {\n        5\n      } else {\n        1\n      }\n    }\n    _ => 3\n  }\n}\n"},
		"in a lambda": {dialect.Whisker,
			"nums := map([1, 2], fn(x) {\n  if x > 1 {\n    return 10\n  }\n  return 20\n})\n",
			"nums := map([1, 2], fn(x) {\n  if x > 1 {\n    10\n  } else {\n    20\n  }\n})\n"},
		"in an else if, which has no braces of its own": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    return 1\n  } else if x < -5 {\n    if x < -9 {\n      return -9\n    }\n    return -5\n  } else {\n    return 0\n  }\n}\n",
			"fn f(x Int) Int {\n  if x > 0 {\n    1\n  } else if x < -5 {\n    if x < -9 {\n      -9\n    } else {\n      -5\n    }\n  } else {\n    0\n  }\n}\n"},
	})
}

// An else-if chain whose every branch exits is one early exit.
func TestFormatTurnsAnElseIfChainIntoAnElse(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"whisker": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    return 1\n  } else if x < 0 {\n    return 2\n  }\n  return 3\n}\n",
			"fn f(x Int) Int {\n  if x > 0 {\n    1\n  } else if x < 0 {\n    2\n  } else {\n    3\n  }\n}\n"},
		"meow": {dialect.Meow,
			"meow f(x int) int {\n  sniff (x > 0) {\n    bring 1\n  } scratch sniff (x < 0) {\n    bring 2\n  }\n  bring 3\n}\n",
			"meow f(x int) int {\n  sniff (x > 0) {\n    1\n  } scratch sniff (x < 0) {\n    2\n  } scratch {\n    3\n  }\n}\n"},
		"three ifs and statements before the rest": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    return 1\n  } else if x < 0 {\n    return 2\n  } else if x == 0 {\n    return 3\n  }\n  y := 4\n  return y\n}\n",
			"fn f(x Int) Int {\n  if x > 0 {\n    1\n  } else if x < 0 {\n    2\n  } else if x == 0 {\n    3\n  } else {\n    y := 4\n    y\n  }\n}\n"},
		"a branch that does not exit": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    return 1\n  } else if x < 0 {\n    y := 2\n  }\n  return 3\n}\n", ""},
		"an else that ends the chain, and more after it": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    return 1\n  } else if x < 0 {\n    return 2\n  } else {\n    return 3\n  }\n  return 4\n}\n", ""},
	})
}

// A return in a lambda belongs to the lambda: it is planned apart from the
// function around it.
func TestFormatDropsTheReturnsOfALambda(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"a value": {dialect.Whisker,
			"fn f(xs List[Int]) List[Int] {\n  return map(xs, fn(x) {\n    return x + 1\n  })\n}\n",
			"fn f(xs List[Int]) List[Int] {\n  map(xs, fn(x) {\n    x + 1\n  })\n}\n"},
		"meow": {dialect.Meow,
			"meow f(xs litter[int]) litter[int] {\n  bring lick(xs, paw(x) {\n    bring x + 1\n  })\n}\n",
			"meow f(xs litter[int]) litter[int] {\n  lick(xs, paw(x) {\n    x + 1\n  })\n}\n"},
		"at the top of the program": {dialect.Whisker,
			"inc := fn(x) {\n  y := x + 1\n  return y\n}\n",
			"inc := fn(x) {\n  y := x + 1\n  y\n}\n"},
		"in a binding": {dialect.Whisker,
			"fn f(n Int) Int {\n  g := fn(x) {\n    return x\n  }\n  return g(n)\n}\n",
			"fn f(n Int) Int {\n  g := fn(x) {\n    x\n  }\n  g(n)\n}\n"},
		"a lambda with a bare return": {dialect.Whisker,
			"each([1], effect fn(x) {\n  print(x)\n  return\n})\n", ""},
		"a meow lambda with a bare return": {dialect.Meow,
			"lick([1], pounce paw(x) {\n  nya(x)\n  bring\n})\n", ""},
		"an if else": {dialect.Whisker,
			"nums := map([1], fn(x) {\n  if x > 0 {\n    return 1\n  } else {\n    return 2\n  }\n})\n",
			"nums := map([1], fn(x) {\n  if x > 0 {\n    1\n  } else {\n    2\n  }\n})\n"},
		"an early exit with a bare return": {dialect.Whisker,
			"each([1], effect fn(x) {\n  if x > 0 {\n    print(x)\n    return\n  }\n  print(0)\n})\n", ""},
		"a lambda with a lambda": {dialect.Whisker,
			"g := fn(x) {\n  h := fn(y) {\n    return y\n  }\n  return h(x)\n}\n",
			"g := fn(x) {\n  h := fn(y) {\n    y\n  }\n  h(x)\n}\n"},
		"in a function that cannot be rewritten": {dialect.Whisker,
			"fn f(x Int) Int {\n  y := if x > 0 {\n    return 1\n  } else {\n    2\n  }\n  g := fn(z) {\n    return z\n  }\n  return g(y)\n}\n",
			"fn f(x Int) Int {\n  y := if x > 0 {\n    return 1\n  } else {\n    2\n  }\n  g := fn(z) {\n    z\n  }\n  return g(y)\n}\n"},
		"a meow lambda of one kind of literal": {dialect.Meow,
			"nyan classify = paw(n) { sniff (n > 10) { bring \"big\" } scratch { bring \"small\" } }\n",
			"nyan classify = paw(n) { sniff (n > 10) { \"big\" } scratch { \"small\" } }\n"},
		"a meow lambda of booleans": {dialect.Meow,
			"nyan big = paw(n) {\n  sniff (n > 10) {\n    bring yarn\n  }\n  bring hairball\n}\n",
			"nyan big = paw(n) {\n  sniff (n > 10) {\n    yarn\n  } scratch {\n    hairball\n  }\n}\n"},
		"a meow lambda that ends in a return, and nothing else": {dialect.Meow,
			"nyan inc = paw(x) {\n  nyan y = x\n  bring y + 1\n}\n",
			"nyan inc = paw(x) {\n  nyan y = x\n  y + 1\n}\n"},
		"branches of two types": {dialect.Meow,
			"nyan ys = lick([1, 2], paw(x) { sniff (x > 1) { bring 10 } scratch { bring \"small\" } })\n", ""},
		"an early exit whose rest has another type": {dialect.Whisker,
			"each([1], effect fn(x) {\n  if x > 1 {\n    return 10\n  }\n  print(x)\n})\n", ""},
		"a unit lambda with a value after the exit": {dialect.Meow,
			"nyan f = paw(x) {\n  sniff (x > 1) {\n    bring\n  }\n  x + 1\n}\n", ""},
		"an early exit whose rest is not a literal": {dialect.Whisker,
			"g := fn(x) {\n  if x > 1 {\n    return 10\n  }\n  x\n}\n", ""},
		"a rest that ends in an if without an else": {dialect.Whisker,
			"a := map([0, 1, 2], effect fn(x) {\n  if x > 1 {\n    return 10\n  }\n  if x == 0 {\n    print(\"zero\")\n  }\n})\n", ""},
		"returns of ints and floats": {dialect.Whisker,
			"g := fn(x) {\n  if x > 1 {\n    return 1\n  }\n  return 2.5\n}\n", ""},
		"returns that are not literals": {dialect.Whisker,
			"g := fn(x) {\n  if x > 1 {\n    return x\n  }\n  return 2\n}\n", ""},
		"a lambda that mixes bare returns and values": {dialect.Whisker,
			"g := fn(x) {\n  if x > 0 {\n    return\n  }\n  return x\n}\n", ""},
		"a lambda that may not return": {dialect.Whisker,
			"g := fn(x) {\n  if x > 0 {\n    return x\n  }\n}\n", ""},
		"a lambda in a map literal": {dialect.Whisker,
			"m := {\"a\": fn(x) {\n  return x\n}}\n",
			"m := {\"a\": fn(x) {\n    x\n  }}\n"},
	})
}

// A contract does not keep a function from being rewritten.
func TestFormatDropsTheReturnsOfAFunctionWithAContract(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"whisker": {dialect.Whisker,
			"fn f(x Int) Int\n  requires x > 0\n  ensures result > 0\n{\n  return x\n}\n",
			"fn f(x Int) Int\n  requires x > 0\n  ensures result > 0\n{\n  x\n}\n"},
		"meow": {dialect.Meow,
			"meow f(x int) int\n  beg x > 0\n  vow prey > 0\n{\n  bring x\n}\n",
			"meow f(x int) int\n  beg x > 0\n  vow prey > 0\n{\n  x\n}\n"},
		"an early exit": {dialect.Whisker,
			"fn f(x Int) Int\n  requires x > 0\n  ensures result > 0\n{\n  if x < 2 {\n    return 1\n  }\n  return x\n}\n",
			"fn f(x Int) Int\n  requires x > 0\n  ensures result > 0\n{\n  if x < 2 {\n    1\n  } else {\n    x\n  }\n}\n"},
	})
}

// Whatever is not certain is left as written.
func TestFormatLeavesAReturnItCannotRemove(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"an if without an else that is last": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    return 1\n  }\n}\n", ""},
		"an early exit whose body goes on": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    y := 1\n  }\n  return 2\n}\n",
			"fn f(x Int) Int {\n  if x > 0 {\n    y := 1\n  }\n  2\n}\n"},
		"an early exit that may not return": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    if x > 3 {\n      return 1\n    }\n  }\n  return 2\n}\n", ""},
		"a rest that cannot be rewritten": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    return 1\n  }\n  y := 2\n}\n", ""},
		"a return in a binding": {dialect.Whisker,
			"fn f(x Int) Int {\n  y := if x > 0 {\n    return 1\n  } else {\n    2\n  }\n  return y\n}\n", ""},
		"an early exit followed by a bare else": {dialect.Whisker,
			"fn f(x Int) Int {\n  if x > 0 {\n    return 1\n  } else {\n    y := 2\n  }\n  return 3\n}\n", ""},
		"a return with no value in a function with a result": {dialect.Whisker,
			"fn f(x Int) Int {\n  return\n}\n", ""},
	})
}

// The marker for a pure function is gone, and means nothing.
func TestFormatRemovesTheRetiredPureMarkers(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"pure fn": {dialect.Whisker,
			"pure fn f(x Int) Int {\n  x\n}\n",
			"fn f(x Int) Int {\n  x\n}\n"},
		"pure effect fn is left to the parser": {dialect.Whisker,
			"pure fn f() {\n}\n",
			"fn f() {\n}\n"},
		"trill": {dialect.Meow,
			"trill meow f(x int) int {\n  x\n}\n",
			"meow f(x int) int {\n  x\n}\n"},
		"a variable called pure": {dialect.Whisker,
			"pure fn(Int) Int := f\n", ""},
	})
}

// Whisker's reduce is fold.
func TestFormatWritesReduceAsFold(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"a call": {dialect.Whisker,
			"total := reduce([1, 2], 0, fn(a, b) { a + b })\n",
			"total := fold([1, 2], 0, fn(a, b) { a + b })\n"},
		"a name the program declares": {dialect.Whisker,
			"fn reduce(x Int) Int {\n  x\n}\nprint(reduce(1))\n", ""},
		"a method": {dialect.Whisker,
			"x := s.reduce(1)\n", ""},
		"meow is untouched": {dialect.Meow,
			"nyan reduce = 1\n", ""},
	})
}

// A source that does not parse is left alone.
func TestFormatLeavesReturnsInASourceThatDoesNotParse(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"unfinished": {dialect.Whisker, "fn f(x Int) Int {\n  return x\n", ""},
	})
}

// The braces of a condition are not the braces of the body.
func TestFormatFindsTheBodyOfAnIfWhoseConditionHasBraces(t *testing.T) {
	runStyle(t, map[string]migrateCase{
		"a match": {dialect.Whisker,
			"fn g(x Int) Int {\n  return x + 1\n}\nfn f(x Int) Int {\n  if match x {\n    0 => true\n    _ => false\n  } {\n    return 10\n  }\n  return x\n}\n",
			"fn g(x Int) Int {\n  x + 1\n}\nfn f(x Int) Int {\n  if match x {\n    0 => true\n    _ => false\n  } {\n    return 10\n  }\n  return x\n}\n"},
		"a one line match": {dialect.Whisker,
			"fn g(x Int) Int {\n  return x + 1\n}\nfn f(x Int) Int {\n  if match x { 0 => true, _ => false } {\n    return 10\n  }\n  return x\n}\n",
			"fn g(x Int) Int {\n  x + 1\n}\nfn f(x Int) Int {\n  if match x { 0 => true, _ => false } {\n    return 10\n  }\n  return x\n}\n"},
		"a map literal": {dialect.Whisker,
			"fn g(x Int) Int {\n  return x + 1\n}\nfn f(m Dict[Int]) Int {\n  if m == {} {\n    return 10\n  }\n  return 1\n}\n",
			"fn g(x Int) Int {\n  x + 1\n}\nfn f(m Dict[Int]) Int {\n  if m == {} {\n    return 10\n  }\n  return 1\n}\n"},
	})
}
