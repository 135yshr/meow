package checker_test

import (
	"strings"
	"testing"
)

const meowUser = "kitty User { name: string, age: int }\nnyan u = User(\"tama\", 20)\n"

func meowErrs(t *testing.T, src string) string {
	t.Helper()
	_, errs := check(t, src)
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error() + "\n")
	}
	return b.String()
}

func TestRecordUpdateIsAcceptedAndHasTheBasesType(t *testing.T) {
	if got := meowErrs(t, meowUser+"nyan u2 = { u | age: u.age + 1, name: \"mike\" }\nnya(u2.age + 1)\nnyan x User = { u | age: 1 }\n"); got != "" {
		t.Errorf("meow: errors %q, want none", got)
	}
}

func TestRecordUpdateErrors(t *testing.T) {
	for name, tc := range map[string]struct{ meow, want string }{
		"unknown field": {"nyan u2 = { u | nick: \"x\" }\n", "User has no field nick"},
		"duplicate":     {"nyan u2 = { u | age: 1, age: 2 }\n", "field age is updated twice"},
		"wrong type":    {"nyan u2 = { u | age: \"old\" }\n", "Field age of User expects int but got string"},
		"not a struct":  {"nyan n = 3\nnyan u2 = { n | age: 1 }\n", "an update copies a"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := meowErrs(t, meowUser+tc.meow); !strings.Contains(got, tc.want) {
				t.Errorf("meow: errors %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRecordUpdateOfASumTypeIsRefusedByName(t *testing.T) {
	msrc := "kitty Shape { Circle(r: int), Square(r: int) }\nnyan s = Circle(1)\nnyan s2 = { s | r: 2 }\n"
	if got := meowErrs(t, msrc); !strings.Contains(got, "cannot update a value of Shape, a kitty with variants") || !strings.Contains(got, "peek") {
		t.Errorf("meow: errors %q, want the rule named in meow's words", got)
	}
}

func TestComposeIsAcceptedAndTyped(t *testing.T) {
	mok := "meow inc(x int) int { x + 1 }\nmeow show(x int) string { voice(x) }\nnyan h = inc >> show\nnya(h(1) + \"!\")\n"
	if got := meowErrs(t, mok); got != "" {
		t.Errorf("meow: errors %q, want none", got)
	}
}
