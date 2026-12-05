package checker_test

import (
	"strings"
	"testing"
)

const meowUser = "kitty User { name: string, age: int }\nnyan u = User(\"tama\", 20)\n"
const wskUser = "type User struct { name string, age int }\nu := User(\"tama\", 20)\n"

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
	if got := wskErrs(t, wskUser+"u2 := { u | age: u.age + 1, name: \"mike\" }\nprint(u2.age + 1)\nx User := { u | age: 1 }\nprint(x.name)\n"); got != "" {
		t.Errorf("whisker: errors %q, want none", got)
	}
	if got := meowErrs(t, meowUser+"nyan u2 = { u | age: u.age + 1, name: \"mike\" }\nnya(u2.age + 1)\nnyan x User = { u | age: 1 }\n"); got != "" {
		t.Errorf("meow: errors %q, want none", got)
	}
}

func TestRecordUpdateOfAnUnknownTypeIsLeftToTheRuntime(t *testing.T) {
	if got := wskErrs(t, "bump := fn(x) { { x | age: 1 } }\nprint(bump)\n"); got != "" {
		t.Errorf("errors %q, want none", got)
	}
}

func TestRecordUpdateErrors(t *testing.T) {
	for name, tc := range map[string]struct{ wsk, meow, want string }{
		"unknown field": {"u2 := { u | nick: \"x\" }\n", "nyan u2 = { u | nick: \"x\" }\n", "User has no field nick"},
		"duplicate":     {"u2 := { u | age: 1, age: 2 }\n", "nyan u2 = { u | age: 1, age: 2 }\n", "field age is updated twice"},
		"wrong type":    {"u2 := { u | age: \"old\" }\n", "nyan u2 = { u | age: \"old\" }\n", "Field age of User expects int but got string"},
		"not a struct":  {"n := 3\nu2 := { n | age: 1 }\n", "nyan n = 3\nnyan u2 = { n | age: 1 }\n", "an update copies a"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := wskErrs(t, wskUser+tc.wsk); !strings.Contains(got, tc.want) {
				t.Errorf("whisker: errors %q, want %q", got, tc.want)
			}
			if got := meowErrs(t, meowUser+tc.meow); !strings.Contains(got, tc.want) {
				t.Errorf("meow: errors %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRecordUpdateOfASumTypeIsRefusedByName(t *testing.T) {
	src := "type Shape struct {\n  Circle(r int)\n  Square(r int)\n}\ns := Circle(1)\ns2 := { s | r: 2 }\n"
	got := wskErrs(t, src)
	if !strings.Contains(got, "cannot update a value of Shape, a struct with variants") || !strings.Contains(got, "match") {
		t.Errorf("errors %q, want the rule named in whisker's words", got)
	}
	msrc := "kitty Shape { Circle(r: int), Square(r: int) }\nnyan s = Circle(1)\nnyan s2 = { s | r: 2 }\n"
	if got := meowErrs(t, msrc); !strings.Contains(got, "cannot update a value of Shape, a kitty with variants") || !strings.Contains(got, "peek") {
		t.Errorf("meow: errors %q, want the rule named in meow's words", got)
	}
}

func TestComposeIsAcceptedAndTyped(t *testing.T) {
	src := "fn inc(x int) int { x + 1 }\nfn show(x int) string { string(x) }\nh := inc >> show\nk := show << inc\nprint(h(1) + \"!\")\nprint(k(1) + \"!\")\nn int := h(1)\n"
	got := wskErrs(t, src)
	if !strings.Contains(got, "n") || strings.Count(got, "\n") != 1 {
		t.Errorf("errors %q, want only the string bound as int", got)
	}
	ok := "fn inc(x int) int { x + 1 }\nfn show(x int) string { string(x) }\nh := inc >> show\nprint(h(1) + \"!\")\nf := fn(x) { x }\ng := f >> inc\nprint(g(1))\n"
	if got := wskErrs(t, ok); got != "" {
		t.Errorf("errors %q, want none", got)
	}
	mok := "meow inc(x int) int { x + 1 }\nmeow show(x int) string { to_string(x) }\nnyan h = inc >> show\nnya(h(1) + \"!\")\n"
	if got := meowErrs(t, mok); got != "" {
		t.Errorf("meow: errors %q, want none", got)
	}
}

func TestComposeErrors(t *testing.T) {
	pre := "fn inc(x int) int { x + 1 }\nfn show(x int) string { string(x) }\nfn two(a int, b int) int { a + b }\nfn parse(s string) int | error { int(s) }\n"
	for name, tc := range map[string]struct{ src, want string }{
		"not a function":    {"h := inc >> 3\n", ">> composes two functions, but 3 is int"},
		"left not function": {"h := 3 << inc\n", "<< composes two functions, but 3 is int"},
		"two arguments":     {"h := two >> inc\n", ">> composes functions of one argument, but two takes 2"},
		"mismatch":          {"h := show >> inc\n", "cannot compose with >>: show gives string, but inc takes int"},
		"mismatch left":     {"h := inc << show\n", "cannot compose with <<: show gives string, but inc takes int"},
		"first may fail":    {"h := parse >> inc\n", "parse may fail, so it cannot be composed with >>"},
		"first may fail <<": {"h := inc << parse\n", "parse may fail, so it cannot be composed with <<"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := wskErrs(t, pre+tc.src); !strings.Contains(got, tc.want) {
				t.Errorf("errors %q, want %q", got, tc.want)
			}
		})
	}
}

func TestComposedFunctionMayFailWhenTheLastOneMay(t *testing.T) {
	src := "fn inc(x int) int { x + 1 }\nfn parse(n int) int | error { if n > 0 { n } else { err(\"neg\") } }\nh := inc >> parse\nprint(h(1) catch 0)\n"
	if got := wskErrs(t, src); got != "" {
		t.Errorf("errors %q, want none", got)
	}
	if got := wskErrs(t, strings.Replace(src, "print(h(1) catch 0)", "print(h(1) + 1)", 1)); !strings.Contains(got, "may fail") {
		t.Errorf("errors %q, want the unhandled result refused", got)
	}
}

func TestComposeTakesTheEffectOfEitherOperand(t *testing.T) {
	pre := "fn inc(x int) int { x + 1 }\neffect fn say(x int) int {\n  print(x)\n  x\n}\n"
	if got := wskErrs(t, pre+"h := inc >> say\nh(1)\n"); got != "" {
		t.Errorf("at the top level: errors %q, want none", got)
	}
	// Building the composition in a pure function is fine; calling it there is not.
	if got := wskErrs(t, pre+"fn build() fn(int) int { inc >> say }\n"); !strings.Contains(got, "effect") {
		t.Errorf("returning it as a pure function type: errors %q, want the effect refused", got)
	}
	if got := wskErrs(t, pre+"fn run(x int) int {\n  h := inc >> say\n  h(x)\n}\n"); !strings.Contains(got, "cannot") {
		t.Errorf("calling it in a pure function: errors %q, want it refused", got)
	}
	if got := wskErrs(t, pre+"fn build() {\n  h := say << inc\n}\n"); got != "" {
		t.Errorf("only building it in a pure function: errors %q, want none", got)
	}
}
