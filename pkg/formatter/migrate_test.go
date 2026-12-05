package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

type migrateCase struct {
	d        *dialect.Dialect
	in, want string // want is empty when nothing should change
}

func runMigrate(t *testing.T, cases map[string]migrateCase) {
	t.Helper()
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			want := tc.want
			if want == "" {
				want = tc.in
			}
			got := plainIn(tc.d, tc.in, "t")
			if got != want {
				t.Errorf("formatted\n%s\nwant\n%s", got, want)
			}
			if again := plainIn(tc.d, got, "t"); again != got {
				t.Errorf("not idempotent:\n%s\nthen\n%s", got, again)
			}
		})
	}
}

// `| Kind` is `| error` now (#258): the kind is not part of the type.
func TestFormatMovesTheKindOfAResultTypeToError(t *testing.T) {
	runMigrate(t, map[string]migrateCase{
		"whisker": {dialect.Whisker,
			"fn f() int | ParseError {\n  return 1\n}\n",
			"fn f() int | error {\n  return 1\n}\n"},
		"whisker a function type": {dialect.Whisker,
			"f fn(string) int | ParseError := parse\n",
			"f fn(string) int | error := parse\n"},
		"whisker a method": {dialect.Whisker,
			"fn (b Box) get() int | LookupError {\n  return 1\n}\n",
			"fn (b Box) get() int | error {\n  return 1\n}\n"},
		"meow": {dialect.Meow,
			"meow f() int | ParseError {\n  bring 1\n}\n",
			"meow f() int | furball {\n  bring 1\n}\n"},
		"meow a function type": {dialect.Meow,
			"nyan f paw(string) int | ParseError = parse\n",
			"nyan f paw(string) int | furball = parse\n"},
		"already error":  {dialect.Whisker, "fn f() int | error {\n  return 1\n}\n", ""},
		"already meow":   {dialect.Meow, "meow f() int | furball {\n  bring 1\n}\n", ""},
		"not a kind":     {dialect.Whisker, "fn f() int | string {\n  return 1\n}\n", ""},
		"a bare error":   {dialect.Whisker, "fn f() error {\n  return ()\n}\n", ""},
		"a plain return": {dialect.Whisker, "fn f() int {\n  return 1\n}\n", ""},
	})
}

// A statement that fails the function is `return err(V)` / `bring hiss(V)`.
func TestFormatReturnsAFailureWrittenAsAStatement(t *testing.T) {
	runMigrate(t, map[string]migrateCase{
		"whisker fail": {dialect.Whisker,
			"fn f(x int) int | error {\n  if x < 0 {\n    fail(\"negative\")\n  }\n  return x\n}\n",
			"fn f(x int) int | error {\n  if x < 0 {\n    return err(\"negative\")\n  }\n  return x\n}\n"},
		"whisker err": {dialect.Whisker,
			"fn f(x int) int | error {\n  if x < 0 {\n    err(\"negative\")\n  }\n  return x\n}\n",
			"fn f(x int) int | error {\n  if x < 0 {\n    return err(\"negative\")\n  }\n  return x\n}\n"},
		"whisker in a lambda": {dialect.Whisker,
			"f := fn(x) {\n  print(x)\n  fail(\"later\")\n}\n",
			"f := fn(x) {\n  print(x)\n  return err(\"later\")\n}\n"},
		"whisker a method": {dialect.Whisker,
			"fn (b Box) get() int | error {\n  print(b)\n  fail(\"empty\")\n}\n",
			"fn (b Box) get() int | error {\n  print(b)\n  err(\"empty\")\n}\n"},
		"whisker a body of one expression": {dialect.Whisker,
			"fn f() int | error { fail(\"x\") }\n",
			"fn f() int | error { err(\"x\") }\n"},
		"whisker a function that returns no value": {dialect.Whisker,
			"fn check(x int) error {\n  if x < 0 {\n    fail(\"negative\")\n  }\n}\n",
			"fn check(x int) error {\n  if x < 0 {\n    return err(\"negative\")\n  }\n}\n"},
		"meow": {dialect.Meow,
			"meow f(x int) int | furball {\n  sniff (x < 0) {\n    hiss(\"negative\")\n  }\n  bring x\n}\n",
			"meow f(x int) int | furball {\n  sniff (x < 0) {\n    bring hiss(\"negative\")\n  }\n  bring x\n}\n"},
		"meow in a lambda": {dialect.Meow,
			"nyan f = paw(x) {\n  nya(x)\n  hiss(\"later\")\n}\n",
			"nyan f = paw(x) {\n  nya(x)\n  bring hiss(\"later\")\n}\n"},

		// Left as written.
		"whisker top level": {dialect.Whisker, "fail(\"x\")\n", ""},
		"meow top level":    {dialect.Meow, "hiss(\"x\")\n", ""},
		"whisker top level if": {dialect.Whisker,
			"if true {\n  fail(\"x\")\n}\n", ""},
		"whisker a handler block": {dialect.Whisker,
			"fn g(s string) int | error {\n  return parse(s) catch e {\n    fail(\"first\")\n    0\n  }\n}\n", ""},
		"meow a handler block": {dialect.Meow,
			"meow g(s string) int | furball {\n  bring parse(s) ~> e {\n    hiss(\"first\")\n    0\n  }\n}\n", ""},
		"whisker a value": {dialect.Whisker,
			"fn f(x int) int | error {\n  e := fail(\"x\")\n  return fail(\"y\")\n}\n", ""},
		"whisker an own fail": {dialect.Whisker,
			"fn fail(m string) string {\n  return m\n}\nfn f() {\n  print(1)\n  fail(\"x\")\n}\n", ""},
		"whisker a variable called err": {dialect.Whisker,
			"fn f(err string) {\n  print(1)\n  err(\"x\")\n}\n", ""},
		"whisker a match arm": {dialect.Whisker,
			"fn f(x int) {\n  match x {\n    0 => fail(\"zero\")\n    _ => print(x)\n  }\n}\n", ""},
		"already returned": {dialect.Whisker,
			"fn f() int | error {\n  print(1)\n  return err(\"x\")\n}\n", ""},
	})
}

const (
	wskCallee  = "fn parse(s string) int | error {\n  return 1\n}\nfn check(x int) error {\n  return ()\n}\n"
	nyanCallee = "meow parse(s string) int | furball {\n  bring 1\n}\nmeow check(x int) furball {\n  bring ()\n}\n"
)

// A call that passed its failure on by itself gets the `?` that does the same.
func TestFormatPassesOnAFailureThatPassedOnByItself(t *testing.T) {
	wsk := func(body string) string { return wskCallee + "fn load(s string) int | error {\n" + body + "}\n" }
	nyan := func(body string) string { return nyanCallee + "meow load(s string) int | furball {\n" + body + "}\n" }
	runMigrate(t, map[string]migrateCase{
		"a binding": {dialect.Whisker,
			wsk("  n := parse(s)\n  return n\n"),
			wsk("  n := parse(s)?\n  return n\n")},
		"an operand": {dialect.Whisker,
			wsk("  return parse(s) * 2\n"),
			wsk("  return parse(s)? * 2\n")},
		"an argument": {dialect.Whisker,
			wsk("  print(parse(s))\n  return 1\n"),
			wsk("  print(parse(s)?)\n  return 1\n")},
		"a returned value": {dialect.Whisker,
			wsk("  return parse(s)\n"),
			wsk("  return parse(s)?\n")},
		"a statement": {dialect.Whisker,
			wsk("  check(1)\n  return 1\n"),
			wsk("  check(1)?\n  return 1\n")},
		"nested calls": {dialect.Whisker,
			wsk("  return parse(string(parse(s)))\n"),
			wsk("  return parse(string(parse(s)?))?\n")},
		"inside an if": {dialect.Whisker,
			wsk("  if parse(s) > 0 {\n    check(2)\n  }\n  return 1\n"),
			wsk("  if parse(s)? > 0 {\n    check(2)?\n  }\n  return 1\n")},
		// `?` is not allowed in a handler's block, so a call there is left.
		"in a handler block": {dialect.Whisker,
			wsk("  return parse(s) catch e {\n    check(3)\n    0\n  }\n"),
			wsk("  return parse(s) catch e {\n    check(3)\n    0\n  }\n")},
		"a method of the type": {dialect.Whisker,
			wskCallee + "fn (b Box) load(s string) int | error {\n  return parse(s)\n}\n",
			wskCallee + "fn (b Box) load(s string) int | error {\n  return parse(s)?\n}\n"},
		"at the top level": {dialect.Whisker,
			wskCallee + "x := parse(\"a\")\nprint(parse(\"b\") + 1)\ncheck(1)\n",
			wskCallee + "x := parse(\"a\")?\nprint(parse(\"b\")? + 1)\ncheck(1)?\n"},
		"meow a binding": {dialect.Meow,
			nyan("  nyan n = parse(s)\n  bring n\n"),
			nyan("  nyan n = parse(s)?\n  bring n\n")},
		"meow a statement": {dialect.Meow,
			nyan("  check(1)\n  bring 1\n"),
			nyan("  check(1)?\n  bring 1\n")},
		"meow top level": {dialect.Meow,
			nyanCallee + "nya(parse(\"b\") + 1)\n",
			nyanCallee + "nya(parse(\"b\")? + 1)\n"},

		// Left as written.
		"already passed on": {dialect.Whisker, wsk("  n := parse(s)?\n  return n\n"), ""},
		"under a catch": {dialect.Whisker,
			wsk("  n := parse(s) catch 0\n  m := (parse(s) + 1) catch 0\n  return n + m\n"), ""},
		"under a catch handler value": {dialect.Whisker,
			wsk("  n := parse(s) catch parse(s)\n  return n\n"), ""},
		"under try": {dialect.Whisker,
			wsk("  r := try(fn() { parse(s) })\n  return 1\n"), ""},
		"under is_error": {dialect.Whisker,
			wsk("  r := is_error(parse(s))\n  return 1\n"), ""},
		"meow under gag": {dialect.Meow,
			nyan("  nyan r = gag(paw() { parse(s) })\n  bring 1\n"), ""},
		"in a function that cannot fail": {dialect.Whisker,
			wskCallee + "fn load(s string) int {\n  return parse(s)\n}\n", ""},
		"in a function with no result type": {dialect.Whisker,
			wskCallee + "fn load(s string) {\n  print(parse(s))\n  check(1)\n}\n", ""},
		"in a lambda": {dialect.Whisker,
			wsk("  f := fn() {\n    print(1)\n    parse(s)\n  }\n  return 1\n"), ""},
		"a function of another file": {dialect.Whisker,
			"fn load(s string) int | error {\n  return other(s)\n}\n", ""},
		"a method call": {dialect.Whisker,
			wsk("  return Box(1).parse(s)\n"), ""},
		"a value": {dialect.Whisker,
			wsk("  f := parse\n  return 1\n"), ""},
		"a pipe stage": {dialect.Whisker,
			wsk("  return s |> parse()\n"), ""},
		"a function declared twice": {dialect.Whisker,
			wskCallee + "fn parse(s string) int | error {\n  return 2\n}\nfn load(s string) int | error {\n  return parse(s)\n}\n", ""},
		"a name taken by a parameter": {dialect.Whisker,
			wskCallee + "fn load(parse fn(string) int) int | error {\n  return parse(\"a\")\n}\n", ""},
		"a function with no value in a binding": {dialect.Whisker,
			wsk("  x := check(1)\n  return 1\n"), ""},
		"a function with no value returned": {dialect.Whisker,
			wskCallee + "fn run() error {\n  return check(1)\n}\n", ""},
		"a function that cannot fail": {dialect.Whisker,
			"fn plain(s string) int {\n  return 1\n}\nfn load(s string) int | error {\n  return plain(s)\n}\n", ""},
	})
}

// `| Kind`, a failing statement and an implicit propagation, all in one
// program, moved in one run.
func TestFormatMigratesAWholeProgram(t *testing.T) {
	in := `type ParseError struct {
  Empty
  BadDigit(ch string)
}
fn parse(s string) int | ParseError {
  if s == "" {
    fail(Empty)
  }
  return 1
}
fn load(s string) int | ParseError {
  n := parse(s)
  return n * 2
}
print(load("") catch 0)
`
	want := `type ParseError struct {
  Empty
  BadDigit(ch string)
}
fn parse(s string) int | error {
  if s == "" {
    return err(Empty)
  }
  return 1
}
fn load(s string) int | error {
  n := parse(s)?
  return n * 2
}
print(load("") catch 0)
`
	runMigrate(t, map[string]migrateCase{"whole": {dialect.Whisker, in, want}})
}

// A source that does not parse is not touched beyond formatting.
func TestFormatLeavesASourceThatDoesNotParse(t *testing.T) {
	in := "fn f( {\n  fail(\"x\")\n}\n"
	got := plainIn(dialect.Whisker, in, "t")
	if want := "fn f({\n  fail(\"x\")\n}\n"; got != want {
		t.Errorf("formatted %q, want %q", got, want)
	}
}

// A handler's block runs under the rules of its function, where `?` is not
// allowed yet, so nothing in it is rewritten; and `fail` is rewritten to `err`
// only where err is the builtin (#258 review).
func TestFormatLeavesAHandlersBlockAndATakenErrAlone(t *testing.T) {
	runMigrate(t, map[string]migrateCase{
		"meow handler block":    {d: dialect.Meow, in: "meow f(x int) int | furball {\n  sniff (x < 0) {\n    bring hiss(\"neg\")\n  }\n  bring x\n}\nnyan y = f(-1) ~> err {\n  nyan z = f(1)\n  z + 1\n}\nnya(y)\n"},
		"whisker handler block": {d: dialect.Whisker, in: "fn f(x int) int | error {\n  if x < 0 {\n    return err(\"neg\")\n  }\n  return x\n}\ny := f(-1) catch e {\n  z := f(1)\n  z + 1\n}\nprint(y)\n"},
		"err is a parameter":    {d: dialect.Whisker, in: "fn g(err string) int | error {\n  if err == \"\" {\n    fail(\"neg \" + err)\n  }\n  return 1\n}\n"},
		"err is a variable":     {d: dialect.Whisker, in: "err := \"mine\"\nfn f(x int) int | error {\n  if x < 0 {\n    fail(\"neg\")\n  }\n  return x\n}\n"},
	})
}

// A parameter or binding declared to take a result accepts one unhandled, so
// the call that gives it one gets no `?`.
func TestFormatAddsNoQuestionWhereAResultIsAccepted(t *testing.T) {
	const wsk = wskCallee + "fn describe(r Result[int, error]) string {\n  return \"x\"\n}\n" +
		"fn raw(n int) string {\n  return \"x\"\n}\n"
	const nyan = nyanCallee + "meow describe(r Result[int, furball]) string {\n  bring \"x\"\n}\n"
	runMigrate(t, map[string]migrateCase{
		"whisker Result parameter": {dialect.Whisker, wsk + "print(describe(parse(\"1\")))\n", ""},
		"whisker typed binding":    {dialect.Whisker, wsk + "r Result[int, error] := parse(\"1\")\n", ""},
		"whisker plain parameter still migrates": {dialect.Whisker,
			wsk + "print(raw(parse(\"1\")))\n",
			wsk + "print(raw(parse(\"1\")?))\n"},
		"whisker own Result type is not the prelude's": {dialect.Whisker,
			wskCallee + "type Result[T, E] struct { Ok(value T), Err(error E) }\nfn d(r Result[int, error]) int {\n  return 1\n}\nprint(d(parse(\"1\")))\n",
			wskCallee + "type Result[T, E] struct { Ok(value T), Err(error E) }\nfn d(r Result[int, error]) int {\n  return 1\n}\nprint(d(parse(\"1\")?))\n"},
		"meow Result parameter": {dialect.Meow, nyan + "nya(describe(parse(\"1\")))\n", ""},
	})
}
