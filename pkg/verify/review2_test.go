package verify_test

import (
	"strings"
	"testing"
)

// A parameter the program calls __result is its own, not the returned value.
func TestAParameterCalledUnderscoreResultIsNotTheReturnedValue(t *testing.T) {
	v, err := translate(t, "fn f(__result Int) Int\n  requires __result == 1\n  ensures result == __result\n{\n  0\n}\n", "f")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script(v), "(assert (not (= result v___result)))") {
		t.Errorf("the ensures should compare result with the parameter:\n%s", script(v))
	}
}
