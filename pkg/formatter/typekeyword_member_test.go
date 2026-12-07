package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A type keyword straight after a dot is a member's name (`reflect.Value`'s
// `int`, `uint`, ...), not a type, so the `-` after it is a binary minus.
func TestFormatMinusAfterTypeKeywordMember(t *testing.T) {
	const src = "nyan r = 3\nnya(r.int - 1)\nnya(r.uint - 1)\n"
	if got := format(t, src); got != src {
		t.Errorf("got:\n%s\nwant:\n%s", got, src)
	}
}

func TestFormatMinusAfterEveryTypeKeywordMember(t *testing.T) {
	for _, name := range []string{"int", "uint", "float", "string", "bool"} {
		src := "nyan r = 3\nnya(r." + name + " - 1)\n"
		if got := format(t, src); got != src {
			t.Errorf(".%s: got:\n%s\nwant:\n%s", name, got, src)
		}
	}
}

func TestFormatMinusAfterOrdinaryMemberIsUnchanged(t *testing.T) {
	const src = "nyan r = 3\nnya(r.size - 1)\n"
	if got := format(t, src); got != src {
		t.Errorf("got:\n%s\nwant:\n%s", got, src)
	}
}

// A type keyword that is a type, not a member name, keeps a `-` after it
// unary: only a dot in front of it changes the reading.
func TestFormatMinusAfterTypeKeywordInTypePositionIsUnchanged(t *testing.T) {
	const src = "nyan x int = -1\nnyan y int -1\nmeow f(a int) int {\n  -1\n}\n"
	if got := format(t, src); got != src {
		t.Errorf("got:\n%s\nwant:\n%s", got, src)
	}
}

// Written tight, `.int -1` is read as a binary minus too, and spaced out.
func TestFormatTightMinusAfterTypeKeywordMemberIsSpaced(t *testing.T) {
	const src = "nyan r = 3\nnya(r.int -1)\nnya(r.uint -1)\n"
	const want = "nyan r = 3\nnya(r.int - 1)\nnya(r.uint - 1)\n"
	if got := format(t, src); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// In Whisker `int` is no keyword (the type is `Int`), so `r.int - 1` was never
// affected; this keeps it so.
func TestFormatWhiskerMinusAfterIntMember(t *testing.T) {
	const src = "r := 3\nprintln(r.int - 1)\nprintln(r.uint - 1)\n"
	if got := FormatSourceIn(dialect.Whisker, src, "t.wsk"); got != src {
		t.Errorf("got:\n%s\nwant:\n%s", got, src)
	}
}
