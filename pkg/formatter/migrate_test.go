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

// `T | error` (meow: `T | furball`) is written `Result[T, error]`, and an
// `error` alone after the parameters `Result[unit, error]`. Only the types are
// rewritten: what a body returns is the program's to change.
func TestFormatMovesAnOldResultTypeToResult(t *testing.T) {
	runMigrate(t, map[string]migrateCase{
		"whisker": {dialect.Whisker,
			"fn f() int | error {\n  return 1\n}\n",
			"fn f() Result[Int, Error] {\n  return 1\n}\n"},
		"whisker tight": {dialect.Whisker,
			"fn f() int|error {\n  return 1\n}\n",
			"fn f() Result[Int, Error] {\n  return 1\n}\n"},
		"whisker a function type": {dialect.Whisker,
			"f fn(string) int | error := parse\n",
			"f fn(String) Result[Int, Error] := parse\n"},
		"whisker bare": {dialect.Whisker,
			"fn f() error {\n  print(1)\n}\n",
			"fn f() Result[Unit, Error] {\n  print(1)\n}\n"},
		"whisker a method": {dialect.Whisker,
			"type Box struct { n int }\nfn (b Box) get() int | error {\n  return 1\n}\n",
			"type Box struct { n Int }\nfn (b Box) get() Result[Int, Error] {\n  return 1\n}\n"},
		"meow": {dialect.Meow,
			"meow f() int | furball {\n  bring 1\n}\n",
			"meow f() landing[int, furball] {\n  bring 1\n}\n"},
		"meow bare": {dialect.Meow,
			"meow f() furball {\n  nya(1)\n}\n",
			"meow f() landing[unit, furball] {\n  nya(1)\n}\n"},
		"a type written already": {dialect.Whisker,
			"fn f() Result[Int, Error] {\n  return Ok(1)\n}\n", ""},
		"a union that is not a result": {dialect.Whisker,
			"type T struct { a Int }\nfn f(e Error) Int {\n  return 1\n}\n", ""},
	})
}

// A source that does not parse is not touched beyond formatting.
func TestFormatLeavesASourceThatDoesNotParse(t *testing.T) {
	in := "fn f( {\n  fail(\"x\")\n}\n"
	got := plainIn(dialect.Whisker, in, "t")
	if want := "fn f({\n  fail(\"x\")\n}\n"; got != want {
		t.Errorf("formatted %q, want %q", got, want)
	}
}
