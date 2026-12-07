package formatter

import "testing"

// An update and a composition are written back as they were read, and a second
// format changes nothing.
func TestFormatUpdateAndCompose(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"meow update",
			"nyan u2 = {u|age:21}\n",
			"nyan u2 = {u | age: 21}\n"},
		{"meow compose",
			"nyan h = inc>>dbl\nnyan k = inc<<dbl\n",
			"nyan h = inc >> dbl\nnyan k = inc << dbl\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := plain(tc.input, "x")
			if got != tc.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tc.want)
			}
			if again := plain(got, "x"); again != got {
				t.Errorf("not idempotent:\n%q\n%q", got, again)
			}
		})
	}
}
