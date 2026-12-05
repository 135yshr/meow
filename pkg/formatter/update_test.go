package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// An update and a composition are written back as they were read, and a second
// format changes nothing.
func TestFormatUpdateAndCompose(t *testing.T) {
	cases := []struct {
		name  string
		d     *dialect.Dialect
		input string
		want  string
	}{
		{"whisker update", dialect.Whisker,
			"u2 := {u|age:21}\nu3 := {   u | age: u.age+1,name:\"mike\" }\n",
			"u2 := {u | age: 21}\nu3 := {u | age: u.age + 1, name: \"mike\"}\n"},
		{"whisker update, and its field is not a result kind", dialect.Whisker,
			"u2 := {u | age: 21}\n",
			"u2 := {u | age: 21}\n"},
		{"whisker compose", dialect.Whisker,
			"h := inc>>dbl\nk := inc<<dbl\n",
			"h := inc >> dbl\nk := inc << dbl\n"},
		{"whisker result type keeps its bar", dialect.Whisker,
			"fn f(x int) int | error { x }\n",
			"fn f(x int) int | error { x }\n"},
		{"meow update", dialect.Meow,
			"nyan u2 = {u|age:21}\n",
			"nyan u2 = {u | age: 21}\n"},
		{"meow compose", dialect.Meow,
			"nyan h = inc>>dbl\nnyan k = inc<<dbl\n",
			"nyan h = inc >> dbl\nnyan k = inc << dbl\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FormatSourceIn(tc.d, tc.input, "x")
			if got != tc.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tc.want)
			}
			if again := FormatSourceIn(tc.d, got, "x"); again != got {
				t.Errorf("not idempotent:\n%q\n%q", got, again)
			}
		})
	}
}
