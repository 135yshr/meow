package checker_test

import (
	"testing"
)

// A Go member may be written with its Go spelling or with a lowercase first
// letter, and the checker accepts both.
func TestGoMemberSpellingsTheCheckerAccepts(t *testing.T) {
	meow := []string{
		"nab go \"time\"\nnyan x = time.RFC3339\n",
		"nab go \"time\"\nnyan x = time.rfc3339\n",
	}
	for _, src := range meow {
		if got := effectErrs(t, src); got != "" {
			t.Errorf("meow %q: unexpected errors %q", src, got)
		}
	}
}
