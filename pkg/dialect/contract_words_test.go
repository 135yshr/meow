package dialect_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A broken contract is reported in the program's own words (#240): the runtime
// reads them from the dialect's table.
func TestContractWords(t *testing.T) {
	words := dialect.Whisker.RuntimeWords()
	for word, want := range map[string]string{
		"beg":   "requires",
		"vow":   "ensures",
		"prey":  "result",
		"Yowl!": "contract violated:",
		// betray is spelled as a builtin, so the runtime says it the same way.
		"betray": "assert_violates",
	} {
		if got := words[word]; got != want {
			t.Errorf("whisker word for %q = %q, want %q", word, got, want)
		}
	}
	if got := dialect.Meow.RuntimeWords(); got != nil {
		t.Errorf("meow renames nothing, got %v", got)
	}
}
