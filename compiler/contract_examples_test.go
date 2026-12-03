package compiler_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

func contractExampleDialects() []struct {
	dir string
	ext string
	d   *dialect.Dialect
} {
	return []struct {
		dir string
		ext string
		d   *dialect.Dialect
	}{
		{filepath.Join("..", "examples"), ".nyan", dialect.Meow},
		{filepath.Join("..", "examples", "whisker"), ".wsk", dialect.Whisker},
	}
}

// The contract examples run, and say the same thing in both dialects.
func TestContractExamplesRun(t *testing.T) {
	want := "5\n10\nreport:  3\n" +
		"caught: abs of the smallest int\ncaught: lo is above hi\ncaught: report needs a non-negative number\n"
	for _, ex := range contractExampleDialects() {
		t.Run(ex.d.Name, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "ex.bin")
			c := compiler.New(nil)
			c.SetDialect(ex.d)
			if err := c.Build(filepath.Join(ex.dir, "contract"+ex.ext), bin); err != nil {
				t.Fatalf("build failed: %v", err)
			}
			cmd := exec.Command(bin)
			cmd.Env = isolatedEnv()
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("run failed: %v\n%s", err, out)
			}
			if got := string(out); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// The tests beside them pass, and try the contracts of abs and clamp.
func TestContractExampleTestsPass(t *testing.T) {
	for _, ex := range contractExampleDialects() {
		t.Run(ex.d.Name, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "ex.bin")
			c := compiler.New(nil)
			c.SetDialect(ex.d)
			if err := c.BuildTest(filepath.Join(ex.dir, "contract_test"+ex.ext), bin); err != nil {
				t.Fatalf("build failed: %v", err)
			}
			cmd := exec.Command(bin)
			cmd.Env = isolatedEnv()
			out, err := cmd.CombinedOutput()
			got := string(out)
			if err != nil {
				t.Fatalf("tests failed: %v\n%s", err, got)
			}
			for _, name := range []string{"contract of abs (100 cases)", "contract of clamp (100 cases)"} {
				if !strings.Contains(got, name) {
					t.Errorf("missing %q in:\n%s", name, got)
				}
			}
		})
	}
}
