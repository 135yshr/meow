package checker_test

import (
	"strings"
	"testing"
)

func TestAnIfWithNoElseSaysSniffInMeow(t *testing.T) {
	got := checkErrors(t, "nyan x = sniff (yarn) { 1 }\nnya(x)\n")
	if !strings.Contains(got, "sniff without scratch has no value; add a scratch branch") {
		t.Errorf("errors %q, want meow's words", got)
	}
}

func TestUnitIsAKeywordInMeow(t *testing.T) {
	if got := checkErrors(t, "pounce meow f(x int) unit {\n  nya(x)\n}\nf(1)\n"); got != "" {
		t.Errorf("errors %q, want none", got)
	}
}
