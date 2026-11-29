package checker_test

import (
	"strings"
	"testing"
)

func TestBreedIsTransparentInFunctionSignatures(t *testing.T) {
	_, errs := check(t, `breed Num = int
meow dbl(n Num) Num {
  bring n * 2
}
meow mk() Num {
  bring 5
}
nyan a int = mk()
nyan b = dbl(4)
nyan c Num = dbl(a)
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestKittyConstructorChecksArgumentTypes(t *testing.T) {
	_, errs := check(t, `kitty Point { x: int, y: int }
nyan p = Point("a", 2)
`)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "Field x of Point expects int but got string") {
		t.Fatalf("want one field type error, got %v", errs)
	}
	_, errs = check(t, `kitty Point { x: int, y: int }
nyan p = Point(1, 2)
nyan q = paw(v) { Point(v, 2) }
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestDuplicateFunctionDeclaration(t *testing.T) {
	_, errs := check(t, `meow f() int { bring 1 }
meow f() int { bring 2 }
`)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "Function f is already declared") {
		t.Fatalf("want a duplicate function error, got %v", errs)
	}
}
