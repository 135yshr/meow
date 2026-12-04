package formatter

import (
	"strings"
	"testing"
	"time"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/token"
)

// meaningful lists the tokens of source, leaving out what the formatter is free
// to change: line breaks and comments.
func meaningful(d *dialect.Dialect, source string) []string {
	var out []string
	for tok := range lexer.NewWithDialect(source, "t", d).Tokens() {
		if tok.Type == token.NEWLINE || tok.Type == token.COMMENT {
			continue
		}
		out = append(out, tok.Literal)
	}
	return out
}

// A rewrite must never change what a program does: what it cannot prove safe
// is left as written, and the compiler then names the old form.
func TestFormatWhiskerRecoverKeepsMeaning(t *testing.T) {
	left := map[string]string{
		"a pipe on the next line": "a := risky(1)\n  |> recover(5)\n  |> twice()\n",
		"after a comment":         "a := risky(0) // why\n  |> recover(7)\n",
		"after a comment line":    "a := risky(0)\n  // why\n  |> recover(7)\n",
		"a block comment":         "a := risky(0) /* why */\n  |> recover(7)\n",
		"a local recover":         "recover := fn(a, b) { a + b }\nprint(recover(1, 2))\n",
		"a parameter":             "fn g(recover fn(int, int) int) int {\n  return recover(1, 2)\n}\n",
		"a lambda parameter":      "h := fn(recover) { recover(1, 2) }\n",
		"a for binding":           "for recover in fs {\n  print(recover(1, 2))\n}\n",
		"a handler name":          "a := f() catch recover { recover(1, 2) }\n",
	}
	for name, in := range left {
		t.Run("left/"+name, func(t *testing.T) {
			got := FormatSourceIn(dialect.Whisker, in, "t.wsk")
			if strings.Contains(got, "catch") && !strings.Contains(in, "catch") {
				t.Errorf("rewrote what it should leave:\n%s", got)
			}
			if again := FormatSourceIn(dialect.Whisker, got, "t.wsk"); again != got {
				t.Errorf("not idempotent: %q then %q", got, again)
			}
		})
	}
	// Where a pipe follows, the catch is parenthesised so that the pipe still
	// takes the whole of it.
	for name, tc := range map[string]struct{ in, want string }{
		"recover then a pipe line": {"a := recover(risky(1), 5)\n  |> twice()\n", "(risky(1) catch 5)"},
		"recover, a comment, pipe": {"a := recover(risky(1), 5) // c\n  |> twice()\n", "(risky(1) catch 5)"},
		"recover then a pipe":      {"a := recover(risky(1), 5) |> twice()\n", "(risky(1) catch 5)"},
	} {
		t.Run("wrapped/"+name, func(t *testing.T) {
			got := FormatSourceIn(dialect.Whisker, tc.in, "t.wsk")
			if !strings.Contains(got, tc.want) {
				t.Errorf("formatted\n%q\nwant it to hold %q", got, tc.want)
			}
			if again := FormatSourceIn(dialect.Whisker, got, "t.wsk"); again != got {
				t.Errorf("not idempotent: %q then %q", got, again)
			}
		})
	}
}

// Nothing is ever written after a line comment.
func TestFormatWhiskerNeverWritesAfterAComment(t *testing.T) {
	for _, in := range []string{
		"a := risky(0) // why\n  |> recover(7)\n",
		"a := f()\n  |> g() // c\n  |> recover(0)\n",
		"a := recover(f(), 0) // c\n",
	} {
		got := FormatSourceIn(dialect.Whisker, in, "t.wsk")
		for _, line := range strings.Split(got, "\n") {
			if _, after, ok := strings.Cut(line, "//"); ok && strings.Contains(after, "catch") {
				t.Errorf("%q formatted to %q: catch is inside a comment", in, got)
			}
		}
	}
}

// The old recover CALLED a function fallback with the error; `catch f` returns
// f itself. Without types the formatter rewrites a bare name only when the file
// binds it to a literal, and leaves anything that may be a function as written.
func TestFormatWhiskerRecoverFunctionFallbackKept(t *testing.T) {
	left := map[string]string{
		"declared fn":         "fn handler(err error) int { 0 }\na := recover(parse(\"\"), handler)\n",
		"piped declared fn":   "fn handler(err error) int { 0 }\na := parse(\"\") |> recover(handler)\n",
		"fn literal binding":  "handler := fn(err error) int { 0 }\na := recover(parse(\"\"), handler)\n",
		"typed binding":       "handler fn(error) int := other\na := recover(parse(\"\"), handler)\n",
		"typed parameter":     "fn g(handler fn(error) int) int {\n  return recover(parse(\"\"), handler)\n}\n",
		"untyped parameter":   "fn g(handler) int {\n  return recover(parse(\"\"), handler)\n}\n",
		"method value":        "a := recover(parse(\"\"), obj.handler)\n",
		"piped method value":  "a := parse(\"\") |> recover(obj.handler)\n",
		"unknown name":        "a := recover(parse(\"\"), imported)\n",
		"bound to a call":     "d := pick()\na := recover(parse(\"\"), d)\n",
		"one binding is a fn": "d := 1\nfn k() {\n  d := fn(e error) int { 0 }\n}\na := recover(parse(\"\"), d)\n",
		"match arm binding":   "d := 0\nfn pick(o Opt) int {\n  return match o {\n    Some(d) => recover(parse(\"\"), d),\n    _ => 0,\n  }\n}\n",
		"nested arm binding":  "d := 0\nfn pick(o Opt) int {\n  return match o {\n    Pair(a, Some(d)) => parse(\"\") |> recover(d),\n    _ => 0,\n  }\n}\n",
		"bare arm binding":    "d := 0\nfn pick(o Opt) int {\n  return match o {\n    d => recover(parse(\"\"), d),\n  }\n}\n",
		"lambda parameter":    "d := 0\nf := fn(d) int { return recover(parse(\"\"), d) }\n",
	}
	for name, in := range left {
		t.Run("left/"+name, func(t *testing.T) {
			got := FormatSourceIn(dialect.Whisker, in, "t.wsk")
			if strings.Contains(got, "catch") {
				t.Errorf("rewrote a fallback that may be a function:\n%s", got)
			}
		})
	}
	for name, in := range map[string]string{
		"literal":           "a := recover(parse(\"\"), 0)\n",
		"string":            "a := recover(parse(\"\"), \"\")\n",
		"bound to number":   "d := 0\na := recover(parse(\"\"), d)\n",
		"bound to string":   "d := \"x\"\na := parse(\"\") |> recover(d)\n",
		"bound to list":     "d := [1, 2]\na := recover(parse(\"\"), d)\n",
		"bound to negative": "d := -1\na := recover(parse(\"\"), d)\n",
		"typed binding":     "d int := 3\na := recover(parse(\"\"), d)\n",
		"fn literal":        "a := recover(parse(\"\"), fn(err error) int { 0 })\n",
	} {
		t.Run("rewritten/"+name, func(t *testing.T) {
			got := FormatSourceIn(dialect.Whisker, in, "t.wsk")
			if strings.Contains(got, "recover") || !strings.Contains(got, "catch") {
				t.Errorf("not rewritten:\n%s", got)
			}
		})
	}
}

// Deeply nested calls are left as written past a depth, and cost no more than
// they are long.
func TestFormatWhiskerDeepRecoverIsFast(t *testing.T) {
	const n = 5000
	in := "a := " + strings.Repeat("recover(1, ", n) + "0" + strings.Repeat(")", n) + "\n"
	start := time.Now()
	got := FormatSourceIn(dialect.Whisker, in, "t.wsk")
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("formatting %d nested calls took %v", n, d)
	}
	if again := FormatSourceIn(dialect.Whisker, got, "t.wsk"); again != got {
		t.Error("not idempotent")
	}
	// A modest nesting is still rewritten.
	shallow := "a := " + strings.Repeat("recover(1, ", 5) + "0" + strings.Repeat(")", 5) + "\n"
	if got := FormatSourceIn(dialect.Whisker, shallow, "t.wsk"); strings.Contains(got, "recover") {
		t.Errorf("shallow nesting left alone: %s", got)
	}
}

func TestFormatMeowTailHandlerKeepsMeaning(t *testing.T) {
	left := map[string]string{
		"called":         "nyan b = 7 ~> paw(e) { e }(\"five\")\n",
		"an operator":    "nyan b = 7 ~> paw(e) { 4 } + 10\n",
		"a pipe":         "nyan b = 7 ~> paw(e) { e } |=| g\n",
		"a pipe line":    "nyan b = 7 ~> paw(e) { e }\n  |=| g\n",
		"a member":       "nyan b = 7 ~> paw(e) { e }.f\n",
		"a comment":      "nyan b = 7 ~> paw(e -~ why ~-) { e }\n",
		"a line comment": "nyan b = 7 ~> paw(e # why\n) { e }\n",
		"a line break":   "nyan b = 7 ~> paw(\n e) { e }\n",
		"an index":       "nyan b = 7 ~> paw(e) { [e] }[0]\n",
	}
	for name, in := range left {
		t.Run("left/"+name, func(t *testing.T) {
			got := FormatSource(in, "t.nyan")
			if strings.Contains(got, "~> e {") || strings.Contains(got, "~>e {") {
				t.Errorf("rewrote what it should leave:\n%s", got)
			}
			if again := FormatSource(got, "t.nyan"); again != got {
				t.Errorf("not idempotent: %q then %q", got, again)
			}
		})
	}
	for name, tc := range map[string]struct{ in, want string }{
		"whole right side": {"nyan b = 7 ~> paw(e) { e }\n", "nyan b = 7 ~> e { e }\n"},
		"chained":          {"nyan b = 7 ~> paw(e) { e } ~> 5\n", "nyan b = 7 ~> e { e } ~> 5\n"},
		"in parentheses":   {"nyan b = (7 ~> paw(e) { e })\n", "nyan b = (7 ~> e { e })\n"},
		"parens then call": {"nyan b = (7 ~> paw(e) { e })(1)\n", "nyan b = (7 ~> e { e })(1)\n"},
		"in an argument":   {"nya(7 ~> paw(e) { e }, 1)\n", "nya(7 ~> e { e }, 1)\n"},
	} {
		t.Run("rewritten/"+name, func(t *testing.T) {
			if got := FormatSource(tc.in, "t.nyan"); got != tc.want {
				t.Errorf("formatted\n%q\nwant\n%q", got, tc.want)
			}
		})
	}
}

// Source already in the new syntax is not touched by the rewrite: the tokens,
// leaving out line breaks and comments, come out as they went in.
func TestFormatKeepsNewSyntaxTokens(t *testing.T) {
	for _, in := range []string{
		"a := f() catch 0\n",
		"a := f() catch e { e }\n",
		"a := (f() catch e { e }) + 1\n",
		"a := f() catch e { 1 } catch 5\n",
		"a := f()\n  |> g() catch 0\n",
		"fn recover(a int, b int) int {\n  return a\n}\nx := recover(1, 2)\n",
		"if (ok() catch e { false }) {\n  print(1)\n}\n",
	} {
		got := FormatSourceIn(dialect.Whisker, in, "t.wsk")
		if a, b := meaningful(dialect.Whisker, in), meaningful(dialect.Whisker, got); strings.Join(a, " ") != strings.Join(b, " ") {
			t.Errorf("%q changed its tokens: %v became %v", in, a, b)
		}
		if again := FormatSourceIn(dialect.Whisker, got, "t.wsk"); again != got {
			t.Errorf("%q: not idempotent: %q then %q", in, got, again)
		}
	}
	for _, in := range []string{
		"nyan b = f() ~> 0\n",
		"nyan b = f() ~> e { e }\n",
		"nyan b = (f() ~> e { e }) + 1\n",
		"nyan b = f() ~> e { 1 } ~> 5\n",
	} {
		got := FormatSource(in, "t.nyan")
		if a, b := meaningful(dialect.Meow, in), meaningful(dialect.Meow, got); strings.Join(a, " ") != strings.Join(b, " ") {
			t.Errorf("%q changed its tokens: %v became %v", in, a, b)
		}
	}
}
