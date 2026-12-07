package dialect_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A broken contract is reported in the program's own words (#240): the runtime
// reads them from the dialect's table.
func TestContractWords(t *testing.T) {
	// meow renames no builtin and no contract word; it only says the built-in
	// sum types and their constructors with its own words.
	wantMeow := map[string]string{"Option": "hunt", "Result": "landing", "Some": "caught", "None": "missed", "Ok": "landed", "Err": "tumbled"}
	got := dialect.Meow.RuntimeWords()
	if len(got) != len(wantMeow) {
		t.Errorf("meow's runtime words are %v, want %v", got, wantMeow)
	}
	for word, want := range wantMeow {
		if got[word] != want {
			t.Errorf("meow word for %q = %q, want %q", word, got[word], want)
		}
	}
}
