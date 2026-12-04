package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// `int|error` is written `int | error`, in both dialects (#239).
func TestFormatWritesTheBarOfAResultTypeWithSpaces(t *testing.T) {
	for name, tc := range map[string]struct {
		d        *dialect.Dialect
		in, want string
	}{
		"whisker tight":  {dialect.Whisker, "fn f() int|error {\n  return 1\n}\n", "fn f() int | error {\n  return 1\n}\n"},
		"whisker loose":  {dialect.Whisker, "fn f() int   |   ParseError {\n  return 1\n}\n", "fn f() int | ParseError {\n  return 1\n}\n"},
		"whisker bare":   {dialect.Whisker, "fn f() error {\n  return nil\n}\n", "fn f() error {\n  return nil\n}\n"},
		"whisker a type": {dialect.Whisker, "f fn(string) int|error := parse\n", "f fn(string) int | error := parse\n"},
		"meow tight":     {dialect.Meow, "meow f() int|furball {\n  bring 1\n}\n", "meow f() int | furball {\n  bring 1\n}\n"},
		"meow a type":    {dialect.Meow, "nyan f paw(string) int|furball = parse\n", "nyan f paw(string) int | furball = parse\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got := FormatSourceIn(tc.d, tc.in, "t")
			if got != tc.want {
				t.Errorf("formatted\n%q\nwant\n%q", got, tc.want)
			}
			if again := FormatSourceIn(tc.d, got, "t"); again != got {
				t.Errorf("not idempotent: %q then %q", got, again)
			}
		})
	}
}
