package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

const optionDecl = "kitty Option { Some(value), None }\n"

func TestSumKittyTypes(t *testing.T) {
	info, errs := check(t, optionDecl+`
meow wrap(n int) Option { bring Some(n) }
nyan a = wrap(1)
nyan b = None
nyan f = Some
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	for _, name := range []string{"a", "b"} {
		st, ok := info.VarTypes[name].(types.SumType)
		if !ok || st.Name != "Option" {
			t.Errorf("%s: expected Option, got %v", name, info.VarTypes[name])
		}
	}
	ft, ok := info.VarTypes["f"].(types.FuncType)
	if !ok || len(ft.Params) != 1 || ft.Return.String() != "Option" {
		t.Errorf("f: expected a function of one argument giving Option, got %v", info.VarTypes["f"])
	}
	if _, ok := info.KittyTypes["Option"]; ok {
		t.Error("a sum kitty has no constructor of its own")
	}
}

func TestPeekBindingsAreScopedToTheirArm(t *testing.T) {
	_, errs := check(t, optionDecl+`
meow f(o Option) int {
  bring peek(o) {
    Some(n) sniff (n > 1) => n,
    Some(n) => n + 1,
    None => 0
  }
}
nya(n)
`)
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "undefined variable n") {
		t.Fatalf("expected only n undefined outside the peek, got %v", errs)
	}
}

func TestPeekBindsTheFieldType(t *testing.T) {
	_, errs := check(t, `kitty Shape { Circle(r: float), Dot }
meow f(s Shape) string {
  bring peek(s) { Circle(r) => r, Dot => "dot" }
}`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "inconsistent types: float vs string") {
		t.Fatalf("expected the bound r to be a float, got %v", errs)
	}
}

func TestPeekExhaustiveness(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"missing variant", `nya(peek(Some(1)) { Some(x) => x })`, "does not cover None"},
		{"nested", `nya(peek(Some(Some(1))) { Some(Some(x)) => x, None => 0 })`, "does not cover Some(None)"},
		{"guard covers nothing", `nya(peek(Some(1)) { Some(x) sniff (x > 0) => x, None => 0 })`, "does not cover Some(_)"},
		{"known subject, no variant named", `meow f(o Option) int { bring peek(o) { 1 => 1 } }`, "does not cover Some(_)"},
		{"literal field", `nya(peek(Some(1)) { Some(0) => 0, None => 1 })`, "does not cover Some(_)"},
		{"bool literals against a known sum", `meow f(o Option) int { bring peek(o) { yarn => 1, hairball => 0 } }`, "does not cover Some(_)"},
		{"bool literals on a field of unknown type", "kitty Flag { Set(on), Unset }\n" + `nya(peek(Set(())) { Set(yarn) => 1, Set(hairball) => 0, Unset => -1 })`, "does not cover Set(_)"},
		{"recursive sum", "kitty Chain { Link(next: Chain), End }\n" + `meow f(o Chain) int { bring peek(o) { End => 0 } }`, "does not cover Link(_)"},
		{"kitty in a field of unknown type", "kitty Point { x: int }\n" + `nya(peek(Some(1)) { Some(Point(_)) => 1, None => 0 })`, "does not cover Some(_)"},
		{"one bool value", "kitty Flag { Set(on: bool), Unset }\n" + `nya(peek(Set(yarn)) { Set(yarn) => 1, Unset => 0 })`, "does not cover Set(hairball)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := check(t, optionDecl+tt.src)
			if len(errs) != 1 || !strings.Contains(errs[0].Message, tt.want) {
				t.Fatalf("expected %q, got %v", tt.want, errs)
			}
		})
	}
}

func TestPeekExhaustiveAccepted(t *testing.T) {
	for _, src := range []string{
		`nya(peek(Some(1)) { Some(x) => x, None => 0 })`,
		`nya(peek(Some(1)) { None => 0, _ => 1 })`,
		`nya(peek(Some(Some(1))) { Some(Some(x)) => x, Some(None) => -1, None => -2 })`,
		`nya(peek(Some(1)) { Some(0) => 0, Some(n) => n, None => -1 })`,
		`nya(peek(Some(1)) { Some(x) sniff (x > 0) => x, Some(_) => 0, None => 0 })`,
		// A peek that names no variant needs a _ arm to cover what it is given.
		`nya(peek(3) { 1 => "one", _ => "other" })`,
		`nya(peek(yarn) { yarn => 1, hairball => 0 })`,
		// A sum that holds itself is covered like any other, and checking it
		// ends.
		"kitty Chain { Link(next: Chain), End }\n" + `meow f(o Chain) int { bring peek(o) { _ => 0 } }`,
		"kitty Chain { Link(next: Chain), End }\n" + `meow f(o Chain) int { bring peek(o) { Link(Link(_)) => 2, Link(End) => 1, End => 0 } }`,
		// A kitty or a collar taken apart is covered once its fields are.
		"kitty Box { value: int }\n" + `nya(peek(Box(2)) { Box(1) => 1, Box(_) => 0 })`,
		"collar Celsius = int\n" + `nya(peek(Celsius(2)) { Celsius(1) => 1, Celsius(_) => 0 })`,
		// yarn and hairball together are the whole of bool.
		"kitty Flag { Set(on: bool), Unset }\n" + `nya(peek(Set(yarn)) { Set(yarn) => 1, Set(hairball) => 0, Unset => -1 })`,
	} {
		if _, errs := check(t, optionDecl+src); len(errs) > 0 {
			t.Errorf("%s: unexpected errors: %v", src, errs)
		}
	}
}

func TestPatternErrors(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"arity", `nya(peek(Some(1)) { Some(x, y) => 1, _ => 0 })`, "Some has 1 field(s) but the pattern gives 2"},
		{"other sum, known subject", "kitty Color { Red, Green }\n" + `meow f(o Option) int { bring peek(o) { Red => 0, _ => 1 } }`, "Red is a variant of Color, not of Option"},
		{"other sum, unknown subject", "kitty Color { Red, Green }\n" + `nya(paw(o) { peek(o) { Some(x) => 1, Red => 0, _ => 1 } }(None))`, "Red is a variant of Color, not of Option"},
		{"kitty against a known sum", "kitty Box { value: int }\n" + `meow f(o Option) int { bring peek(o) { Box(x) => x } }`, "Box is not a variant of Option"},
		{"collar against a known sum", "collar Celsius = int\n" + `meow f(o Option) int { bring peek(o) { Celsius(x) => x, _ => 0 } }`, "Celsius is not a variant of Option"},
		{"kitty beside variants, unknown subject", "kitty Point { x: int }\n" + `nya(paw(o) { peek(o) { Point(_) => 1, Some(_) => 2, None => 3 } }(None))`, "Point is not a variant of Option"},
		{"variant against a known int", "kitty Flag { Set(on: int), Unset }\n" + `meow f(o Flag) int { bring peek(o) { Set(Some(_)) => 1, _ => 0 } }`, "Some can never match a value of type int"},
		{"variants do not cover an int field", "kitty Flag { Set(on: int), Unset }\n" + `meow f(o Flag) int { bring peek(o) { Set(Some(_)) => 1, Set(None) => 2, Unset => 0 } }`, "does not cover Set(_)"},
		{"not a constructor", `nya(peek(3) { Nope(x) => x, _ => 0 })`, "Nope in a pattern is not a kitty, collar or variant"},
		{"bound twice", "kitty Pair { P(a, b) }\n" + `nya(peek(P(1, 2)) { P(x, x) => x })`, "x is bound twice in one pattern"},
		{"guard not bool", `nya(peek(Some(1)) { Some(x) sniff (5) => 1, _ => 0 })`, "Guard must be bool"},
		{"field type", "kitty Num { N(v: int) }\n" + `nya(N("s"))`, "Field v of N expects int but got string"},
		{"variant as type", `meow f(o Some) int { bring 1 }`, "Some is a variant of Option, not a type"},
		{"groom a variant", `groom Some { meow f() int { bring 1 } }`, "groom target Some is a variant of Option"},
		{"field not in every variant", `meow f(o Option) int { bring o.value }`, "None lacks it"},
		{"duplicate variant", "kitty Other { Some(x) }\n" + `nya(1)`, "Type Some is already declared"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := check(t, optionDecl+tt.src)
			found := false
			for _, e := range errs {
				if strings.Contains(e.Message, tt.want) {
					found = true
				}
			}
			if !found {
				t.Fatalf("expected %q, got %v", tt.want, errs)
			}
		})
	}
}

func TestPureFunctionMayTakeASumApart(t *testing.T) {
	_, errs := check(t, optionDecl+`
meow get(o Option, d int) int {
  bring peek(o) { Some(v) sniff (v > 0) => v, _ => d }
}`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

// Every peek has to cover what it is given, whatever it takes apart.
func TestEveryPeekIsExhaustive(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"an int", `nya(peek(3) { 1 => "one" })`, "does not cover every int; add a _ arm"},
		{"a string", `nya(peek("a") { "a" => 1 })`, "does not cover every string; add a _ arm"},
		{"a float", `nya(peek(1.5) { 1.5 => 1 })`, "does not cover every float; add a _ arm"},
		{"a range of ints", `nya(peek(3) { 1 .. 5 => 1, 6 .. 9 => 2 })`, "does not cover every int; add a _ arm"},
		{"a list", `nya(peek([1]) { [1] => 1 })`, "does not cover []"},
		{"a guarded wildcard", `nya(peek(3) { _ sniff (yarn) => 1 })`, "does not cover every int; add a _ arm"},
		{"an unknown subject", `nyan f = paw(x) { peek(x) { 1 => 1 } }`, "does not cover every value; add a _ arm"},
		{"a bool missing hairball", `nya(peek(yarn) { yarn => 1 })`, "does not cover hairball"},
		{"a bool missing yarn", `meow f(b bool) int { bring peek(b) { hairball => 1 } }`, "does not cover yarn"},
		{"a bool with a guard", `meow f(b bool) int { bring peek(b) { yarn sniff (yarn) => 1, hairball => 0 } }`, "does not cover yarn"},
		{"no arms at all", `nya(peek(3) { })`, "does not cover every int; add a _ arm"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := check(t, tt.src)
			if len(errs) != 1 || !strings.Contains(errs[0].Message, tt.want) {
				t.Fatalf("expected %q, got %v", tt.want, errs)
			}
		})
	}
	for _, src := range []string{
		`nya(peek(3) { 1 => "one", _ => "other" })`,
		`nya(peek("a") { _ => 1 })`,
		`nyan f = paw(x) { peek(x) { 1 => 1, _ => 0 } }`,
		`meow f(b bool) int { bring peek(b) { yarn => 1, hairball => 0 } }`,
		`meow f(b bool) int { bring peek(b) { hairball => 0, _ => 1 } }`,
	} {
		if _, errs := check(t, src); len(errs) > 0 {
			t.Errorf("%s: unexpected errors: %v", src, errs)
		}
	}
}

// A block arm is worth its last expression, and a function that ends in a peek
// returns what each arm gives.
func TestPeekArmBlocksAndTailPeeks(t *testing.T) {
	for _, src := range []string{
		"nyan x = peek(3) { 3 => {\n nyan y = 1\n y + 1\n }, _ => 0 }",
		"meow f(n int, acc int) int {\n  peek(n) {\n    0 => acc,\n    _ => {\n      nyan next = acc + 1\n      f(n - 1, next)\n    }\n  }\n}",
		optionDecl + "meow g(o Option) int {\n  peek(o) {\n    Some(x) => x,\n    None => 0\n  }\n}",
	} {
		if _, errs := check(t, src); len(errs) > 0 {
			t.Errorf("%s: unexpected errors: %v", src, errs)
		}
	}
	for _, tt := range []struct{ src, want string }{
		{"meow f(n int) string {\n  peek(n) {\n    0 => \"a\",\n    _ => 1\n  }\n}", "Return type mismatch"},
		{"meow f(n int) int {\n  peek(n) {\n    0 => 1\n  }\n}", "does not cover every int"},
		{"nyan x = peek(3) { 3 => {\n nyan y = 1\n }, _ => 0 }", ""},
	} {
		_, errs := check(t, tt.src)
		if tt.want == "" {
			continue
		}
		if len(errs) == 0 || !strings.Contains(errs[0].Message, tt.want) {
			t.Errorf("%s: expected %q, got %v", tt.src, tt.want, errs)
		}
	}
}

// There is no truthiness: where the type is known, a condition is a bool.
func TestConditionsAreBools(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{"nyan x = 1 && yarn", "Logical operator requires bool"},
		{"nyan x = yarn || \"a\"", "Logical operator requires bool"},
		{"nyan x = !\"a\"", "needs a bool"},
		{"sniff (1) { nya(1) }", "Condition must be bool"},
		{"nya(peek(1) { _ sniff (1) => 1, _ => 0 })", "Guard must be bool"},
		{"meow id(x int) int { bring x }\nnyan xs = picky([1, 2], id)", "needs a function that answers bool"},
	} {
		_, errs := check(t, tt.src)
		if len(errs) == 0 || !strings.Contains(errs[0].Message, tt.want) {
			t.Errorf("%s: expected %q, got %v", tt.src, tt.want, errs)
		}
	}
	for _, src := range []string{
		"nyan x = 1 > 0 && yarn",
		"meow big(x int) bool { bring x > 1 }\nnyan xs = picky([1, 2], big)",
		"nyan f = paw(x) { !x }",
		"nyan f = paw(x) { x || yarn }",
	} {
		if _, errs := check(t, src); len(errs) > 0 {
			t.Errorf("%s: unexpected errors: %v", src, errs)
		}
	}
}

// An arm that answers () does not go with arms of another type: a peek that
// has no value for what it does not want answers None, an Option.
func TestPeekArmOfUnitIsNotAnyType(t *testing.T) {
	src := "nyan x = peek(9) { 1 => 5, _ => () }\nnya(x)"
	if _, errs := check(t, src); len(errs) == 0 {
		t.Error("an int arm and a unit arm are refused")
	}
	if _, errs := check(t, "nyan x = peek(9) { 1 => caught(5), _ => missed }\nnya(x)"); len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, errs := check(t, "nyan z = peek(9) { 1 => 5, _ => \"s\" }"); len(errs) == 0 {
		t.Error("arms of two different types are still refused")
	}
}
