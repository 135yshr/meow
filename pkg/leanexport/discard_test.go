package leanexport_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/leanexport"
)

// A value discarded with `_` binds nothing, so it is not written as a Lean
// binding.
func TestDiscardingAValueBindsNothing(t *testing.T) {
	for name, src := range map[string]string{
		"meow":    "meow f(x int) int\n  vow prey > x\n{\n  nyan _ = x * 2\n  nyan _ = x + 1\n  bring x + 1\n}\n",
		"whisker": "fn f(x Int) Int\n  ensures result > x\n{\n  _ := x * 2\n  _ := x + 1\n  return x + 1\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			r := export(t, src, leanexport.Options{})
			if len(r.Exported) != 1 {
				t.Fatalf("exported %v, skipped %v", r.Exported, r.Skipped)
			}
			if strings.Contains(r.Source, "let _") || strings.Contains(r.Source, "let __") {
				t.Errorf("the discard was written as a binding:\n%s", r.Source)
			}
		})
	}
}
