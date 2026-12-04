package dialect_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// Whisker binds with :=; meow binds with nyan. let stays reserved in Whisker,
// so that it can be refused with a pointer to :=.
func TestWhiskerBindsWithColonEquals(t *testing.T) {
	if !dialect.Whisker.ShortBinding || dialect.Meow.ShortBinding {
		t.Errorf("ShortBinding: whisker %v, meow %v; want true and false", dialect.Whisker.ShortBinding, dialect.Meow.ShortBinding)
	}
	if got := dialect.Whisker.Lookup("let"); got != token.LET {
		t.Errorf("let lexes to %v, want LET: it stays reserved", got)
	}
	if got := dialect.Whisker.TokenName(token.DEFINE); got != ":=" {
		t.Errorf("an error names := as %q", got)
	}
}
