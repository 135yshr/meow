package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// `whisker fmt` moves recover over to catch (#238).
func TestFormatWhiskerRewritesRecoverToCatch(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"default value":       {"a := recover(parse(s), 0)\n", "a := parse(s) catch 0\n"},
		"piped":               {"a := parse(s) |> recover(0)\n", "a := parse(s) catch 0\n"},
		"pipe chain":          {"c := read(path) |> parse() |> recover(0)\n", "c := read(path) |> parse() catch 0\n"},
		"function literal":    {"b := recover(parse(s), fn(err error) { handle(err) })\n", "b := parse(s) catch err { handle(err) }\n"},
		"untyped parameter":   {"b := recover(parse(s), fn(e) { e })\n", "b := parse(s) catch e { e }\n"},
		"piped handler":       {"b := parse(s) |> recover(fn(err) { handle(err) })\n", "b := parse(s) catch err { handle(err) }\n"},
		"as an argument":      {"print(recover(f(), 1))\n", "print(f() catch 1)\n"},
		"in a return":         {"fn f() int {\n  return recover(g(), 0)\n}\n", "fn f() int {\n  return g() catch 0\n}\n"},
		"operand of an add":   {"a := recover(f(), 0) + 1\n", "a := (f() catch 0) + 1\n"},
		"after an operator":   {"a := 1 + recover(f(), 0)\n", "a := 1 + (f() catch 0)\n"},
		"nested":              {"a := recover(recover(f(), g()), 0)\n", "a := (f() catch g()) catch 0\n"},
		"nested value":        {"a := recover(f(), recover(g(), 0))\n", "a := f() catch (g() catch 0)\n"},
		"in an if header":     {"if recover(ok(), false) {\n  print(1)\n}\n", "if (ok() catch false) {\n  print(1)\n}\n"},
		"handler in a header": {"if recover(ok(), fn(e) { false }) {\n  print(1)\n}\n", "if (ok() catch e { false }) {\n  print(1)\n}\n"},
		"a line of its own":   {"recover(f(), 0)\n", "f() catch 0\n"},
		"a continued pipe":    {"a := f()\n  |> g()\n  |> recover(0)\n", "a := f()\n  |> g() catch 0\n"},
		"already catch":       {"a := parse(s) catch 0\n", "a := parse(s) catch 0\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got := FormatSourceIn(dialect.Whisker, tc.in, "t.wsk")
			if got != tc.want {
				t.Errorf("formatted\n%q\nwant\n%q", got, tc.want)
			}
			if again := FormatSourceIn(dialect.Whisker, got, "t.wsk"); again != got {
				t.Errorf("not idempotent: %q then %q", got, again)
			}
		})
	}
}

// What cannot be moved without a risk is left for the compiler to refuse.
func TestFormatWhiskerLeavesARecoverItCannotMoveAlone(t *testing.T) {
	for name, in := range map[string]string{
		"own recover":              "fn recover(a int, b int) int {\n  return a\n}\nx := recover(1, 2)\n",
		"left side is not whole":   "a := x == f() |> recover(0)\n",
		"more follows the pipe":    "a := f() |> recover(0) |> g()\n",
		"an operator follows":      "a := f() |> recover(0) + 1\n",
		"a comment inside":         "a := recover(f(), // why\n  0)\n",
		"one argument":             "a := recover(f())\n",
		"a handler in a for":       "for x in f() |> recover(fn(e) { [] }) {\n  print(x)\n}\n",
		"a member named recover":   "a := pkg.recover(f(), 0)\n",
		"three arguments":          "a := recover(f(), 0, 1)\n",
		"a recover that is a name": "a := recover\n",
	} {
		t.Run(name, func(t *testing.T) {
			got := FormatSourceIn(dialect.Whisker, in, "t.wsk")
			if got != FormatSourceIn(dialect.Whisker, got, "t.wsk") {
				t.Errorf("not idempotent: %q", got)
			}
			if contains(got, "catch") {
				t.Errorf("rewrote what it should leave:\n%s", got)
			}
		})
	}
}

// `meow fmt` moves ~> paw(err) { ... } over to ~> err { ... } (#238).
func TestFormatMeowRewritesTheOldHandlerForm(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"handler":       {"nyan b = parse(s) ~> paw(err) { handle(err) }\n", "nyan b = parse(s) ~> err { handle(err) }\n"},
		"multi line":    {"nyan b = parse(s) ~> paw(err) {\n  nya(err)\n  0\n}\n", "nyan b = parse(s) ~> err {\n  nya(err)\n  0\n}\n"},
		"default value": {"nyan a = parse(s) ~> 0\n", "nyan a = parse(s) ~> 0\n"},
		"new form":      {"nyan b = parse(s) ~> err { 0 }\n", "nyan b = parse(s) ~> err { 0 }\n"},
		"a name":        {"nyan b = parse(s) ~> handler\n", "nyan b = parse(s) ~> handler\n"},
		"two params":    {"nyan b = parse(s) ~> paw(a, b) { 0 }\n", "nyan b = parse(s) ~> paw(a, b) { 0 }\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got := FormatSource(tc.in, "t.nyan")
			if got != tc.want {
				t.Errorf("formatted\n%q\nwant\n%q", got, tc.want)
			}
			if again := FormatSource(got, "t.nyan"); again != got {
				t.Errorf("not idempotent: %q then %q", got, again)
			}
		})
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
