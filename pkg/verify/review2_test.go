package verify_test

import (
	"strings"
	"testing"
)

// A parameter the program calls __result is its own, not the returned value.
func TestAParameterCalledUnderscoreResultIsNotTheReturnedValue(t *testing.T) {
	v, err := translate(t, "meow f(__result int) int\n  beg __result == 1\n  vow prey == __result\n{\n  0\n}\n", "f")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script(v), "(assert (not (= result v___result)))") {
		t.Errorf("the vow should compare prey with the parameter:\n%s", script(v))
	}
}
