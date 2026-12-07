package checker_test

import (
	"strings"
	"testing"
	"time"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/types"
	"github.com/135yshr/meow/pkg/whisker"
)

// strictErrs checks src in the dialect, strict or not, with the Go packages
// given (or none), and answers the errors, one to a line.
func strictErrs(t *testing.T, d *dialect.Dialect, src string, strict bool, gp types.GoPackages) string {
	t.Helper()
	var opts []checker.Option
	if strict {
		opts = append(opts, checker.WithStrict())
	}
	if gp != nil {
		opts = append(opts, checker.WithGoPackages(gp))
	}
	var errs []*checker.TypeError
	if d == dialect.Whisker {
		prog, perrs := whisker.Parse(src, "t.wsk")
		if len(perrs) > 0 {
			t.Fatalf("parse: %v\n%s", perrs, src)
		}
		_, errs = checker.NewWithDialect(d, opts...).Check(prog)
	} else {
		prog, perrs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
		if len(perrs) > 0 {
			t.Fatalf("parse: %v\n%s", perrs, src)
		}
		_, errs = checker.NewWithDialect(d, opts...).Check(prog)
	}
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error() + "\n")
	}
	return b.String()
}

// strictCase is one program in both dialects. wantWsk and wantMeow are what
// strict mode must say, and looseWsk and looseMeow what the checker says
// without it; "" means no errors at all.
type strictCase struct {
	name                string
	wsk, meow           string
	gp                  types.GoPackages
	wantWsk, wantMeow   string
	looseWsk, looseMeow string
}

func runStrictCases(t *testing.T, cases []strictCase) {
	t.Helper()
	for _, tc := range cases {
		for _, d := range []struct {
			d             *dialect.Dialect
			src           string
			strict, loose string
		}{
			{dialect.Whisker, tc.wsk, tc.wantWsk, tc.looseWsk},
			{dialect.Meow, tc.meow, tc.wantMeow, tc.looseMeow},
		} {
			check := func(t *testing.T, strict bool, want string) {
				t.Helper()
				got := strictErrs(t, d.d, d.src, strict, tc.gp)
				switch {
				case want == "" && got != "":
					t.Errorf("strict=%v: unexpected errors:\n%s", strict, got)
				case want != "" && !strings.Contains(got, want):
					t.Errorf("strict=%v: errors = %q, want one containing %q", strict, got, want)
				}
			}
			t.Run(tc.name+"/"+d.d.Name+"/strict", func(t *testing.T) { check(t, true, d.strict) })
			t.Run(tc.name+"/"+d.d.Name+"/loose", func(t *testing.T) { check(t, false, d.loose) })
		}
	}
}

func TestStrictModeRefusesCallsOfUnknownValues(t *testing.T) {
	const (
		wskCall  = "function f is pure, so it cannot call g, whose type is not known, so it cannot be shown to have no side effects (give it a type, for instance by reading it with decode); declare it as effect fn"
		meowCall = "function f is pure, so it cannot call g, whose type is not known, so it cannot be shown to have no side effects (give it a type, for instance by reading it with taste); declare it as pounce meow"
	)
	runStrictCases(t, []strictCase{
		{name: "a call of an untyped parameter",
			wsk:      "fn f(g Dynamic, x Int) Int {\n  g(x)\n}\n",
			meow:     "meow f(g mystery, x int) int {\n  g(x)\n}\n",
			wantWsk:  wskCall,
			wantMeow: meowCall},
		{name: "a call of an untyped variable",
			wsk:      "fn f(x Int) Int {\n  g := {\"k\": 1}[\"k\"]\n  g(x)\n}\n",
			meow:     "meow f(x int) int {\n  nyan g = {\"k\": 1}[\"k\"]\n  g(x)\n}\n",
			wantWsk:  wskCall,
			wantMeow: meowCall},
		{name: "a pipe into an untyped parameter",
			wsk:      "fn f(g Dynamic, x Int) Int {\n  x |> g\n}\n",
			meow:     "meow f(g mystery, x int) int {\n  x |=| g\n}\n",
			wantWsk:  wskCall,
			wantMeow: meowCall},
		{name: "a pipe into a call of an untyped parameter",
			wsk:      "fn f(g Dynamic, x Int) Int {\n  x |> g(1)\n}\n",
			meow:     "meow f(g mystery, x int) int {\n  x |=| g(1)\n}\n",
			wantWsk:  wskCall,
			wantMeow: meowCall},
		{name: "a call of a call's result",
			wsk:      "fn f(g Dynamic, x Int) Int {\n  g(x)(x)\n}\n",
			meow:     "meow f(g mystery, x int) int {\n  g(x)(x)\n}\n",
			wantWsk:  "cannot call g(x)",
			wantMeow: "cannot call g(x)"},
		{name: "a member of an untyped value",
			wsk:      "fn f(g Dynamic, x Int) Int {\n  g.run(x)\n}\n",
			meow:     "meow f(g mystery, x int) int {\n  g.run(x)\n}\n",
			wantWsk:  "cannot call g.run, whose type is not known",
			wantMeow: "cannot call g.run, whose type is not known"},
		{name: "a pipe into a member of an untyped value",
			wsk:      "fn f(g Dynamic, x Int) Int {\n  x |> g.run\n}\n",
			meow:     "meow f(g mystery, x int) int {\n  x |=| g.run\n}\n",
			wantWsk:  "cannot call g.run, whose type is not known",
			wantMeow: "cannot call g.run, whose type is not known"},
		{name: "an untyped function handed to map",
			wsk:      "fn f(g Dynamic, xs List[Int]) List[Int] {\n  map(xs, g)\n}\n",
			meow:     "meow f(g mystery, xs litter[int]) litter[int] {\n  lick(xs, g)\n}\n",
			wantWsk:  "cannot call map with g, whose type is not known",
			wantMeow: "cannot call lick with g, whose type is not known"},
		{name: "an untyped function handed to decodeMap, which takes it first",
			wsk:      "fn f(g Dynamic) Decoder[Int] {\n  decodeMap(g, asInt)\n}\n",
			meow:     "meow f(g mystery) palate[int] {\n  taste_map(g, taste_int)\n}\n",
			wantWsk:  "cannot call decodeMap with g, whose type is not known",
			wantMeow: "cannot call taste_map with g, whose type is not known"},
		{name: "an untyped decoder handed to decodeMap is no call",
			wsk:  "fn f(d Dynamic) Decoder[Int] {\n  decodeMap(fn(x Int) { x + 1 }, d)\n}\n",
			meow: "meow f(d mystery) palate[int] {\n  taste_map(paw(x int) { x + 1 }, d)\n}\n"},
		{name: "an untyped list handed to map is no call",
			wsk:  "fn f(xs Dynamic) List[Int] {\n  map(xs, fn(x Int) { x + 1 })\n}\n",
			meow: "meow f(xs mystery) litter[int] {\n  lick(xs, paw(x int) { x + 1 })\n}\n"},
		{name: "a call in a contract clause",
			wsk:      "fn f(g Dynamic, x Int) Int\n  requires g(x) > 0\n{\n  x\n}\n",
			meow:     "meow f(g mystery, x int) int\n  beg g(x) > 0\n{\n  x\n}\n",
			wantWsk:  "a contract clause must be pure, so it cannot call g, whose type is not known",
			wantMeow: "a contract clause must be pure, so it cannot call g, whose type is not known"},
		{name: "an unmarked lambda becomes one with effects",
			wsk:      "fn apply(h fn(Int) Int, x Int) Int { h(x) }\nfn f(g Dynamic, x Int) Int {\n  apply(fn(y Int) { g(y) }, x)\n}\n",
			meow:     "meow apply(h paw(int) int, x int) int { h(x) }\nmeow f(g mystery, x int) int {\n  apply(paw(y int) { g(y) }, x)\n}\n",
			wantWsk:  "expected fn(Int) Int but got",
			wantMeow: "expected paw(int) int but got"},
		{name: "an untyped value handed to a pure function type",
			wsk:      "fn apply(h fn(Int) Int, x Int) Int { h(x) }\nfn f(g Dynamic, x Int) Int {\n  apply(g, x)\n}\n",
			meow:     "meow apply(h paw(int) int, x int) int { h(x) }\nmeow f(g mystery, x int) int {\n  apply(g, x)\n}\n",
			wantWsk:  "Argument 1: g has no known type, so it cannot be shown to be a pure function",
			wantMeow: "Argument 1: g has no known type, so it cannot be shown to be a pure function"},
		{name: "an untyped value handed to a function type with effects",
			wsk:  "effect fn apply(h effect fn(Int) Int, x Int) Int { h(x) }\nfn f(g Dynamic, x Int) {\n  apply(g, x)\n}\n",
			meow: "pounce meow apply(h pounce paw(int) int, x int) int { h(x) }\nmeow f(g mystery, x int) {\n  apply(g, x)\n}\n",
			// apply has effects, so a pure f may not call it; that is not new.
			wantWsk:   "cannot call apply, which has side effects",
			wantMeow:  "cannot call apply, which has side effects",
			looseWsk:  "cannot call apply, which has side effects",
			looseMeow: "cannot call apply, which has side effects"},
	})
}

func TestStrictModeAcceptsWhatIsShownToBePure(t *testing.T) {
	runStrictCases(t, []strictCase{
		{name: "fully typed pure code",
			wsk:  "fn double(x Int) Int { x * 2 }\nfn f(xs List[Int], h fn(Int) Int) List[Int] {\n  map(xs, h) |> map(double)\n}\nfn g(x Int) Int { f([x], double)[0] + len([1]) }\n",
			meow: "meow double(x int) int { x * 2 }\nmeow f(xs litter[int], h paw(int) int) litter[int] {\n  lick(xs, h) |=| lick(double)\n}\nmeow g(x int) int { f([x], double)[0] + len([1]) }\n"},
		{name: "an effect function may call an unknown value",
			wsk:  "effect fn f(g Dynamic, x Int) Int {\n  g(x)\n  x |> g\n  g.run(x)\n}\n",
			meow: "pounce meow f(g mystery, x int) int {\n  g(x)\n  x |=| g\n  g.run(x)\n}\n"},
		{name: "the top level may call an unknown value",
			wsk:  "g := {\"k\": 1}[\"k\"]\nprint(g(1))\nprint(1 |> g)\n",
			meow: "nyan g = {\"k\": 1}[\"k\"]\nnya(g(1))\nnya(1 |=| g)\n"},
		{name: "a test may call an unknown value",
			wsk:  "fn testA(g Dynamic) {\n  g(1)\n}\n",
			meow: "meow test_a(g mystery) {\n  g(1)\n}\n"},
		{name: "a lambda marked as having effects may call an unknown value",
			wsk:  "effect fn apply(h effect fn(Int) Int, x Int) Int { h(x) }\neffect fn f(g Dynamic, x Int) Int {\n  apply(effect fn(y Int) { g(y) }, x)\n}\n",
			meow: "pounce meow apply(h pounce paw(int) int, x int) int { h(x) }\npounce meow f(g mystery, x int) int {\n  apply(pounce paw(y int) { g(y) }, x)\n}\n"},
		{name: "a pure function may read a dynamic value with a decoder",
			wsk:  "fn f(v Dynamic) Result[Int, String] {\n  decode(asInt, v)\n}\n",
			meow: "meow f(v mystery) landing[int, string] {\n  taste(taste_int, v)\n}\n"},
	})
}

// A value of no known type, or an effect builtin, may not be bound, returned or
// stored where a pure function type is declared either: it would be called as
// a pure function afterwards.
func TestStrictModeRefusesAnUnknownValueWhereAPureFunctionIsDeclared(t *testing.T) {
	const noType = "has no known type, so it cannot be shown to be a pure function of type "
	runStrictCases(t, []strictCase{
		{name: "an untyped value bound to a pure function type",
			wsk:      "fn run(g Dynamic) Int {\n  f fn(Int) Int := g\n  f(1)\n}\n",
			meow:     "meow run(g mystery) int {\n  nyan f paw(int) int = g\n  f(1)\n}\n",
			wantWsk:  "the binding f: g " + noType + "fn(Int) Int; give it a type, for instance by reading it with decode, or declare the binding as effect fn(Int) Int",
			wantMeow: "the binding f: g " + noType + "paw(int) int; give it a type, for instance by reading it with taste, or declare the binding as pounce paw(int) int"},
		{name: "an untyped value bound to a function type with effects",
			wsk:  "effect fn run(g Dynamic) Int {\n  f effect fn(Int) Int := g\n  f(1)\n}\n",
			meow: "pounce meow run(g mystery) int {\n  nyan f pounce paw(int) int = g\n  f(1)\n}\n"},
		{name: "an effect builtin bound to a pure function type",
			wsk:      "fn run() Unit {\n  f fn(String) Unit := print\n  f(\"a\")\n}\n",
			meow:     "meow run() unit {\n  nyan f paw(string) unit = nya\n  f(\"a\")\n}\n",
			wantWsk:  "the binding f: expected fn(String) Unit but got print, which has side effects",
			wantMeow: "the binding f: expected paw(string) unit but got nya, which has side effects"},
		{name: "a known pure function and a lambda bound to a pure function type",
			wsk:  "fn double(x Int) Int { x * 2 }\nfn run() Int {\n  f fn(Int) Int := double\n  g fn(Int) Int := fn(x Int) { x + 1 }\n  f(1) + g(1)\n}\n",
			meow: "meow double(x int) int { x * 2 }\nmeow run() int {\n  nyan f paw(int) int = double\n  nyan g paw(int) int = paw(x int) { x + 1 }\n  f(1) + g(1)\n}\n"},
		{name: "an untyped value returned as a pure function type",
			wsk:      "fn pick(g Dynamic) fn(Int) Int { g }\n",
			meow:     "meow pick(g mystery) paw(int) int { g }\n",
			wantWsk:  "the result of pick: g " + noType + "fn(Int) Int; give it a type, for instance by reading it with decode, or declare the result as effect fn(Int) Int",
			wantMeow: "the result of pick: g " + noType + "paw(int) int; give it a type, for instance by reading it with taste, or declare the result as pounce paw(int) int"},
		{name: "an untyped value in a branch returned as a pure function type",
			wsk:      "fn pick(g Dynamic, c Bool) fn(Int) Int {\n  if c { g } else { fn(x Int) { x } }\n}\n",
			meow:     "meow pick(g mystery, c bool) paw(int) int {\n  sniff (c) { g } scratch { paw(x int) { x } }\n}\n",
			wantWsk:  "the result of pick: g " + noType,
			wantMeow: "the result of pick: g " + noType},
		{name: "an untyped value returned as a function type with effects",
			wsk:  "effect fn pick(g Dynamic) effect fn(Int) Int { g }\n",
			meow: "pounce meow pick(g mystery) pounce paw(int) int { g }\n"},
		{name: "a known pure function returned as a pure function type",
			wsk:  "fn double(x Int) Int { x * 2 }\nfn pick() fn(Int) Int { double }\nfn lam() fn(Int) Int { fn(x Int) { x + 1 } }\n",
			meow: "meow double(x int) int { x * 2 }\nmeow pick() paw(int) int { double }\nmeow lam() paw(int) int { paw(x int) { x + 1 } }\n"},
		{name: "an untyped value stored in a field of a pure function type",
			wsk:      "type Box struct { f fn(Int) Int }\nfn mk(g Dynamic) Box { Box(g) }\n",
			meow:     "kitty Box { f: paw(int) int }\nmeow mk(g mystery) Box { Box(g) }\n",
			wantWsk:  "field f of Box: g " + noType + "fn(Int) Int; give it a type, for instance by reading it with decode, or declare the field as effect fn(Int) Int",
			wantMeow: "field f of Box: g " + noType + "paw(int) int; give it a type, for instance by reading it with taste, or declare the field as pounce paw(int) int"},
		{name: "an untyped value stored in a variant of a pure function type",
			wsk:      "type Op struct {\n  Run(f fn(Int) Int)\n  Stop\n}\nfn mk(g Dynamic) Op { Run(g) }\n",
			meow:     "kitty Op { Run(f: paw(int) int), Stop }\nmeow mk(g mystery) Op { Run(g) }\n",
			wantWsk:  "field f of Run: g " + noType,
			wantMeow: "field f of Run: g " + noType},
		{name: "an untyped value stored in a field of a function type with effects",
			wsk:  "type Box struct { f effect fn(Int) Int }\nfn mk(g Dynamic) Box { Box(g) }\n",
			meow: "kitty Box { f: pounce paw(int) int }\nmeow mk(g mystery) Box { Box(g) }\n"},
		{name: "an untyped value put in a field by an update",
			wsk:      "type Box struct { f fn(Int) Int }\nfn set(b Box, g Dynamic) Box { { b | f: g } }\n",
			meow:     "kitty Box { f: paw(int) int }\nmeow set(b Box, g mystery) Box { { b | f: g } }\n",
			wantWsk:  "field f of Box: g " + noType,
			wantMeow: "field f of Box: g " + noType},
		{name: "a known pure function stored in a field",
			wsk:  "type Box struct { f fn(Int) Int }\nfn double(x Int) Int { x * 2 }\nfn mk() Box { Box(double) }\nfn lam() Box { Box(fn(x Int) { x }) }\n",
			meow: "kitty Box { f: paw(int) int }\nmeow double(x int) int { x * 2 }\nmeow mk() Box { Box(double) }\nmeow lam() Box { Box(paw(x int) { x }) }\n"},
		{name: "an untyped value in a list of pure functions",
			wsk:      "fn mk(g Dynamic) List[fn(Int) Int] {\n  fs List[fn(Int) Int] := [g]\n  fs\n}\n",
			meow:     "meow mk(g mystery) litter[paw(int) int] {\n  nyan fs litter[paw(int) int] = [g]\n  fs\n}\n",
			wantWsk:  "the binding fs: g " + noType,
			wantMeow: "the binding fs: g " + noType},
	})
}

// A value of no known type is refused where the type holds a pure function
// anywhere inside it, not only where it is one.
func TestStrictModeRefusesAnUnknownValueWhereAPureFunctionIsHeld(t *testing.T) {
	const noType = "has no known type, so it cannot be shown to hold only pure functions of type "
	runStrictCases(t, []strictCase{
		{name: "an untyped value bound as a list of pure functions",
			wsk:      "fn run(g Dynamic) Int {\n  xs List[fn(Int) Int] := g\n  len(xs)\n}\n",
			meow:     "meow run(g mystery) int {\n  nyan xs litter[paw(int) int] = g\n  len(xs)\n}\n",
			wantWsk:  "the binding xs: g " + noType + "List[fn(Int) Int]; give it a type, for instance by reading it with decode",
			wantMeow: "the binding xs: g " + noType + "list[paw(int) int]; give it a type, for instance by reading it with taste"},
		{name: "an untyped value passed as an Option of a pure function",
			wsk:      "fn use(o Option[fn(Int) Int]) Int { 1 }\nfn run(g Dynamic) Int { use(g) }\n",
			meow:     "meow use(o hunt[paw(int) int]) int { 1 }\nmeow run(g mystery) int { use(g) }\n",
			wantWsk:  "Argument 1: g " + noType + "Option[fn(Int) Int]",
			wantMeow: "Argument 1: g " + noType + "hunt[paw(int) int]"},
		{name: "an untyped value returned as a tuple holding a pure function",
			wsk:      "fn pick(g Dynamic) (Int, fn(Int) Int) { g }\n",
			meow:     "meow pick(g mystery) (int, paw(int) int) { g }\n",
			wantWsk:  "the result of pick: g " + noType + "(Int, fn(Int) Int)",
			wantMeow: "the result of pick: g " + noType + "(int, paw(int) int)"},
		{name: "an untyped value stored in a field of a struct holding a pure function",
			wsk:      "type Inner struct { f fn(Int) Int }\ntype Outer struct { inner Inner }\nfn mk(g Dynamic) Outer { Outer(g) }\n",
			meow:     "kitty Inner { f: paw(int) int }\nkitty Outer { inner: Inner }\nmeow mk(g mystery) Outer { Outer(g) }\n",
			wantWsk:  "field inner of Outer: g " + noType + "Inner",
			wantMeow: "field inner of Outer: g " + noType + "Inner"},
		{name: "an untyped value returned as a function that returns a pure function",
			wsk:      "fn pick(g Dynamic) fn(Int) fn(Int) Int { g }\n",
			meow:     "meow pick(g mystery) paw(int) paw(int) int { g }\n",
			wantWsk:  "the result of pick: g has no known type",
			wantMeow: "the result of pick: g has no known type"},
		{name: "an untyped value bound as a list of ints",
			wsk:  "fn run(g Dynamic) Int {\n  xs List[Int] := g\n  len(xs)\n}\n",
			meow: "meow run(g mystery) int {\n  nyan xs litter[int] = g\n  len(xs)\n}\n"},
		{name: "an untyped value bound as a list of functions with effects",
			wsk:  "effect fn run(g Dynamic) Int {\n  xs List[effect fn(Int) Int] := g\n  len(xs)\n}\n",
			meow: "pounce meow run(g mystery) int {\n  nyan xs litter[pounce paw(int) int] = g\n  len(xs)\n}\n"},
		{name: "an untyped value stored in a struct with no function inside",
			wsk:  "type Inner struct { n Int }\ntype Outer struct { inner Inner }\nfn mk(g Dynamic) Outer { Outer(g) }\n",
			meow: "kitty Inner { n: int }\nkitty Outer { inner: Inner }\nmeow mk(g mystery) Outer { Outer(g) }\n"},
	})
}

// An effect builtin handed as a value to a parameter of a pure function type
// has no function type to compare, so only strict mode refuses it.
func TestStrictModeRefusesAnEffectBuiltinAsAPureFunctionValue(t *testing.T) {
	runStrictCases(t, []strictCase{
		{name: "print as a value for a pure function type",
			wsk:      "fn run(f fn(Int) Unit, x Int) Unit { f(x) }\neffect fn main() {\n  run(print, 1)\n}\n",
			meow:     "meow run(f paw(int) unit, x int) unit { f(x) }\npounce meow main() {\n  run(nya, 1)\n}\n",
			wantWsk:  "Argument 1: expected fn(Int) Unit but got print, which has side effects",
			wantMeow: "Argument 1: expected paw(int) unit but got nya, which has side effects"},
		{name: "an untyped value piped into a pure function type",
			wsk:      "fn run(f fn(Int) Unit) Unit { f(1) }\neffect fn main(g Dynamic) {\n  g |> run\n}\n",
			meow:     "meow run(f paw(int) unit) unit { f(1) }\npounce meow main(g mystery) {\n  g |=| run\n}\n",
			wantWsk:  "Argument 1: g has no known type, so it cannot be shown to be a pure function of type fn(Int) Unit",
			wantMeow: "Argument 1: g has no known type, so it cannot be shown to be a pure function of type paw(int) unit"},
		{name: "an untyped value inside an if, for a pure function type",
			wsk:      "fn run(f fn(Int) Unit) Unit { f(1) }\neffect fn main(g Dynamic, c Bool) {\n  run(if c { g } else { g })\n}\n",
			meow:     "meow run(f paw(int) unit) unit { f(1) }\npounce meow main(g mystery, c bool) {\n  run(sniff (c) { g } scratch { g })\n}\n",
			wantWsk:  "Argument 1: the value has no known type, so it cannot be shown to be a pure function",
			wantMeow: "Argument 1: the value has no known type, so it cannot be shown to be a pure function"},
		{name: "print as a value for a function type with effects",
			wsk:  "effect fn run(f effect fn(Int) Unit, x Int) Unit { f(x) }\neffect fn main() {\n  run(print, 1)\n}\n",
			meow: "pounce meow run(f pounce paw(int) unit, x int) unit { f(x) }\npounce meow main() {\n  run(nya, 1)\n}\n"},
	})
}

func TestStrictModeRefusesAMethodOfAGoValue(t *testing.T) {
	runStrictCases(t, []strictCase{
		{name: "a pure function calls a method of a Go value",
			gp:       callGo,
			wsk:      "import go \"strings\"\nfn f(b strings.Builder) strings.Builder {\n  b.grow(1)\n}\n",
			meow:     "nab go \"strings\"\nmeow f(b strings.Builder) strings.Builder {\n  b.grow(1)\n}\n",
			wantWsk:  "function f is pure, so it cannot call b.grow, a method of a Go value, which cannot be shown to have no side effects; declare it as effect fn",
			wantMeow: "function f is pure, so it cannot call b.grow, a method of a Go value, which cannot be shown to have no side effects; declare it as pounce meow"},
		{name: "a pipe into a method of a Go value",
			gp:       callGo,
			wsk:      "import go \"strings\"\nfn f(b strings.Builder) strings.Builder {\n  1 |> b.grow\n}\n",
			meow:     "nab go \"strings\"\nmeow f(b strings.Builder) strings.Builder {\n  1 |=| b.grow\n}\n",
			wantWsk:  "cannot call b.grow, a method of a Go value",
			wantMeow: "cannot call b.grow, a method of a Go value"},
		{name: "a method of a Go value bound to a name and called",
			gp:       callGo,
			wsk:      "import go \"strings\"\nfn f(b strings.Builder) strings.Builder {\n  m := b.grow\n  m(1)\n}\n",
			meow:     "nab go \"strings\"\nmeow f(b strings.Builder) strings.Builder {\n  nyan m = b.grow\n  m(1)\n}\n",
			wantWsk:  "function f is pure, so it cannot call m, which has side effects",
			wantMeow: "function f is pure, so it cannot call m, which has side effects"},
		{name: "an effect function calls a method of a Go value",
			gp:   callGo,
			wsk:  "import go \"strings\"\neffect fn f(b strings.Builder) strings.Builder {\n  b.grow(1)\n}\n",
			meow: "nab go \"strings\"\npounce meow f(b strings.Builder) strings.Builder {\n  b.grow(1)\n}\n"},
	})
}

// strictErrsWithin is strictErrs that fails the test when it does not answer
// in time: a recursive generic type must not make the check loop.
func strictErrsWithin(t *testing.T, d *dialect.Dialect, src string) string {
	t.Helper()
	done := make(chan string, 1)
	go func() { done <- strictErrs(t, d, src, true, nil) }()
	select {
	case got := <-done:
		return got
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: the strict check did not finish in 5s", d.Name)
		return ""
	}
}

// A generic type that instantiates itself with ever larger arguments is looked
// into once, so the check ends; a pure function given as a type argument is
// still found.
func TestStrictModeTerminatesOnAnExpandingGenericType(t *testing.T) {
	const holds = "cannot be shown to hold only pure functions of type "
	for _, tc := range []struct {
		name, wsk, meow, want string
	}{
		{"an expanding type",
			"type Nest[T] struct { next List[Nest[List[T]]] }\nfn f(g Dynamic) Int {\n  x Nest[Int] := g\n  0\n}\n",
			"kitty Nest[T] { next: litter[Nest[litter[T]]] }\nmeow f(g mystery) int {\n  nyan x Nest[int] = g\n  0\n}\n",
			""},
		{"an expanding type holding a function argument",
			"type Nest[T] struct { next List[Nest[List[T]]] }\nfn f(g Dynamic) Int {\n  x Nest[fn(Int) Int] := g\n  0\n}\n",
			"kitty Nest[T] { next: litter[Nest[litter[T]]] }\nmeow f(g mystery) int {\n  nyan x Nest[paw(int) int] = g\n  0\n}\n",
			holds},
		{"a generic field given a pure function",
			"type Box[T] struct { v T }\nfn f(g Dynamic) Int {\n  x Box[fn(Int) Int] := g\n  0\n}\n",
			"kitty Box[T] { v: T }\nmeow f(g mystery) int {\n  nyan x Box[paw(int) int] = g\n  0\n}\n",
			holds},
		{"a generic field given an int",
			"type Box[T] struct { v T }\nfn f(g Dynamic) Int {\n  x Box[Int] := g\n  0\n}\n",
			"kitty Box[T] { v: T }\nmeow f(g mystery) int {\n  nyan x Box[int] = g\n  0\n}\n",
			""},
	} {
		for _, d := range []struct {
			d   *dialect.Dialect
			src string
		}{{dialect.Whisker, tc.wsk}, {dialect.Meow, tc.meow}} {
			t.Run(tc.name+"/"+d.d.Name, func(t *testing.T) {
				got := strictErrsWithin(t, d.d, d.src)
				switch {
				case tc.want == "" && got != "":
					t.Errorf("unexpected errors:\n%s", got)
				case tc.want != "" && !strings.Contains(got, tc.want):
					t.Errorf("errors = %q, want one containing %q", got, tc.want)
				}
			})
		}
	}
}

// A value whose type is only partly unknown is refused where the type holds a
// pure function at the unknown place.
func TestStrictModeRefusesAPartlyUnknownValueWhereAPureFunctionIsHeld(t *testing.T) {
	const partly = "holds values of no known type, so it cannot be shown to hold only pure functions of type "
	runStrictCases(t, []strictCase{
		{name: "a list of unknowns bound as a list of pure functions",
			wsk:      "fn run(xs List[Dynamic]) Int {\n  ys List[fn(Int) Int] := xs\n  0\n}\n",
			meow:     "meow run(xs litter[mystery]) int {\n  nyan ys litter[paw(int) int] = xs\n  0\n}\n",
			wantWsk:  "the binding ys: xs " + partly + "List[fn(Int) Int]; give it a type, for instance by reading it with decode",
			wantMeow: "the binding ys: xs " + partly + "list[paw(int) int]; give it a type, for instance by reading it with taste"},
		{name: "a list of unknowns passed as a list of pure functions",
			wsk:      "fn use(fs List[fn(Int) Int]) Int { 1 }\nfn run(xs List[Dynamic]) Int { use(xs) }\n",
			meow:     "meow use(fs litter[paw(int) int]) int { 1 }\nmeow run(xs litter[mystery]) int { use(xs) }\n",
			wantWsk:  "Argument 1: xs " + partly + "List[fn(Int) Int]",
			wantMeow: "Argument 1: xs " + partly + "list[paw(int) int]"},
		{name: "a tuple with an unknown member returned as a tuple holding a pure function",
			wsk:      "fn pick(g Dynamic) (Int, fn(Int) Int) { (0, g) }\n",
			meow:     "meow pick(g mystery) (int, paw(int) int) { (0, g) }\n",
			wantWsk:  "the result of pick: (0, g) " + partly + "(Int, fn(Int) Int)",
			wantMeow: "the result of pick: (0, g) " + partly + "(int, paw(int) int)"},
		{name: "a list of unknowns bound as a list of ints",
			wsk:  "fn run(xs List[Dynamic]) Int {\n  ys List[Int] := xs\n  0\n}\n",
			meow: "meow run(xs litter[mystery]) int {\n  nyan ys litter[int] = xs\n  0\n}\n"},
		{name: "a list of unknowns bound as a list of unknowns",
			wsk:  "fn run(xs List[Dynamic]) Int {\n  ys List[Dynamic] := xs\n  0\n}\n",
			meow: "meow run(xs litter[mystery]) int {\n  nyan ys litter[mystery] = xs\n  0\n}\n"},
		{name: "a function giving back an unknown, bound as one giving back a pure function",
			wsk:      "fn run(h fn(Int) Dynamic) Int {\n  k fn(Int) fn(Int) Int := h\n  0\n}\n",
			meow:     "meow run(h paw(int) mystery) int {\n  nyan k paw(int) paw(int) int = h\n  0\n}\n",
			wantWsk:  "the binding k: h gives back a value of no known type, so it cannot be shown to be a pure function of type fn(Int) fn(Int) Int",
			wantMeow: "the binding k: h gives back a value of no known type, so it cannot be shown to be a pure function of type paw(int) paw(int) int"},
		{name: "a function taking an unknown, bound as one taking a pure function",
			wsk:  "fn run(h fn(Dynamic) Int) Int {\n  k fn(fn(Int) Int) Int := h\n  0\n}\n",
			meow: "meow run(h paw(mystery) int) int {\n  nyan k paw(paw(int) int) int = h\n  0\n}\n"},
		{name: "a lambda without annotations passed as a pure function",
			wsk:  "fn run(xs List[Int]) List[Int] { map(xs, fn(x) { x + 1 }) }\n",
			meow: "meow run(xs litter[int]) litter[int] { lick(xs, paw(x) { x + 1 }) }\n"},
		{name: "a list of unknowns bound as a list of functions with effects",
			wsk:  "effect fn run(xs List[Dynamic]) Int {\n  ys List[effect fn(Int) Int] := xs\n  0\n}\n",
			meow: "pounce meow run(xs litter[mystery]) int {\n  nyan ys litter[pounce paw(int) int] = xs\n  0\n}\n"},
	})
}
