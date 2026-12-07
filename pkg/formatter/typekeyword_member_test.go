package formatter

import "testing"

// A type keyword straight after a dot is a member's name (`reflect.Value`'s
// `int`, `uint`, ...), not a type, so the `-` after it is a binary minus.
func TestFormatMinusAfterTypeKeywordMember(t *testing.T) {
	const src = "nyan r = 3\nnya(r.int - 1)\nnya(r.uint - 1)\n"
	if got := format(t, src); got != src {
		t.Errorf("got:\n%s\nwant:\n%s", got, src)
	}
}
