package leanexport_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/leanexport"
)

// A branch whose value is not needed is still read: a division in it is warned
// of, and a loop in it is refused.
func TestABranchWithoutAReturnIsStillRead(t *testing.T) {
	r := export(t, "pure fn f(b bool, d int) int {\n  if b {\n    let y = 1 / d\n  }\n  return 1\n}\n", leanexport.Options{})
	if head, _, _ := strings.Cut(r.Source, "namespace"); !strings.Contains(head, "divides by zero") {
		t.Errorf("the division in the branch should be warned of:\n%s", r.Source)
	}
	r = export(t, "pure fn g(b bool, n int) int {\n  if b {\n    for i in 0..n { let t = i }\n  }\n  return 1\n}\n", leanexport.Options{})
	if !strings.Contains(skipped(r)["g"], "loop") {
		t.Errorf("the loop in the branch should be refused: %v\n%s", r.Skipped, r.Source)
	}
}

// The name of what follows an if is not one a branch binds.
func TestTheJoinIsNotHiddenByABranchLocal(t *testing.T) {
	r := export(t, `pure fn f(b bool, x int) int {
  if b {
    let __k1 = x
    if x > 100 { return 0 }
  }
  return x
}
`, leanexport.Options{})
	if strings.Contains(r.Source, "let __k1 : Unit") {
		t.Errorf("the join takes the name a branch binds:\n%s", r.Source)
	}
}

// A subject built from literals alone carries its type, or Lean reads it as a Nat.
func TestALiteralSubjectCarriesItsType(t *testing.T) {
	r := export(t, "pure fn f(x int) bool {\n  return match 1 - 2 {\n    0 => true,\n    _ => false\n  }\n}\n", leanexport.Options{})
	if !strings.Contains(r.Source, "match (1 - 2 : Int64) with") {
		t.Errorf("got:\n%s", r.Source)
	}
}
