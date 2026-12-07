package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

// effectErrs checks meow source and answers the errors, one to a line.
func effectErrs(t *testing.T, src string) string {
	t.Helper()
	prog, perrs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
	if len(perrs) > 0 {
		t.Fatalf("parse: %v\n%s", perrs, src)
	}
	_, errs := checker.New().Check(prog)
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error() + "\n")
	}
	return b.String()
}

type effectCase struct {
	name string
	meow string
	// wantMeow is what the errors must contain; "" means there must be none.
	wantMeow string
}

func runEffectCases(t *testing.T, cases []effectCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name+"/meow", func(t *testing.T) {
			got := effectErrs(t, tc.meow)
			if tc.wantMeow == "" {
				if got != "" {
					t.Errorf("unexpected errors:\n%s", got)
				}
				return
			}
			if !strings.Contains(got, tc.wantMeow) {
				t.Errorf("errors = %q, want one containing %q", got, tc.wantMeow)
			}
		})
	}
}

func TestStrictEffectsCalls(t *testing.T) {
	runEffectCases(t, []effectCase{
		{name: "a pure function cannot print",
			meow:     "meow f(x int) int {\n  nya(x)\n  x\n}\n",
			wantMeow: "function f is pure, so it cannot call nya, which has side effects; declare it as pounce meow"},
		{name: "an effect function can print",
			meow: "pounce meow f(x int) int {\n  nya(x)\n  x\n}\n"},
		{name: "the top level can print",
			meow: "nya(1)\nscram(0)\n"},
		{name: "exit is an effect",
			meow:     "meow f() {\n  scram(1)\n}\n",
			wantMeow: "cannot call scram"},
		{name: "an assertion is an effect",
			meow:     "meow f(x int) {\n  judge(x > 0)\n}\n",
			wantMeow: "cannot call judge"},
		{name: "a test is an effect without the marker",
			meow: "meow test_a() {\n  judge(1 == 1)\n  nya(1)\n}\nmeow catwalk_b() {\n  nya(1)\n}\n"},
		{name: "Err makes a value and is pure",
			meow: "meow f(x int) landing[int, string] {\n  tumbled(\"no\")\n}\n"},
		{name: "a pure function cannot call an effect function",
			meow:     "pounce meow show(x int) {\n  nya(x)\n}\nmeow f(x int) {\n  show(x)\n}\n",
			wantMeow: "function f is pure, so it cannot call show, which has side effects"},
		{name: "an effect function can call one",
			meow: "pounce meow show(x int) {\n  nya(x)\n}\npounce meow f(x int) {\n  show(x)\n}\nshow(1)\n"},
		{name: "a pure function can call a pure one",
			meow: "meow double(x int) int { x * 2 }\nmeow f(x int) int { double(x) + len([1]) }\n"},
		{name: "a pipe into an effect builtin is a call",
			meow:     "meow f(x int) {\n  x |=| nya\n}\n",
			wantMeow: "cannot call nya"},
	})
}

func TestStrictEffectsPackages(t *testing.T) {
	runEffectCases(t, []effectCase{
		{name: "a pure function cannot use a Go package",
			meow:     "nab go \"strings\"\nmeow f(s string) string {\n  strings.ToUpper(s)\n}\n",
			wantMeow: "cannot call strings.ToUpper"},
		{name: "an effect function can use a Go package",
			meow: "nab go \"strings\"\npounce meow f(s string) string {\n  strings.ToUpper(s)\n}\n"},
		{name: "a pure function cannot use meow's own packages",
			meow:     "nab \"clock\"\nmeow f() {\n  clock.now()\n}\n",
			wantMeow: "cannot call clock.now"},
	})
}

func TestStrictEffectsFunctionValues(t *testing.T) {
	runEffectCases(t, []effectCase{
		{name: "naming an effect function in a pure body is allowed",
			meow: "pounce meow show(x int) {\n  nya(x)\n}\nmeow pick() pounce paw(int) {\n  show\n}\n"},
		{name: "an effect function is not a pure argument",
			meow:     "pounce meow show(x int) {\n  nya(x)\n}\nmeow twice(f paw(int), x int) {\n  f(x)\n}\ntwice(show, 1)\n",
			wantMeow: "Argument 1: expected paw(int) but got pounce paw(int)"},
		{name: "an effect function fits an effect parameter",
			meow: "pounce meow show(x int) {\n  nya(x)\n}\npounce meow twice(f pounce paw(int), x int) {\n  f(x)\n  f(x)\n}\ntwice(show, 1)\n"},
		{name: "a pure function fits an effect parameter",
			meow: "meow inc(x int) int { x + 1 }\npounce meow run(f pounce paw(int) int, x int) {\n  nya(f(x))\n}\nrun(inc, 1)\n"},
		{name: "a pure function cannot call an effect parameter",
			meow:     "meow run(f pounce paw(int), x int) {\n  f(x)\n}\n",
			wantMeow: "cannot call f, which has side effects"},
		{name: "an effect function is not a pure binding",
			meow:     "pounce meow show(x int) {\n  nya(x)\n}\nnyan f paw(int) = show\n",
			wantMeow: "declared as"},
		{name: "an effect function is not a pure result",
			meow:     "pounce meow show(x int) {\n  nya(x)\n}\nmeow pick() paw(int) {\n  show\n}\n",
			wantMeow: "side effects"},
		{name: "an effect function is not a pure struct field",
			meow:     "pounce meow show(x int) {\n  nya(x)\n}\nkitty H { f: paw(int) }\nnyan h = H(show)\n",
			wantMeow: "side effects"},
		{name: "an effect function can be mapped in an effect context",
			meow: "pounce meow show(x int) int {\n  nya(x)\n  x\n}\nnya(lick([1], show))\npounce meow f() {\n  nya(lick([1], show))\n}\n"},
		{name: "mapping an effect function is an effect",
			meow:     "pounce meow show(x int) int {\n  nya(x)\n  x\n}\nmeow f() litter {\n  lick([1], show)\n}\n",
			wantMeow: "function f is pure, so it cannot call lick with a function that has side effects"},
		{name: "mapping an effect builtin is an effect",
			meow:     "meow f() {\n  lick([1], nya)\n}\n",
			wantMeow: "cannot call lick with a function that has side effects"},
		{name: "each takes effects",
			meow: "pounce meow show(x int) {\n  nya(x)\n}\nprowl([1], show)\nprowl([1], paw(x int) { nya(x) })\n"},
		{name: "filter and fold and flatMap take the effect of the callback",
			meow:     "meow f() {\n  picky([1], paw(x int) { nya(x)\n yarn })\n}\nmeow g() {\n  curl([1], 0, paw(a int, x int) { nya(x)\n a })\n}\nmeow h() {\n  knead([1], paw(x int) { nya(x)\n [x] })\n}\n",
			wantMeow: "function h is pure, so it cannot call knead with a function that has side effects"},
		{name: "a lambda that maps an effect function is an effect lambda",
			meow:     "meow f() {\n  nyan g = paw(xs litter) { lick(xs, nya) }\n  g([1])\n}\n",
			wantMeow: "function f is pure, so it cannot call g, which has side effects"},
		{name: "decodeMap and decodeMap2 and decodeAndThen take the effect of the callback",
			meow:     "meow f() palate[int] {\n  taste_map(paw(x int) { nya(x)\n x }, taste_int)\n}\n",
			wantMeow: "function f is pure, so it cannot call taste_map with a function that has side effects"},
		{name: "decodeMap3 takes the effect of the callback",
			meow:     "meow f() palate[int] {\n  taste_map3(paw(a int, b int, c int) { nya(a)\n a }, taste_int, taste_int, taste_int)\n}\n",
			wantMeow: "function f is pure, so it cannot call taste_map3 with a function that has side effects"},
		{name: "decodeAndThen takes the effect of the callback",
			meow:     "meow f() palate[int] {\n  taste_then(paw(x int) { nya(x)\n taste_serve(x) }, taste_int)\n}\n",
			wantMeow: "function f is pure, so it cannot call taste_then with a function that has side effects"},
		{name: "a pure function may build and apply decoders",
			meow: "meow f(v mystery) landing[int, string] {\n  taste(sniff_out(\"a\", taste_int), v)\n}\n"},
		{name: "a pure lambda can be mapped",
			meow: "nya(lick([1], paw(x int) { x * 2 }))\n"},
		{name: "an unknown value may be called",
			// Nothing is known of f, so what it does cannot be judged: the
			// gradual escape hatch.
			meow: "meow run() {\n  nyan g = paw(f) { f(1) }\n  g(nya)\n}\n"},
	})
}

func TestStrictEffectsLambdas(t *testing.T) {
	runEffectCases(t, []effectCase{
		{name: "a lambda that prints is inferred to have effects",
			meow: "nyan f = paw(x int) { nya(x) }\nf(1)\nprowl([1], f)\n"},
		{name: "an inferred effect lambda cannot be called by a pure function",
			meow:     "meow g() {\n  nyan f = paw(x int) { nya(x) }\n  f(1)\n}\n",
			wantMeow: "function g is pure, so it cannot call f, which has side effects"},
		{name: "defining an effect lambda in a pure body is allowed",
			meow: "meow g() pounce paw(int) {\n  paw(x int) { nya(x) }\n}\n"},
		{name: "an inferred effect lambda can be mapped at the top level",
			meow: "nya(lick([1], paw(x int) { nya(x) }))\n"},
		{name: "an inferred effect lambda cannot be mapped in a pure function",
			meow:     "meow f() {\n  lick([1], paw(x int) { nya(x) })\n}\n",
			wantMeow: "function f is pure, so it cannot call lick with a function that has side effects"},
		{name: "an inferred effect lambda is not a pure parameter",
			meow:     "meow twice(f paw(int), x int) {\n  f(x)\n}\ntwice(paw(x int) { nya(x) }, 1)\n",
			wantMeow: "side effects"},
		{name: "a marked lambda has effects",
			meow:     "meow f() {\n  lick([1], pounce paw(x int) { 1 })\n}\n",
			wantMeow: "cannot call lick with a function that has side effects"},
		{name: "a lambda that calls a pure function stays pure",
			meow: "meow d(x int) int { x * 2 }\nnyan f = paw(x int) { d(x) }\nnya(lick([1], f))\nmeow g() int { f(2) }\n"},
		{name: "a pure function may be given where an effect function is wanted",
			meow: "pounce meow run(f pounce paw(int) int) {\n  nya(f(1))\n}\nrun(paw(x int) { x })\n"},
		{name: "an arm is part of the function around it",
			meow:     "meow f(s string) landing[int, string] {\n  tumbled(\"x\")\n}\nmeow g(s string) int {\n  peek(f(s)) {\n    landed(v) => v,\n    tumbled(e) => { nya(e)\n 0 }\n  }\n}\n",
			wantMeow: "function g is pure, so it cannot call nya"},
	})
}

func TestStrictEffectsContracts(t *testing.T) {
	runEffectCases(t, []effectCase{
		{name: "a contract clause is pure even in an effect function",
			meow:     "pounce meow show(x int) bool {\n  yarn\n}\npounce meow f(x int) int\n  beg show(x)\n{\n  x\n}\n",
			wantMeow: "a contract clause must be pure, so it cannot call show"},
	})
}
