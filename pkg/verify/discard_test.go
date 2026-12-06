package verify_test

import (
	"strings"
	"testing"
)

// A value discarded with `_` binds nothing: it cannot change what a pure
// function returns, so the contract is proved of the rest alone.
func TestDiscardingAValueBindsNothing(t *testing.T) {
	for name, src := range map[string]string{
		"meow":    "meow f(x int) int\n  beg x > 0\n  vow prey > x\n{\n  nyan _ = x * 2\n  nyan _ = x + 1\n  bring x + 1\n}\n",
		"whisker": "fn f(x Int) Int\n  requires x > 0\n  ensures result > x\n{\n  _ := x * 2\n  _ := x + 1\n  return x + 1\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			v, err := translate(t, src, "f")
			if err != nil {
				t.Fatal(err)
			}
			s := script(v)
			if strings.Contains(s, "define-fun _ ") || strings.Contains(s, "define-fun v__") {
				t.Errorf("the discard was bound as a name:\n%s", s)
			}
			if !strings.Contains(s, "(define-fun result () (_ BitVec 64) (bvadd x (_ bv1 64)))") {
				t.Errorf("the result should be x + 1:\n%s", s)
			}
		})
	}
}

// What a discarded value divides by is still read, so it is still checked.
func TestDiscardedDivisionIsStillRead(t *testing.T) {
	v, err := translate(t, "fn f(x Int) Int\n  requires x > 0\n  ensures result == x\n{\n  _ := 10 / (x - x)\n  return x\n}\n", "f")
	if err != nil {
		t.Fatal(err)
	}
	if s := script(v); strings.Contains(s, "define-fun _ ") {
		t.Errorf("the discard was bound as a name:\n%s", s)
	}
}
