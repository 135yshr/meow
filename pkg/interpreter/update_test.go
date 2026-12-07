package interpreter

import (
	"strings"
	"testing"
)

func TestRecordUpdateCopiesAndLeavesTheOriginal(t *testing.T) {
	const want = "20 21 21 mike tama\n"
	if got := runMeow(t, `kitty User { name: string, age: int }
nyan u = User("tama", 20)
nyan u2 = { u | age: 21 }
nyan u3 = { u | age: u.age + 1, name: "mike" }
nya(u.age, u2.age, u3.age, u3.name, u2.name)
`); got != want {
		t.Errorf("meow: got %q, want %q", got, want)
	}
}

func TestRecordUpdateOfAnUnknownTypeIsCheckedWhenItRuns(t *testing.T) {
	const decl = "kitty User { name: string, age: int }\nnyan bump = paw(x) { { x | %s: 1 } }\nnya(bump(User(\"a\", 1)).age)\n"
	if got, err := runMeowErr(t, strings.Replace(decl, "%s", "age", 1)); err != nil || got != "1\n" {
		t.Errorf("got %q, %v; want 1", got, err)
	}
	_, err := runMeowErr(t, strings.Replace(decl, "%s", "nick", 1))
	if err == nil || !strings.Contains(err.Error(), "User has no field nick") {
		t.Errorf("err = %v, want a defect naming the missing field", err)
	}
	_, err = runMeowErr(t, "nyan bump = paw(x) { { x | age: 1 } }\nnya(bump(3))\n")
	if err == nil || !strings.Contains(err.Error(), "Cannot update") {
		t.Errorf("err = %v, want a defect for a base that is not a struct", err)
	}
}

func TestComposeBuildsAClosure(t *testing.T) {
	if got := runMeow(t, `meow inc(x int) int { x + 1 }
meow dbl(x int) int { x * 2 }
nya((inc >> dbl)(3), (inc << dbl)(3), (inc >> dbl >> inc)(1))
nya(lick([1, 2, 3], inc >> dbl))
`); got != "8 7 5\n[4, 6, 8]\n" {
		t.Errorf("meow: got %q", got)
	}
}

func TestComposeOfANonFunctionIsADefectWhenItRuns(t *testing.T) {
	_, err := runMeowErr(t, "nyan f = paw(x) { x }\nnyan g = 3\nnyan h = paw(a, b) { a >> b }\nnya(h(f, g))\n")
	if err == nil || !strings.Contains(err.Error(), "Cannot compose") {
		t.Errorf("err = %v, want a defect", err)
	}
}
