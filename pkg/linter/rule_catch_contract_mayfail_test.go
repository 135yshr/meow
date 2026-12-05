package linter

import "testing"

// A function that has a contract and is declared to fail is called under a
// handler for the failures it declares, so the handler is not for the contract
// alone and is left alone (#240).
func TestACatchAroundAFunctionThatMayFailIsNotReported(t *testing.T) {
	for name, src := range map[string]string{
		"meow furball":       "meow f(x int) int | furball\n  beg x > 0\n{\n  sniff (x == 7) { bring hiss(\"seven\") }\n  bring x\n}\nnya(f(1) ~> 0)\n",
		"meow bare furball":  "meow f(x int) furball\n  beg x > 0\n{\n  sniff (x == 7) { bring hiss(\"seven\") }\n}\nnya(f(1) ~> 0)\n",
		"meow gag":           "meow f(x int) int | furball\n  beg x > 0\n{\n  bring x\n}\nnya(gag(paw() { f(1) }))\n",
		"meow another call":  "meow g(x int) int | furball {\n  bring x\n}\nmeow f(x int) int\n  beg x > 0\n{\n  bring x\n}\nnya(f(1) + g(2) ~> 0)\n",
		"meow in a lambda":   "meow g(x int) int | furball {\n  bring x\n}\nmeow f(x int) int\n  beg x > 0\n{\n  bring x\n}\nnya(gag(paw() { nyan a = g(2)\n  f(a) }))\n",
		"meow a hiss":        "meow f(x int) int\n  beg x > 0\n{\n  bring x\n}\nnya(gag(paw() { bring hiss(\"no\") }))\nnya(gag(paw() { f(1) + hiss(\"no\") }))\n",
		"meow a method":      "kitty C { n: int }\ngroom C {\n  meow take(k int) int | furball\n    beg k <= self.n\n  {\n    bring self.n - k\n  }\n}\nnyan c = C(3)\nnya(c.take(5) ~> 0)\n",
		"meow a piped call":  "meow f(x int) int | furball\n  beg x > 0\n{\n  bring x\n}\nnya(1 |=| f ~> 0)\n",
		"whisker error":      "fn f(x int) int | error\n  requires x > 0\n{\n  return x\n}\nprint(f(1) catch 0)\n",
		"whisker bare error": "fn f(x int) error\n  requires x > 0\n{\n  return nil\n}\nprint(f(1) catch 0)\n",
		"whisker try":        "fn f(x int) int | error\n  requires x > 0\n{\n  return x\n}\nprint(try(fn() { f(1) }))\n",
		"whisker another":    "fn g(x int) int | error {\n  return x\n}\nfn f(x int) int\n  requires x > 0\n{\n  return x\n}\nprint(f(1) + g(2) catch 0)\n",
	} {
		t.Run(name, func(t *testing.T) {
			lintFn := lint
			if name[0] == 'w' {
				lintFn = lintWhisker
			}
			if diags := only(lintFn(t, src), "catch-contract"); len(diags) != 0 {
				t.Errorf("reported %v", diags)
			}
		})
	}
}

// Where the only thing a catch could be for is the contract, it is still
// reported, even when another function in the program may fail.
func TestACatchStillReportsWhereOnlyTheContractIsAtStake(t *testing.T) {
	const g = "meow g(x int) int | furball {\n  bring x\n}\n"
	for name, src := range map[string]string{
		"a may-fail function nobody calls there": g + "meow f(x int) int\n  beg x > 0\n{\n  bring x\n}\nnya(f(1) ~> 0)\n",
		"a contract and no declaration":          "meow f(x int) int\n  beg x > 0\n{\n  bring x\n}\nnya(f(1) ~> 0)\n",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := only(lint(t, src), "catch-contract"); len(diags) != 1 {
				t.Errorf("expected one diagnostic, got %v", diags)
			}
		})
	}
	const wg = "fn g(x int) int | error {\n  return x\n}\n"
	src := wg + "fn f(x int) int\n  requires x > 0\n{\n  return x\n}\nprint(f(1) catch 0)\n"
	if diags := only(lintWhisker(t, src), "catch-contract"); len(diags) != 1 {
		t.Errorf("whisker: expected one diagnostic, got %v", diags)
	}
}
