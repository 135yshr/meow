package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
)

// An example is worked out before the property's body runs, so it cannot use a
// name the body binds, nor a parameter; one that does is refused with a reason
// rather than turned into Go that does not build.
func TestASeedCannotUseANameThePropertyBinds(t *testing.T) {
	cases := map[string]string{
		"a local":     "meow prop_a(xs litter) {\n  nyan example = [1, 2, 3]\n  seed(example)\n  judge(len(xs) >= 0)\n}\n",
		"a parameter": "meow prop_b(x int) {\n  seed(x)\n  judge(yarn)\n}\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := compiler.New(nil).CompileTestToGo(src, "p_test.nyan")
			if err == nil || !strings.Contains(err.Error(), "which the function binds") {
				t.Errorf("got %v", err)
			}
		})
	}
	// A top-level name is there before the body, and may be used.
	if _, err := compiler.New(nil).CompileTestToGo("nyan sample = [1, 2]\nmeow prop_c(xs litter) {\n  seed(sample)\n  judge(len(xs) >= 0)\n}\n", "p_test.nyan"); err != nil {
		t.Errorf("a top-level name should be allowed: %v", err)
	}
	// A name bound only inside a nested block is not in scope at the seed, so
	// the seed still means the top-level one.
	nested := "nyan sample = [1, 2]\nmeow prop_d(xs litter) {\n  seed(sample)\n  sniff (hairball) {\n    nyan sample = [3, 4]\n    nya(sample)\n  }\n  judge(len(xs) >= 0)\n}\n"
	if _, err := compiler.New(nil).CompileTestToGo(nested, "p_test.nyan"); err != nil {
		t.Errorf("a name bound in a nested block should not hide the top-level one: %v", err)
	}
}
