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
		{"bool literals on a field of unknown type", "kitty Flag { Set(on), Unset }\n" + `nya(peek(Set(catnap)) { Set(yarn) => 1, Set(hairball) => 0, Unset => -1 })`, "does not cover Set(_)"},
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
		// A peek that names no variant is not asked to be exhaustive.
		`nya(peek(3) { 1 => "one" })`,
		// A sum that holds itself is covered like any other, and checking it
		// ends.
		"kitty Chain { Link(next: Chain), End }\n" + `meow f(o Chain) int { bring peek(o) { _ => 0 } }`,
		"kitty Chain { Link(next: Chain), End }\n" + `meow f(o Chain) int { bring peek(o) { Link(Link(_)) => 2, Link(End) => 1, End => 0 } }`,
		// Nor is one that takes apart only a kitty or a collar.
		"kitty Box { value: int }\n" + `nya(peek(Box(2)) { Box(1) => 1 })`,
		"collar Celsius = int\n" + `nya(peek(Celsius(2)) { Celsius(1) => 1 })`,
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
		{"other sum, unknown subject", "kitty Color { Red, Green }\n" + `nya(peek(head([])) { Some(x) => 1, Red => 0, _ => 1 })`, "Red is a variant of Color, not of Option"},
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
trill meow get(o Option, d int) int {
  bring peek(o) { Some(v) sniff (v > 0) => v, _ => d }
}`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}
