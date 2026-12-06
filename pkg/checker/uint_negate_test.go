package checker_test

import (
	"strings"
	"testing"
)

// 0u - x is an overflow defect for any x above zero, so the message must not
// offer it as the way to negate a UInt.
func TestNegatingAUIntDoesNotAdviseZeroMinusX(t *testing.T) {
	_, errs := check(t, "nyan x = -1u\n")
	got := messages(errs)
	if strings.Contains(got, "0u - x") {
		t.Errorf("the message advises 0u - x, which overflows: %q", got)
	}
	if !strings.Contains(got, "has no negative, so use a signed integer") {
		t.Errorf("got %q", got)
	}
}
