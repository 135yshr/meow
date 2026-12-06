package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

// effectErrs checks src in the dialect and answers the errors, one to a line.
func effectErrs(t *testing.T, d *dialect.Dialect, src string) string {
	t.Helper()
	var errs []*checker.TypeError
	if d == dialect.Whisker {
		prog, perrs := whisker.Parse(src, "t.wsk")
		if len(perrs) > 0 {
			t.Fatalf("parse: %v\n%s", perrs, src)
		}
		_, errs = checker.NewWithDialect(d).Check(prog)
	} else {
		prog, perrs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
		if len(perrs) > 0 {
			t.Fatalf("parse: %v\n%s", perrs, src)
		}
		_, errs = checker.New().Check(prog)
	}
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error() + "\n")
	}
	return b.String()
}

type effectCase struct {
	name string
	wsk  string
	meow string
	// want is what the errors must contain; "" means there must be none.
	wantWsk, wantMeow string
}

func runEffectCases(t *testing.T, cases []effectCase) {
	t.Helper()
	for _, tc := range cases {
		for _, d := range []struct {
			d    *dialect.Dialect
			src  string
			want string
		}{{dialect.Whisker, tc.wsk, tc.wantWsk}, {dialect.Meow, tc.meow, tc.wantMeow}} {
			t.Run(tc.name+"/"+d.d.Name, func(t *testing.T) {
				got := effectErrs(t, d.d, d.src)
				if d.want == "" {
					if got != "" {
						t.Errorf("unexpected errors:\n%s", got)
					}
					return
				}
				if !strings.Contains(got, d.want) {
					t.Errorf("errors = %q, want one containing %q", got, d.want)
				}
			})
		}
	}
}

func TestStrictEffectsCalls(t *testing.T) {
	runEffectCases(t, []effectCase{
		{name: "a pure function cannot print",
			wsk:      "fn f(x Int) Int {\n  print(x)\n  return x\n}\n",
			meow:     "meow f(x int) int {\n  nya(x)\n  bring x\n}\n",
			wantWsk:  "function f is pure, so it cannot call print, which has side effects; declare it as effect fn",
			wantMeow: "function f is pure, so it cannot call nya, which has side effects; declare it as pounce meow"},
		{name: "an effect function can print",
			wsk:  "effect fn f(x Int) Int {\n  print(x)\n  return x\n}\n",
			meow: "pounce meow f(x int) int {\n  nya(x)\n  bring x\n}\n"},
		{name: "the top level can print",
			wsk:  "print(1)\nexit(0)\n",
			meow: "nya(1)\nscram(0)\n"},
		{name: "exit is an effect",
			wsk:      "fn f() {\n  exit(1)\n}\n",
			meow:     "meow f() {\n  scram(1)\n}\n",
			wantWsk:  "cannot call exit",
			wantMeow: "cannot call scram"},
		{name: "an assertion is an effect",
			wsk:      "fn f(x Int) {\n  assert(x > 0)\n}\n",
			meow:     "meow f(x int) {\n  judge(x > 0)\n}\n",
			wantWsk:  "cannot call assert",
			wantMeow: "cannot call judge"},
		{name: "a test is an effect without the marker",
			wsk:  "fn testA() {\n  assert(1 == 1)\n  print(1)\n}\nfn exampleB() {\n  print(1)\n}\n",
			meow: "meow test_a() {\n  judge(1 == 1)\n  nya(1)\n}\nmeow catwalk_b() {\n  nya(1)\n}\n"},
		{name: "Err makes a value and is pure",
			wsk:  "fn f(x Int) Result[Int, String] {\n  return Err(\"no\")\n}\n",
			meow: "meow f(x int) landing[int, string] {\n  bring tumbled(\"no\")\n}\n"},
		{name: "a pure function cannot call an effect function",
			wsk:      "effect fn show(x Int) {\n  print(x)\n}\nfn f(x Int) {\n  show(x)\n}\n",
			meow:     "pounce meow show(x int) {\n  nya(x)\n}\nmeow f(x int) {\n  show(x)\n}\n",
			wantWsk:  "function f is pure, so it cannot call show, which has side effects",
			wantMeow: "function f is pure, so it cannot call show, which has side effects"},
		{name: "an effect function can call one",
			wsk:  "effect fn show(x Int) {\n  print(x)\n}\neffect fn f(x Int) {\n  show(x)\n}\nshow(1)\n",
			meow: "pounce meow show(x int) {\n  nya(x)\n}\npounce meow f(x int) {\n  show(x)\n}\nshow(1)\n"},
		{name: "a pure function can call a pure one",
			wsk:  "fn double(x Int) Int { return x * 2 }\nfn f(x Int) Int { return double(x) + len([1]) }\n",
			meow: "meow double(x int) int { bring x * 2 }\nmeow f(x int) int { bring double(x) + len([1]) }\n"},
		{name: "a pipe into an effect builtin is a call",
			wsk:      "fn f(x Int) {\n  x |> print\n}\n",
			meow:     "meow f(x int) {\n  x |=| nya\n}\n",
			wantWsk:  "cannot call print",
			wantMeow: "cannot call nya"},
		{name: "a pure method cannot print",
			wsk:      "type T struct { n Int }\nfn (t T) show() {\n  print(t.n)\n}\n",
			meow:     "kitty T { n: int }\ngroom T {\n  meow show() {\n    nya(self.n)\n  }\n}\n",
			wantWsk:  "method show is pure, so it cannot call print",
			wantMeow: "method show is pure, so it cannot call nya"},
		{name: "an effect method can print",
			wsk:  "type T struct { n Int }\neffect fn (t T) show() {\n  print(t.n)\n}\n",
			meow: "kitty T { n: int }\ngroom T {\n  pounce meow show() {\n    nya(self.n)\n  }\n}\n"},
		{name: "a pure function cannot call an effect method",
			wsk:      "type T struct { n Int }\neffect fn (t T) show() {\n  print(t.n)\n}\nfn f(t T) {\n  t.show()\n}\n",
			meow:     "kitty T { n: int }\ngroom T {\n  pounce meow show() {\n    nya(self.n)\n  }\n}\nmeow f(t T) {\n  t.show()\n}\n",
			wantWsk:  "cannot call T.show",
			wantMeow: "cannot call T.show"},
		{name: "a pure method can call a pure method",
			wsk:  "type T struct { n Int }\nfn (t T) get() Int { return t.n }\nfn (t T) twice() Int { return t.get() * 2 }\n",
			meow: "kitty T { n: int }\ngroom T {\n  meow get() int { bring self.n }\n  meow twice() int { bring self.get() * 2 }\n}\n"},
	})
}

func TestStrictEffectsPackages(t *testing.T) {
	runEffectCases(t, []effectCase{
		{name: "a pure function cannot use a Go package",
			wsk:      "import go \"strings\"\nfn f(s String) String {\n  return strings.toUpper(s)\n}\n",
			meow:     "nab go \"strings\"\nmeow f(s string) string {\n  bring strings.ToUpper(s)\n}\n",
			wantWsk:  "cannot call strings.toUpper",
			wantMeow: "cannot call strings.ToUpper"},
		{name: "an effect function can use a Go package",
			wsk:  "import go \"strings\"\neffect fn f(s String) String {\n  return strings.toUpper(s)\n}\n",
			meow: "nab go \"strings\"\npounce meow f(s string) string {\n  bring strings.ToUpper(s)\n}\n"},
		{name: "a pure function cannot use meow's I/O packages",
			meow:     "nab \"file\"\nmeow f(p string) {\n  file.snoop(p)\n}\n",
			wantMeow: "cannot call file.snoop"},
		{name: "json is pure",
			meow: "nab \"json\"\nmeow f(s string) {\n  json.parse(s)\n}\n"},
	})
}

func TestStrictEffectsFunctionValues(t *testing.T) {
	runEffectCases(t, []effectCase{
		{name: "naming an effect function in a pure body is allowed",
			wsk:  "effect fn show(x Int) {\n  print(x)\n}\nfn pick() effect fn(Int) {\n  return show\n}\n",
			meow: "pounce meow show(x int) {\n  nya(x)\n}\nmeow pick() pounce paw(int) {\n  bring show\n}\n"},
		{name: "an effect function is not a pure argument",
			wsk:      "effect fn show(x Int) {\n  print(x)\n}\nfn twice(f fn(Int), x Int) {\n  f(x)\n}\ntwice(show, 1)\n",
			meow:     "pounce meow show(x int) {\n  nya(x)\n}\nmeow twice(f paw(int), x int) {\n  f(x)\n}\ntwice(show, 1)\n",
			wantWsk:  "Argument 1: expected fn(Int) but got effect fn(Int)",
			wantMeow: "Argument 1: expected paw(int) but got pounce paw(int)"},
		{name: "an effect function fits an effect parameter",
			wsk:  "effect fn show(x Int) {\n  print(x)\n}\neffect fn twice(f effect fn(Int), x Int) {\n  f(x)\n  f(x)\n}\ntwice(show, 1)\n",
			meow: "pounce meow show(x int) {\n  nya(x)\n}\npounce meow twice(f pounce paw(int), x int) {\n  f(x)\n  f(x)\n}\ntwice(show, 1)\n"},
		{name: "a pure function fits an effect parameter",
			wsk:  "fn inc(x Int) Int { return x + 1 }\neffect fn run(f effect fn(Int) Int, x Int) {\n  print(f(x))\n}\nrun(inc, 1)\n",
			meow: "meow inc(x int) int { bring x + 1 }\npounce meow run(f pounce paw(int) int, x int) {\n  nya(f(x))\n}\nrun(inc, 1)\n"},
		{name: "a pure function cannot call an effect parameter",
			wsk:      "fn run(f effect fn(Int), x Int) {\n  f(x)\n}\n",
			meow:     "meow run(f pounce paw(int), x int) {\n  f(x)\n}\n",
			wantWsk:  "cannot call f, which has side effects",
			wantMeow: "cannot call f, which has side effects"},
		{name: "an effect function is not a pure binding",
			wsk:      "effect fn show(x Int) {\n  print(x)\n}\nf fn(Int) := show\n",
			meow:     "pounce meow show(x int) {\n  nya(x)\n}\nnyan f paw(int) = show\n",
			wantWsk:  "declared as fn(Int)",
			wantMeow: "declared as"},
		{name: "an effect function is not a pure result",
			wsk:      "effect fn show(x Int) {\n  print(x)\n}\nfn pick() fn(Int) {\n  return show\n}\n",
			meow:     "pounce meow show(x int) {\n  nya(x)\n}\nmeow pick() paw(int) {\n  bring show\n}\n",
			wantWsk:  "side effects",
			wantMeow: "side effects"},
		{name: "an effect function is not a pure struct field",
			wsk:      "effect fn show(x Int) {\n  print(x)\n}\ntype H struct { f fn(Int) }\nh := H(show)\n",
			meow:     "pounce meow show(x int) {\n  nya(x)\n}\nkitty H { f: paw(int) }\nnyan h = H(show)\n",
			wantWsk:  "side effects",
			wantMeow: "side effects"},
		{name: "an effect function can be mapped in an effect context",
			wsk:  "effect fn show(x Int) Int {\n  print(x)\n  return x\n}\nprint(map([1], show))\neffect fn f() {\n  print(map([1], show))\n}\n",
			meow: "pounce meow show(x int) int {\n  nya(x)\n  bring x\n}\nnya(lick([1], show))\npounce meow f() {\n  nya(lick([1], show))\n}\n"},
		{name: "mapping an effect function is an effect",
			wsk:      "effect fn show(x Int) Int {\n  print(x)\n  return x\n}\nfn f() List {\n  return map([1], show)\n}\n",
			meow:     "pounce meow show(x int) int {\n  nya(x)\n  bring x\n}\nmeow f() litter {\n  bring lick([1], show)\n}\n",
			wantWsk:  "function f is pure, so it cannot call map with a function that has side effects",
			wantMeow: "function f is pure, so it cannot call lick with a function that has side effects"},
		{name: "mapping an effect builtin is an effect",
			wsk:      "fn f() {\n  map([1], print)\n}\n",
			meow:     "meow f() {\n  lick([1], nya)\n}\n",
			wantWsk:  "cannot call map with a function that has side effects",
			wantMeow: "cannot call lick with a function that has side effects"},
		{name: "each takes effects",
			wsk:  "effect fn show(x Int) {\n  print(x)\n}\neach([1], show)\neach([1], fn(x Int) { print(x) })\n",
			meow: "pounce meow show(x int) {\n  nya(x)\n}\nprowl([1], show)\nprowl([1], paw(x int) { nya(x) })\n"},
		{name: "filter and fold and flatMap take the effect of the callback",
			wsk:      "fn f() {\n  filter([1], fn(x Int) { print(x)\n true })\n}\nfn g() {\n  fold([1], 0, fn(a Int, x Int) { print(x)\n a })\n}\nfn h() {\n  flatMap([1], fn(x Int) { print(x)\n [x] })\n}\n",
			meow:     "meow f() {\n  picky([1], paw(x int) { nya(x)\n yarn })\n}\nmeow g() {\n  curl([1], 0, paw(a int, x int) { nya(x)\n a })\n}\nmeow h() {\n  knead([1], paw(x int) { nya(x)\n [x] })\n}\n",
			wantWsk:  "function h is pure, so it cannot call flatMap with a function that has side effects",
			wantMeow: "function h is pure, so it cannot call knead with a function that has side effects"},
		{name: "a lambda that maps an effect function is an effect lambda",
			wsk:      "fn f() {\n  g := fn(xs List) { map(xs, print) }\n  g([1])\n}\n",
			meow:     "meow f() {\n  nyan g = paw(xs litter) { lick(xs, nya) }\n  g([1])\n}\n",
			wantWsk:  "function f is pure, so it cannot call g, which has side effects",
			wantMeow: "function f is pure, so it cannot call g, which has side effects"},
		{name: "a pure lambda can be mapped",
			wsk:  "print(map([1], fn(x Int) { x * 2 }))\n",
			meow: "nya(lick([1], paw(x int) { x * 2 }))\n"},
		{name: "an unknown value may be called",
			// Nothing is known of f, so what it does cannot be judged: the
			// gradual escape hatch.
			wsk:  "fn run() {\n  g := fn(f) { f(1) }\n  g(print)\n}\n",
			meow: "meow run() {\n  nyan g = paw(f) { f(1) }\n  g(nya)\n}\n"},
	})
}

func TestStrictEffectsLambdas(t *testing.T) {
	runEffectCases(t, []effectCase{
		{name: "a lambda that prints is inferred to have effects",
			wsk:  "f := fn(x Int) { print(x) }\nf(1)\neach([1], f)\n",
			meow: "nyan f = paw(x int) { nya(x) }\nf(1)\nprowl([1], f)\n"},
		{name: "an inferred effect lambda cannot be called by a pure function",
			wsk:      "fn g() {\n  f := fn(x Int) { print(x) }\n  f(1)\n}\n",
			meow:     "meow g() {\n  nyan f = paw(x int) { nya(x) }\n  f(1)\n}\n",
			wantWsk:  "function g is pure, so it cannot call f, which has side effects",
			wantMeow: "function g is pure, so it cannot call f, which has side effects"},
		{name: "defining an effect lambda in a pure body is allowed",
			wsk:  "fn g() effect fn(Int) {\n  return fn(x Int) { print(x) }\n}\n",
			meow: "meow g() pounce paw(int) {\n  bring paw(x int) { nya(x) }\n}\n"},
		{name: "an inferred effect lambda can be mapped at the top level",
			wsk:  "print(map([1], fn(x Int) { print(x) }))\n",
			meow: "nya(lick([1], paw(x int) { nya(x) }))\n"},
		{name: "an inferred effect lambda cannot be mapped in a pure function",
			wsk:      "fn f() {\n  map([1], fn(x Int) { print(x) })\n}\n",
			meow:     "meow f() {\n  lick([1], paw(x int) { nya(x) })\n}\n",
			wantWsk:  "function f is pure, so it cannot call map with a function that has side effects",
			wantMeow: "function f is pure, so it cannot call lick with a function that has side effects"},
		{name: "an inferred effect lambda is not a pure parameter",
			wsk:      "fn twice(f fn(Int), x Int) {\n  f(x)\n}\ntwice(fn(x Int) { print(x) }, 1)\n",
			meow:     "meow twice(f paw(int), x int) {\n  f(x)\n}\ntwice(paw(x int) { nya(x) }, 1)\n",
			wantWsk:  "side effects",
			wantMeow: "side effects"},
		{name: "a marked lambda has effects",
			wsk:      "fn f() {\n  map([1], effect fn(x Int) { 1 })\n}\n",
			meow:     "meow f() {\n  lick([1], pounce paw(x int) { 1 })\n}\n",
			wantWsk:  "cannot call map with a function that has side effects",
			wantMeow: "cannot call lick with a function that has side effects"},
		{name: "a lambda that calls a pure function stays pure",
			wsk:  "fn d(x Int) Int { return x * 2 }\nf := fn(x Int) { d(x) }\nprint(map([1], f))\nfn g() Int { return f(2) }\n",
			meow: "meow d(x int) int { bring x * 2 }\nnyan f = paw(x int) { d(x) }\nnya(lick([1], f))\nmeow g() int { bring f(2) }\n"},
		{name: "a pure function may be given where an effect function is wanted",
			wsk:  "effect fn run(f effect fn(Int) Int) {\n  print(f(1))\n}\nrun(fn(x Int) { x })\n",
			meow: "pounce meow run(f pounce paw(int) int) {\n  nya(f(1))\n}\nrun(paw(x int) { x })\n"},
		{name: "an arm is part of the function around it",
			wsk:      "fn f(s String) Result[Int, String] {\n  return Err(\"x\")\n}\nfn g(s String) Int {\n  return match f(s) {\n    Ok(v) => v,\n    Err(e) => { print(e)\n 0 }\n  }\n}\n",
			meow:     "meow f(s string) landing[int, string] {\n  bring tumbled(\"x\")\n}\nmeow g(s string) int {\n  bring peek(f(s)) {\n    landed(v) => v,\n    tumbled(e) => { nya(e)\n 0 }\n  }\n}\n",
			wantWsk:  "function g is pure, so it cannot call print",
			wantMeow: "function g is pure, so it cannot call nya"},
	})
}

func TestStrictEffectsInterfaces(t *testing.T) {
	runEffectCases(t, []effectCase{
		{name: "a pure method satisfies an effect signature",
			wsk:  "type Logger interface {\n  effect log(msg String)\n}\ntype T struct { n Int }\nfn (t T) log(msg String) {}\neffect fn use(l Logger) {\n  l.log(\"x\")\n}\nuse(T(1))\n",
			meow: "pose Logger {\n  pounce meow log(msg string)\n}\nkitty T { n: int }\ngroom T {\n  meow log(msg string) {}\n}\npounce meow use(l Logger) {\n  l.log(\"x\")\n}\nuse(T(1))\n"},
		{name: "an effect method does not satisfy a pure signature",
			wsk:      "type Namer interface {\n  name() String\n}\ntype T struct { n Int }\neffect fn (t T) name() String {\n  print(t.n)\n  return \"t\"\n}\neffect fn use(l Namer) {\n  print(l.name())\n}\nuse(T(1))\n",
			meow:     "pose Namer {\n  meow name() string\n}\nkitty T { n: int }\ngroom T {\n  pounce meow name() string {\n    nya(self.n)\n    bring \"t\"\n  }\n}\npounce meow use(l Namer) {\n  nya(l.name())\n}\nuse(T(1))\n",
			wantWsk:  "method name has side effects",
			wantMeow: "method name has side effects"},
		{name: "a pure function cannot call an effect signature",
			wsk:      "type Logger interface {\n  effect log(msg String)\n}\nfn use(l Logger) {\n  l.log(\"x\")\n}\n",
			meow:     "pose Logger {\n  pounce meow log(msg string)\n}\nmeow use(l Logger) {\n  l.log(\"x\")\n}\n",
			wantWsk:  "cannot call Logger.log",
			wantMeow: "cannot call Logger.log"},
	})
}

func TestStrictEffectsContracts(t *testing.T) {
	runEffectCases(t, []effectCase{
		{name: "a contract clause is pure even in an effect function",
			wsk:      "effect fn show(x Int) Bool {\n  return true\n}\neffect fn f(x Int) Int\n  requires show(x)\n{\n  return x\n}\n",
			meow:     "pounce meow show(x int) bool {\n  bring yarn\n}\npounce meow f(x int) int\n  beg show(x)\n{\n  bring x\n}\n",
			wantWsk:  "a contract clause must be pure, so it cannot call show",
			wantMeow: "a contract clause must be pure, so it cannot call show"},
	})
}

// A failure is a value, so a pure function may be declared to fail and may
// make one.
func TestAPureFunctionMayFailUnderStrictEffects(t *testing.T) {
	if got := effectErrs(t, dialect.Whisker, "fn f(x Int) Result[Int, String] {\n  if x < 0 { return Err(\"neg\") }\n  return Ok(x)\n}\n"); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}
