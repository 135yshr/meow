package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// The effect marker is written back as it was read, and a second format
// changes nothing.
func TestFormatEffectMarker(t *testing.T) {
	cases := []struct {
		name  string
		d     *dialect.Dialect
		input string
		want  string
	}{
		{"whisker function", dialect.Whisker,
			"effect fn greet(n string) {\nprint(n)\n}\n",
			"effect fn greet(n string) {\n  print(n)\n}\n"},
		{"whisker method", dialect.Whisker,
			"effect fn (t T) show() {\nprint(t.n)\n}\n",
			"effect fn (t T) show() {\n  print(t.n)\n}\n"},
		{"whisker lambda and type", dialect.Whisker,
			"f effect fn(int) int := effect fn(x int) { x }\n",
			"f effect fn(int) int := effect fn(x int) { x }\n"},
		{"whisker interface", dialect.Whisker,
			"type Logger interface {\n  effect log(msg string)\n  name() string\n}\n",
			"type Logger interface {\n  effect log(msg string)\n  name() string\n}\n"},
		{"whisker effect is a name elsewhere", dialect.Whisker,
			"effect := 1\nprint(effect)\n",
			"effect := 1\nprint(effect)\n"},
		{"meow function", dialect.Meow,
			"pounce meow greet(n string) {\nnya(n)\n}\n",
			"pounce meow greet(n string) {\n  nya(n)\n}\n"},
		{"meow method and pose", dialect.Meow,
			"pose Logger {\n  pounce meow log(msg string)\n  meow name() string\n}\ngroom T {\n  pounce meow show() {\n    nya(self.n)\n  }\n}\n",
			"pose Logger {\n  pounce meow log(msg string)\n  meow name() string\n}\ngroom T {\n  pounce meow show() {\n    nya(self.n)\n  }\n}\n"},
		{"meow lambda and type", dialect.Meow,
			"nyan f pounce paw(int) int = pounce paw(x int) int { x }\n",
			"nyan f pounce paw(int) int = pounce paw(x int) int { x }\n"},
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
