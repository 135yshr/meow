package cli

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A callee with no contract at all is verified too, before a caller relies on
// it: here it divides by what may be zero, so the caller is not proved.
func TestACallerOfACalleeWithNoContractIsNotProvedWhenTheCalleeFails(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Whisker, `pure fn helper(x int) int {
  return 10 / x
}
pure fn f(x int) int
  ensures result == 0
{
  let y = helper(x)
  return 0
}
`)
	if strings.Contains(out, "proved: f") || !strings.Contains(out, "unknown: f") || code == 0 {
		t.Errorf("code %d:\n%s", code, out)
	}
}
