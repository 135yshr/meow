package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

func TestFormatContractClauses(t *testing.T) {
	cases := []struct {
		name  string
		d     *dialect.Dialect
		input string
		want  string
	}{
		{
			"whisker, several lines",
			dialect.Whisker,
			"fn abs(x Int) Int\nrequires x > -9223372036854775807\n      ensures result >= 0\n{\nif x < 0 { return -x }\nreturn x\n}\n",
			"fn abs(x Int) Int\n  requires x > -9223372036854775807\n  ensures result >= 0\n{\n  if x < 0 { return -x }\n  return x\n}\n",
		},
		{
			"whisker, one line",
			dialect.Whisker,
			"fn f(x Int) Int requires x > 0 ensures result > 0 {\nreturn x\n}\n",
			"fn f(x Int) Int\n  requires x > 0\n  ensures result > 0\n{\n  return x\n}\n",
		},
		{
			"whisker, no result type and a negative number",
			dialect.Whisker,
			"fn g(x Int) requires -x < 0 {\nprint(x)\n}\n",
			"fn g(x Int)\n  requires -x < 0\n{\n  print(x)\n}\n",
		},
		{
			"whisker, method",
			dialect.Whisker,
			"fn (t T) get() Int requires t.n > 0 {\nreturn t.n\n}\n",
			"fn (t T) get() Int\n  requires t.n > 0\n{\n  return t.n\n}\n",
		},
		{
			"meow",
			dialect.Meow,
			"meow abs(x int) int beg x > 0\nvow prey >= 0 {\nbring x\n}\n",
			"meow abs(x int) int\n  beg x > 0\n  vow prey >= 0\n{\n  bring x\n}\n",
		},
		{
			"a function without clauses is left alone",
			dialect.Whisker,
			"fn f(requires Int) Int {\nreturn requires\n}\n",
			"fn f(requires Int) Int {\n  return requires\n}\n",
		},
		{
			"a name that is not a clause",
			dialect.Whisker,
			"requires := 1\nprint(requires)\n",
			"requires := 1\nprint(requires)\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := plainIn(tc.d, tc.input, "test")
			if got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
			if again := plainIn(tc.d, got, "test"); again != got {
				t.Errorf("a second format changed it:\n%s\n---\n%s", got, again)
			}
		})
	}
}
