package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
)

// A property or a fuzz target runs on inputs the tool makes; a contract on it
// would be silently unchecked, so it is refused.
func TestAPropertyOrFuzzTargetCannotCarryAContract(t *testing.T) {
	cases := map[string]string{
		"prop": "meow prop_a(x int)\n  beg x > 0\n{\n  judge(yarn)\n}\n",
		"vow":  "meow prop_b(x int) int\n  vow prey > 0\n{\n  bring x\n}\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := compiler.New(nil).CompileTestToGo(src, "p_test.nyan")
			if err == nil || !strings.Contains(err.Error(), "cannot carry a contract") {
				t.Errorf("got %v", err)
			}
		})
	}
	_, _, _, err := compiler.New(nil).CompileFuzzToGo("meow fuzz_a(x int)\n  beg x > 0\n{\n  judge(yarn)\n}\n", "f.nyan")
	if err == nil || !strings.Contains(err.Error(), "cannot carry a contract") {
		t.Errorf("fuzz: got %v", err)
	}
}
