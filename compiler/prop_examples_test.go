package compiler_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

// The examples shipped for property tests must pass, in both dialects.
func TestPropExamplesPass(t *testing.T) {
	for _, tc := range []struct {
		file string
		d    *dialect.Dialect
	}{
		{filepath.Join("..", "examples", "prop_example_test.nyan"), dialect.Meow},
		{filepath.Join("..", "examples", "whisker", "prop_example_test.wsk"), dialect.Whisker},
	} {
		t.Run(filepath.Base(tc.file), func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "ex.bin")
			c := compiler.New(nil)
			c.SetDialect(tc.d)
			if err := c.BuildTest(tc.file, bin); err != nil {
				t.Fatalf("build failed: %v", err)
			}
			cmd := exec.Command(bin)
			cmd.Env = isolatedEnv()
			out, err := cmd.CombinedOutput()
			if err != nil || !strings.Contains(string(out), "All 4 tests passed") {
				t.Errorf("example should pass: %v\n%s", err, out)
			}
		})
	}
}
