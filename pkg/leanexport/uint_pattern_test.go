package leanexport_test

import (
	"strings"
	"testing"
)

// A UInt literal is a literal pattern, as an Int one is: a plain Lean match.
func TestAUIntLiteralPatternIsAPlainMatch(t *testing.T) {
	r := export(t, "fn f(n UInt) UInt {\n  return match n {\n    0u => 1u,\n    5u => 2u,\n    _ => 3u\n  }\n}\n", withTheorems)
	if len(r.Exported) != 1 {
		t.Fatalf("exported %v, skipped %v", r.Exported, skipped(r))
	}
	if !strings.Contains(r.Source, "| 0 => 1") || !strings.Contains(r.Source, "| 5 => 2") {
		t.Errorf("want a Lean match on the literals:\n%s", r.Source)
	}
}
