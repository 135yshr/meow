package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

type migrateCase struct {
	d        *dialect.Dialect
	in, want string // want is empty when nothing should change
}

// A source that does not parse is not touched beyond formatting.
func TestFormatLeavesASourceThatDoesNotParse(t *testing.T) {
	in := "fn f( {\n  fail(\"x\")\n}\n"
	got := plainIn(dialect.Whisker, in, "t")
	if want := "fn f({\n  fail(\"x\")\n}\n"; got != want {
		t.Errorf("formatted %q, want %q", got, want)
	}
}
