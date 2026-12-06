package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

func TestFormatKeepsTheUIntSuffixAndType(t *testing.T) {
	const src = "meow f(a uint) uint {\n  bring (a * 31u + 1024u) % 7u\n}\nnyan big = 18446744073709551615u\n"
	if got := format(t, src); got != src {
		t.Errorf("meow: got:\n%s\nwant:\n%s", got, src)
	}
	const wsk = "fn f(a UInt) UInt {\n  (a * 31u + 1024u) % 7u\n}\nbig := 18446744073709551615u\n"
	if got := FormatSourceIn(dialect.Whisker, wsk, "t.wsk"); got != wsk {
		t.Errorf("whisker: got:\n%s\nwant:\n%s", got, wsk)
	}
	const messy = "nyan x=1024u+2u\n"
	if got, want := format(t, messy), "nyan x = 1024u + 2u\n"; got != want {
		t.Errorf("spacing: got %q, want %q", got, want)
	}
}
