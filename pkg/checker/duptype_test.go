package checker_test

import (
	"strings"
	"testing"
)

func TestDuplicateTypeDeclarations(t *testing.T) {
	for name, src := range map[string]string{
		"kitty":  "kitty A { x: int }\nkitty A { x: int }\n",
		"breed":  "breed N = int\nbreed N = string\n",
		"collar": "collar C = int\ncollar C = int\n",
		"pose":   "pose P {\n  meow f() int\n}\npose P {\n  meow f() int\n}\n",
		"mixed":  "kitty A { x: int }\nbreed A = int\n",
	} {
		_, errs := check(t, src)
		if len(errs) == 0 || !strings.Contains(errs[0].Error(), "Type A is already declared") && !strings.Contains(errs[0].Error(), "already declared") {
			t.Errorf("%s: want a duplicate type error, got %v", name, errs)
		}
	}
}
