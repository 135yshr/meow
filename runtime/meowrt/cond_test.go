package meowrt

import "testing"

// There is no truthiness: a condition is a bool, and anything else is a defect.
func TestCondTakesOnlyBools(t *testing.T) {
	if !Cond(NewBool(true)) || Cond(NewBool(false)) {
		t.Error("a bool is its own value as a condition")
	}
	for name, v := range map[string]Value{
		"Int":    NewInt(1),
		"Float":  NewFloat(0),
		"String": NewString("x"),
		"List":   NewList(NewInt(1)),
		"Unit":   NewUnit(),
	} {
		expectDefect(t, "condition must be bool, got "+name, func() Value {
			Cond(v)
			return nil
		})
	}
}

func TestLogicalOperatorsAnswerBools(t *testing.T) {
	if got := And(NewBool(true), NewBool(false)); got.(*Bool).Val {
		t.Errorf("true && false is %s", got)
	}
	if got := Or(NewBool(false), NewBool(true)); !got.(*Bool).Val {
		t.Errorf("false || true is %s", got)
	}
	expectDefect(t, "condition must be bool, got Int", func() Value { return And(NewBool(true), NewInt(1)) })
	expectDefect(t, "condition must be bool, got String", func() Value { return Or(NewString("a"), NewBool(true)) })
	expectDefect(t, "condition must be bool, got Int", func() Value { return Not(NewInt(0)) })
	// A short circuit never looks at the right operand.
	if got := And(NewBool(false), NewInt(1)); got.(*Bool).Val {
		t.Errorf("false && anything is %s", got)
	}
	if got := Or(NewBool(true), NewInt(1)); !got.(*Bool).Val {
		t.Errorf("true || anything is %s", got)
	}
}

func TestNoArmIsADefect(t *testing.T) {
	expectDefect(t, "no arm of the peek matched", NoArm)
}
