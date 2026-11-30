package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

func TestFuncTypesAreChecked(t *testing.T) {
	info, errs := check(t, `meow twice(f paw(int) int, x int) int { bring f(f(x)) }
meow adder(n int) paw(int) int { bring paw(x int) { x + n } }
meow double(n int) int { bring n * 2 }
nyan a = twice(double, 1)
nyan b = twice(paw(x) { x + 1 }, 1)
nyan c = adder(1)(2)
nyan g = adder(3)`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	for _, name := range []string{"a", "c"} {
		if _, ok := info.VarTypes[name].(types.IntType); !ok {
			t.Errorf("%s: expected int, got %v", name, info.VarTypes[name])
		}
	}
	if got := info.VarTypes["g"].String(); got != "paw(int) int" {
		t.Errorf("g: expected paw(int) int, got %s", got)
	}
}

func TestFuncTypeErrors(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"wrong function", `meow twice(f paw(int) int, x int) int { bring f(f(x)) }
nya(twice(paw(s string) { s }, 1))`, "expected paw(int) int but got paw(string) string"},
		{"not a function", `meow twice(f paw(int) int, x int) int { bring f(x) }
nya(twice(5, 1))`, "expected paw(int) int but got int"},
		{"argument type", `meow app(f paw(int) int) int { bring f("a") }`, "expected int but got string"},
		{"return type", `meow app(f paw(int) int) string { bring f(1) }`, "expected string but got int"},
		{"too many arguments", `meow app(f paw(int) int) int { bring f(1, 2) }`, "expects at most 1 arguments"},
		{"returned function", `meow mk() paw(int) int { bring paw(s string) { s } }`, "expected paw(int) int but got paw(string) string"},
		{"calling a furball", `meow app(f furball, x int) int { bring f(x) }`, "f is furball, not a function"},
		{"calling a litter", `meow app(f litter, x int) int { bring f(x) }`, "not a function"},
		{"calling a non-function field", "kitty H { run: int }\nnyan h = H(1)\nnya(h.run(2))", "H.run is int, not a function"},
		{"calling a value", `nya([1, 2][0](3))`, "cannot call a value of type int"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := check(t, tt.src)
			for _, e := range errs {
				if strings.Contains(e.Message, tt.want) {
					return
				}
			}
			t.Fatalf("expected %q, got %v", tt.want, errs)
		})
	}
}

func TestFunctionFieldsAndPoses(t *testing.T) {
	_, errs := check(t, `kitty Handler { run: paw(string) string }
nyan h = Handler(paw(s string) { upper(s) })
nyan out string = h.run("x")
pose Mapper { meow map_all(f paw(int) int) litter }
kitty Nums { items: litter }
groom Nums { meow map_all(f paw(int) int) litter { bring lick(self.items, f) } }
meow use(m Mapper) litter { bring m.map_all(paw(x) { x }) }
nya(use(Nums([1])))`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestFuncTypesSeeThroughBreeds(t *testing.T) {
	_, errs := check(t, `kitty Cat { age: int }
breed CatId = Cat
meow use(f paw(Cat) int) int { bring f(Cat(1)) }
meow age(c CatId) int { bring c.age }
nya(use(age))`)
	if len(errs) > 0 {
		t.Fatalf("a breed is the type it names inside a function type too: %v", errs)
	}
}
