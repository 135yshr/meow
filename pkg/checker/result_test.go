package checker_test

import (
	"fmt"
	"strings"
	"testing"
)

// A function with no declared result gives unit, and so does a call of it.
func TestAFunctionWithNoResultTypeGivesUnit(t *testing.T) {
	info, errs := check(t, "meow quiet() {\n  nyan x = 1\n}\nnyan r = quiet()\nnyan u = ()\nnyan same = r == u\n")
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if got := info.VarTypes["r"].String(); got != "unit" {
		t.Errorf("a call of quiet has type %s, want unit", got)
	}
	if got := checkErrors(t, "meow quiet() {\n  nyan x = 1\n}\nnyan n int = quiet()\n"); !strings.Contains(got, "declared as int") {
		t.Errorf("a unit is not an int: %q", got)
	}
}

// get answers with an Option.
func TestGetGivesAnOptionOfTheBasket(t *testing.T) {
	info, errs := check(t, "nyan m = {\"a\": 1}\nnyan o = snag(m, \"a\")\nnyan n int = settle(o, 0)\n")
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if got := info.VarTypes["o"].String(); !strings.HasPrefix(got, "Option") {
		t.Errorf("get gives %s, want an Option", got)
	}
}

func TestAnErrorTypeIsCoveredThroughTheResultThatHoldsIt(t *testing.T) {
	pre := "kitty P { A, B }\nmeow f(r landing[int, P]) int {\n  peek(r) { %s }\n}\n"
	if _, errs := check(t, fmt.Sprintf(pre, "landed(n) => n, tumbled(A) => 1, tumbled(B) => 2")); len(errs) > 0 {
		t.Errorf("unexpected errors: %v", errs)
	}
	_, errs := check(t, fmt.Sprintf(pre, "landed(n) => n, tumbled(A) => 1"))
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "does not cover") {
		t.Errorf("got %v, want the missing variant reported", errs)
	}
}
