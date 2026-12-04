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
			"pure fn abs(x int) int\nrequires x > -9223372036854775807\n      ensures result >= 0\n{\nif x < 0 { return -x }\nreturn x\n}\n",
			"pure fn abs(x int) int\n  requires x > -9223372036854775807\n  ensures result >= 0\n{\n  if x < 0 { return -x }\n  return x\n}\n",
		},
		{
			"whisker, one line",
			dialect.Whisker,
			"fn f(x int) int requires x > 0 ensures result > 0 {\nreturn x\n}\n",
			"fn f(x int) int\n  requires x > 0\n  ensures result > 0\n{\n  return x\n}\n",
		},
		{
			"whisker, no result type and a negative number",
			dialect.Whisker,
			"fn g(x int) requires -x < 0 {\nprint(x)\n}\n",
			"fn g(x int)\n  requires -x < 0\n{\n  print(x)\n}\n",
		},
		{
			"whisker, method",
			dialect.Whisker,
			"fn (t T) get() int requires t.n > 0 {\nreturn t.n\n}\n",
			"fn (t T) get() int\n  requires t.n > 0\n{\n  return t.n\n}\n",
		},
		{
			"meow",
			dialect.Meow,
			"trill meow abs(x int) int beg x > 0\nvow prey >= 0 {\nbring x\n}\n",
			"trill meow abs(x int) int\n  beg x > 0\n  vow prey >= 0\n{\n  bring x\n}\n",
		},
		{
			"a function without clauses is left alone",
			dialect.Whisker,
			"fn f(requires int) int {\nreturn requires\n}\n",
			"fn f(requires int) int {\n  return requires\n}\n",
		},
		{
			"a name that is not a clause",
			dialect.Whisker,
			"let requires = 1\nprint(requires)\n",
			"let requires = 1\nprint(requires)\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FormatSourceIn(tc.d, tc.input, "test")
			if got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
			if again := FormatSourceIn(tc.d, got, "test"); again != got {
				t.Errorf("a second format changed it:\n%s\n---\n%s", got, again)
			}
		})
	}
}
