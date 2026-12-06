package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A ? sits against what it follows, and the next thing keeps its space (#254).
func TestFormatWritesQuestionAgainstItsOperand(t *testing.T) {
	for name, tc := range map[string]struct {
		d        *dialect.Dialect
		in, want string
	}{
		"whisker spaced": {dialect.Whisker, "fn g() Result[Int, Error] {\n  n := parse(s) ?\n  return n ? * 2\n}\n", "fn g() Result[Int, Error] {\n  n := parse(s)?\n  return n? * 2\n}\n"},
		"whisker bare":   {dialect.Whisker, "check( 5 )?\n", "check(5)?\n"},
		"meow spaced":    {dialect.Meow, "meow g() landing[int, furball] {\n  nyan n = parse(s) ?\n  bring n ? * 2\n}\n", "meow g() landing[int, furball] {\n  nyan n = parse(s)?\n  bring n? * 2\n}\n"},
		"meow minus":     {dialect.Meow, "nyan a = f()? - 1\n", "nyan a = f()? - 1\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got := plainIn(tc.d, tc.in, "t")
			if got != tc.want {
				t.Errorf("formatted\n%q\nwant\n%q", got, tc.want)
			}
			if again := plainIn(tc.d, got, "t"); again != got {
				t.Errorf("not idempotent: %q then %q", got, again)
			}
		})
	}
}
