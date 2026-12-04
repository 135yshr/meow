package codegen_test

import (
	"strings"
	"testing"
)

// A binding inside a fully typed function whose value is boxed has to raise a
// Furball the value answers with, as the untyped path does by returning it:
// otherwise the failure is stored in the binding and the function carries on
// (#239, a call of a function that answers with `error` alone).
func TestTypedBoxedBindingRaisesAFailure(t *testing.T) {
	code := generateTyped(t, `meow made_a_list(n int) litter {
  bring [n]
}

meow caller(n int) int {
  nyan v = made_a_list(n)
  bring n
}

nya(caller(5))`)
	if !strings.Contains(code, "var v meow.Value = meow.Propagate(made_a_list(") {
		t.Errorf("expected the binding's value to be checked, got:\n%s", code)
	}
}
