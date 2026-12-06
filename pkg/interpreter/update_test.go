package interpreter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/whisker"
)

func runWhisker(t *testing.T, src string) (string, error) {
	t.Helper()
	prog, perrs := whisker.Parse(src, "t.wsk")
	if len(perrs) > 0 {
		t.Fatalf("parse errors: %v", perrs)
	}
	ti, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	if len(errs) > 0 {
		t.Fatalf("checker errors: %v", errs)
	}
	var buf bytes.Buffer
	interp := New(&buf)
	interp.SetTypeInfo(ti)
	err := interp.RunSafe(prog)
	return buf.String(), err
}

func TestRecordUpdateCopiesAndLeavesTheOriginal(t *testing.T) {
	const want = "20 21 21 mike tama\n"
	got, err := runWhisker(t, `type User struct { name String, age Int }
u := User("tama", 20)
u2 := { u | age: 21 }
u3 := { u | age: u.age + 1, name: "mike" }
print(u.age, u2.age, u3.age, u3.name, u2.name)
`)
	if err != nil || got != want {
		t.Errorf("whisker: got %q, %v; want %q", got, err, want)
	}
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
	const decl = "type User struct { name String, age Int }\nbump := fn(x) { { x | %s: 1 } }\nprint(bump(User(\"a\", 1)).age)\n"
	if got, err := runWhisker(t, strings.Replace(decl, "%s", "age", 1)); err != nil || got != "1\n" {
		t.Errorf("got %q, %v; want 1", got, err)
	}
	_, err := runWhisker(t, strings.Replace(decl, "%s", "nick", 1))
	if err == nil || !strings.Contains(err.Error(), "User has no field nick") {
		t.Errorf("err = %v, want a defect naming the missing field", err)
	}
	_, err = runWhisker(t, "bump := fn(x) { { x | age: 1 } }\nprint(bump(3))\n")
	if err == nil || !strings.Contains(err.Error(), "Cannot update") {
		t.Errorf("err = %v, want a defect for a base that is not a struct", err)
	}
}

func TestComposeBuildsAClosure(t *testing.T) {
	got, err := runWhisker(t, `fn inc(x Int) Int { x + 1 }
fn dbl(x Int) Int { x * 2 }
h := inc >> dbl
k := inc << dbl
print(h(3), k(3), (inc >> dbl >> inc)(1))
print(map([1, 2, 3], inc >> dbl))
`)
	if want := "8 7 5\n[4, 6, 8]\n"; err != nil || got != want {
		t.Errorf("whisker: got %q, %v; want %q", got, err, want)
	}
	if got := runMeow(t, `meow inc(x int) int { x + 1 }
meow dbl(x int) int { x * 2 }
nya((inc >> dbl)(3), (inc << dbl)(3))
`); got != "8 7\n" {
		t.Errorf("meow: got %q", got)
	}
}

func TestComposeOfANonFunctionIsADefectWhenItRuns(t *testing.T) {
	_, err := runWhisker(t, "f := fn(x) { x }\ng := 3\nh := fn(a, b) { a >> b }\nprint(h(f, g))\n")
	if err == nil || !strings.Contains(err.Error(), "Cannot compose") {
		t.Errorf("err = %v, want a defect", err)
	}
}
