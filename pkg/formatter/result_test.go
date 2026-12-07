package formatter

import "testing"

// A ? sits against what it follows, and the next thing keeps its space (#254).
func TestFormatWritesQuestionAgainstItsOperand(t *testing.T) {
	for name, tc := range map[string]struct {
		in, want string
	}{
		"meow spaced": {"meow g() landing[int, furball] {\n  nyan n = parse(s) ?\n  n ? * 2\n}\n", "meow g() landing[int, furball] {\n  nyan n = parse(s)?\n  n? * 2\n}\n"},
		"meow minus":  {"nyan a = f()? - 1\n", "nyan a = f()? - 1\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got := plain(tc.in, "t")
			if got != tc.want {
				t.Errorf("formatted\n%q\nwant\n%q", got, tc.want)
			}
			if again := plain(got, "t"); again != got {
				t.Errorf("not idempotent: %q then %q", got, again)
			}
		})
	}
}
