package checker_test

import (
	"strings"
	"testing"
)

// judge and refuse take a condition, and there is no truthiness.
func TestAssertionsWantABoolCondition(t *testing.T) {
	for _, src := range []string{"judge(1)\n", "refuse(\"x\")\n", "judge(1, \"msg\")\n"} {
		if got := checkErrors(t, src); !strings.Contains(got, "expects a bool condition") {
			t.Errorf("%q: got %q", src, got)
		}
	}
	if got := checkErrors(t, "judge(1 == 1)\nrefuse(1 > 2, \"m\")\n"); got != "" {
		t.Errorf("a bool condition was refused: %q", got)
	}
}
