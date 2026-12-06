package meowrt

import "testing"

func TestGetAsksForAKeyAsAnOption(t *testing.T) {
	m := NewMap(map[string]Value{"a": NewInt(1)})
	if got := Get(m, NewString("a")).String(); got != "Some(1)" {
		t.Errorf("a key that is there gave %q", got)
	}
	if got := Get(m, NewString("b")).String(); got != "None" {
		t.Errorf("a key that is not gave %q", got)
	}
}

func TestUnitIsWrittenAsParentheses(t *testing.T) {
	u := NewUnit()
	if u.String() != "()" || u.Type() != "Unit" {
		t.Errorf("unit is %q of type %q", u.String(), u.Type())
	}
}
