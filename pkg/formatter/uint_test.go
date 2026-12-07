package formatter

import "testing"

func TestFormatKeepsTheUIntSuffixAndType(t *testing.T) {
	const src = "meow f(a uint) uint {\n  (a * 31u + 1024u) % 7u\n}\nnyan big = 18446744073709551615u\n"
	if got := format(t, src); got != src {
		t.Errorf("meow: got:\n%s\nwant:\n%s", got, src)
	}
	const messy = "nyan x=1024u+2u\n"
	if got, want := format(t, messy), "nyan x = 1024u + 2u\n"; got != want {
		t.Errorf("spacing: got %q, want %q", got, want)
	}
}
