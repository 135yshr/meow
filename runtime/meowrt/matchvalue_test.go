package meowrt

import "testing"

func TestMatchValueOfAnotherKindIsFalse(t *testing.T) {
	some := NewKitty("Some", []string{"value"}, NewInt(1))
	for name, c := range map[string]struct {
		v, lit Value
		want   bool
	}{
		"int vs int":       {NewInt(1), NewInt(1), true},
		"int vs other int": {NewInt(1), NewInt(2), false},
		"kitty vs int":     {some, NewInt(0), false},
		"int vs string":    {NewInt(1), NewString("1"), false},
		"list vs int":      {NewList(NewInt(1)), NewInt(1), false},
		"list of kitties":  {NewList(some), NewList(NewInt(1)), false},
		"equal lists":      {NewList(NewInt(1)), NewList(NewInt(1)), true},
		"unit vs int":      {NewUnit(), NewInt(1), false},
	} {
		if got := MatchValue(c.v, c.lit); got != c.want {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}
