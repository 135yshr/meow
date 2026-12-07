package leanexport_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/leanexport"
)

// A branch whose value is not needed is still read: a division in it is warned
// of, and a builtin call in it is refused.
func TestABranchWithoutAReturnIsStillRead(t *testing.T) {
	r := export(t, "meow f(b bool, d int) int {\n  sniff (b) {\n    nyan y = 1 / d\n  }\n  1\n}\n", leanexport.Options{})
	if head, _, _ := strings.Cut(r.Source, "namespace"); !strings.Contains(head, "divides by zero") {
		t.Errorf("the division in the branch should be warned of:\n%s", r.Source)
	}
	r = export(t, "meow g(b bool, n int) int {\n  sniff (b) {\n    nyan t = voice(n)\n  }\n  1\n}\n", leanexport.Options{})
	if !strings.Contains(skipped(r)["g"], "builtin") {
		t.Errorf("the builtin call in the branch should be refused: %v\n%s", r.Skipped, r.Source)
	}
}

// A subject built from literals alone carries its type, or Lean reads it as a Nat.
func TestALiteralSubjectCarriesItsType(t *testing.T) {
	r := export(t, "meow f(x int) bool {\n  peek(1 - 2) {\n    0 => yarn,\n    _ => hairball\n  }\n}\n", leanexport.Options{})
	if !strings.Contains(r.Source, "match (1 - 2 : Int64) with") {
		t.Errorf("got:\n%s", r.Source)
	}
}
