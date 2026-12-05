package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A name that happens to be requires is not a clause, wherever it stands.
func TestFormatLeavesNamesThatLookLikeClauses(t *testing.T) {
	cases := []struct{ name, input, want string }{
		{"a function called requires", "fn requires(x Int) Int {\nreturn x\n}\n", "fn requires(x Int) Int {\n  return x\n}\n"},
		{"a parameter called ensures", "fn f(ensures Int) Int {\nreturn ensures\n}\n", "fn f(ensures Int) Int {\n  return ensures\n}\n"},
		{
			"a clause naming a parameter called requires",
			"fn f(requires Bool) requires requires {\nreturn\n}\n",
			"fn f(requires Bool)\n  requires requires\n{\n  return\n}\n",
		},
		{
			"a method called ensures",
			"fn (t T) ensures() Int requires t.n > 0 {\nreturn 1\n}\n",
			"fn (t T) ensures() Int\n  requires t.n > 0\n{\n  return 1\n}\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := plainIn(dialect.Whisker, tc.input, "test.wsk")
			if got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
			if again := plainIn(dialect.Whisker, got, "test.wsk"); again != got {
				t.Errorf("a second format changed it:\n%s", again)
			}
		})
	}
}
