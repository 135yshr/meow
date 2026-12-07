package formatter

import "testing"

// meow binds with nyan, and has no :=.
func TestFormatMeowKeepsNyan(t *testing.T) {
	in := "nyan x = 1\ny = 2\n"
	if got := plain(in, "t.nyan"); got != in {
		t.Errorf("formatted\n%s\nwant it unchanged", got)
	}
}
