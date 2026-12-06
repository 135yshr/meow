package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/whisker"
)

// A top-level destructuring binding introduces names like `nyan x = ...` does,
// so a name it takes from an imported package is the same collision.
func TestTopLevelDestructuringNameShadowingAnImportIsRefused(t *testing.T) {
	tests := map[string]string{
		"first":  "nab \"clock\"\nnyan (clock, b) = (1, 2)\n",
		"second": "nab \"clock\"\nnyan (a, clock) = (1, 2)\n",
		"nested": "nab \"clock\"\nnyan (a, (b, clock)) = (1, (2, 3))\n",
		"go":     "nab go \"strings\"\nnyan (strings, b) = (1, 2)\n",
		"alias":  "nab \"clock\" tag f\nnyan (f, b) = (1, 2)\n",
	}
	for name, src := range tests {
		t.Run(name, func(t *testing.T) {
			_, errs := check(t, src)
			found := false
			for _, e := range errs {
				if strings.Contains(e.Message, "shadows imported package") {
					found = true
				}
			}
			if !found {
				t.Errorf("want a 'shadows imported package' error, got %v", errs)
			}
		})
	}
}

func TestTopLevelDestructuringWithoutACollisionIsAccepted(t *testing.T) {
	tests := map[string]string{
		"plain":  "nab \"clock\"\nnyan (a, b) = (1, 2)\n",
		"tagged": "nab \"clock\" tag f\nnyan (clock, b) = (1, 2)\n",
	}
	for name, src := range tests {
		t.Run(name, func(t *testing.T) {
			if _, errs := check(t, src); len(errs) > 0 {
				t.Errorf("unexpected errors: %v", errs)
			}
		})
	}
}

func TestTopLevelDestructuringShadowingAnImportIsRefusedInWhisker(t *testing.T) {
	prog, perrs := whisker.Parse("import go \"strings\"\n(strings, b) := (1, 2)\n", "t.wsk")
	if len(perrs) > 0 {
		t.Fatal(perrs)
	}
	_, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	found := false
	for _, e := range errs {
		if strings.Contains(e.Message, "shadows imported package") {
			found = true
		}
	}
	if !found {
		t.Errorf("want a 'shadows imported package' error, got %v", errs)
	}
}
