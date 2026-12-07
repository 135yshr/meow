package formatter

import "testing"

func TestFormatContractClauses(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			"meow",
			"meow abs(x int) int beg x > 0\nvow prey >= 0 {\nx\n}\n",
			"meow abs(x int) int\n  beg x > 0\n  vow prey >= 0\n{\n  x\n}\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := plain(tc.input, "test")
			if got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
			if again := plain(got, "test"); again != got {
				t.Errorf("a second format changed it:\n%s\n---\n%s", got, again)
			}
		})
	}
}
