package cli

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A proof that leans on a callee's ensures stands only if the callee's does.
func TestACallerOfASkippedCalleeIsNotProved(t *testing.T) {
	needZ3(t)
	// `bad` is recursive, so it is skipped, and its ensures is false.
	out, code := verifyFile(t, dialect.Whisker, `fn bad(n Int) Int
  requires n >= 0
  ensures result < 0
{
  if n == 0 { 1 } else { bad(n - 1) }
}
fn caller(n Int) Int
  requires n >= 0
  ensures result < 0
{
  bad(n)
}
`)
	if code == 0 || strings.Contains(out, "proved: caller") || !strings.Contains(out, "unknown: caller") ||
		!strings.Contains(out, "relies on the contract of bad") {
		t.Errorf("code %d:\n%s", code, out)
	}
}

func TestACallerOfAProvedCalleeIsProved(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Whisker, `fn id(n Int) Int
  ensures result == n
{
  n
}
fn twice(n Int) Int
  ensures result == n
{
  id(id(n))
}
`)
	if code != 0 || !strings.Contains(out, "proved: id") || !strings.Contains(out, "proved: twice") {
		t.Errorf("code %d:\n%s", code, out)
	}
}

// Two functions that each assume the other's ensures prove nothing.
func TestMutualAssumptionsAreNotAProof(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Whisker, `fn a(n Int) Int
  ensures result < 0
{
  b(n)
}
fn b(n Int) Int
  ensures result < 0
{
  a(n)
}
`)
	if code == 0 || strings.Contains(out, "proved:") {
		t.Errorf("code %d:\n%s", code, out)
	}
}
