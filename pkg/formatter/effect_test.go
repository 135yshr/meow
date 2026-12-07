package formatter

import "testing"

// The effect marker is written back as it was read, and a second format
// changes nothing.
func TestFormatEffectMarker(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"meow function",
			"pounce meow greet(n string) {\nnya(n)\n}\n",
			"pounce meow greet(n string) {\n  nya(n)\n}\n"},
		{"meow lambda and type",
			"nyan f pounce paw(int) int = pounce paw(x int) int { x }\n",
			"nyan f pounce paw(int) int = pounce paw(x int) int { x }\n"},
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
