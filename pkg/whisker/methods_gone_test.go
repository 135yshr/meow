package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/whisker"
)

const (
	wskMethodsGone    = "methods are gone: write a function that takes the value as its first argument, e.g. fn area(s Shape) Float, and call it as area(s) or s |> area"
	wskInterfacesGone = "interfaces are gone: use a sum type for a closed set of cases, or pass the function itself (a parameter of type fn(T) R)"
)

// A method declaration, an effect method and a method of a generic type are
// each one error that names the function to write, and nothing else.
func TestAMethodDeclarationIsRefused(t *testing.T) {
	for name, src := range map[string]string{
		"method":         "type Box struct { n Int }\nfn (b Box) get() Int { return b.n }\nprint(1)\n",
		"effect method":  "type Box struct { n Int }\neffect fn (b Box) show() { print(b.n) }\nprint(1)\n",
		"generic method": "type Box[T] struct { v T }\nfn (b Box[T]) get() T { b.v }\nprint(1)\n",
	} {
		_, errs := whisker.Parse(src, "p.wsk")
		if len(errs) != 1 || !strings.Contains(errs[0].Message, wskMethodsGone) {
			t.Errorf("%s: got %v, want one error: %s", name, errs, wskMethodsGone)
		}
	}
}

// An interface is one error, whatever its body holds.
func TestAnInterfaceIsRefused(t *testing.T) {
	src := "type Logger interface {\n  effect log(msg String)\n  name() String\n}\nprint(1)\n"
	_, errs := whisker.Parse(src, "p.wsk")
	if len(errs) != 1 || !strings.Contains(errs[0].Message, wskInterfacesGone) {
		t.Errorf("got %v, want one error: %s", errs, wskInterfacesGone)
	}
}
