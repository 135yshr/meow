package verify_test

import (
	"strings"
	"testing"
)

// A division in a clause fails at run time like any other, so it is something
// to prove: `vow prey / prey == prey / prey` is reflexive, but evaluating it
// when prey is 0 is a Furball.
func TestADivisionInAnEnsuresClauseIsAnObligation(t *testing.T) {
	v, err := translate(t, "meow f(x int) int\n  vow prey / prey == prey / prey\n{\n  0\n}\n", "f")
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, o := range v.Obligations {
		if o.Kind == "divisor" && strings.Contains(o.Script, "(= result (_ bv0 64))") {
			found = true
		}
	}
	if !found {
		t.Errorf("the divisor of a clause is an obligation: %+v", v.Obligations)
	}
}

// A beg clause is evaluated before the ones after it, so a division in
// the first cannot lean on the second to keep its divisor off zero.
func TestARequiresClauseMayAssumeOnlyTheOnesBeforeIt(t *testing.T) {
	v, err := translate(t, "meow f(x int) int\n  beg 10 / x > 0\n  beg x != 0\n{\n  x\n}\n", "f")
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range v.Obligations {
		if o.Kind != "divisor" {
			continue
		}
		if strings.Contains(o.Script, "(not (= x (_ bv0 64)))") {
			t.Errorf("the later beg must not be assumed:\n%s", o.Script)
		}
		return
	}
	t.Errorf("no divisor obligation: %+v", v.Obligations)
}
