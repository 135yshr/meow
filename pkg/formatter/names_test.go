package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A name that happens to be requires is not a clause, wherever it stands.
func TestFormatLeavesNamesThatLookLikeClauses(t *testing.T) {
	cases := []struct{ name, input, want string }{
		{"a function called requires", "fn requires(x int) int {\nreturn x\n}\n", "fn requires(x int) int {\n  return x\n}\n"},
		{"a parameter called ensures", "fn f(ensures int) int {\nreturn ensures\n}\n", "fn f(ensures int) int {\n  return ensures\n}\n"},
		{
			"a clause naming a parameter called requires",
			"fn f(requires bool) requires requires {\nreturn\n}\n",
			"fn f(requires bool)\n  requires requires\n{\n  return\n}\n",
		},
		{
			"a method called ensures",
			"fn (t T) ensures() int requires t.n > 0 {\nreturn 1\n}\n",
			"fn (t T) ensures() int\n  requires t.n > 0\n{\n  return 1\n}\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FormatSourceIn(dialect.Whisker, tc.input, "test.wsk")
			if got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
			if again := FormatSourceIn(dialect.Whisker, got, "test.wsk"); again != got {
				t.Errorf("a second format changed it:\n%s", again)
			}
		})
	}
}
