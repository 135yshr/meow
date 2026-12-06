package compiler_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

// A defect inside a test fails that test, with the report of the broken
// contract, and the run goes on to the tests after it. The run ends with status
// 1 like any run with a failed test: 3 is for a program that stopped at a
// defect, and a test run is the one place that meets defects and carries on.
func TestADefectInATestFailsThatTestAndTheRunContinues(t *testing.T) {
	tests := []struct {
		d    *dialect.Dialect
		src  string
		want []string
	}{
		{dialect.Meow, `meow clamp(x int, lo int, hi int) int
  beg lo <= hi
{
  bring x
}

meow test_breaks_the_beg() {
  nyan _ = clamp(1, 5, 2)
}

meow test_after() {
  expect(clamp(1, 0, 2), 1)
}
`, []string{
			"FAIL: test_breaks_the_beg - prog_test.nyan:8:12: Yowl! clamp's beg was ignored: lo <= hi, nya~\n      lo = 5\n      hi = 2\n",
			"PASS: test_after\n",
			"1 passed, 1 failed, nya~\n",
		}},
		{dialect.Whisker, `fn clamp(x Int, lo Int, hi Int) Int
  requires lo <= hi
{
  return x
}

fn testBreaksTheRequires() {
  _ := clamp(1, 5, 2)
}

fn testAfter() {
  assertEq(clamp(1, 0, 2), 1)
}
`, []string{
			"FAIL: testBreaksTheRequires - prog_test.wsk:8:8: contract violated: clamp requires lo <= hi\n      lo = 5\n      hi = 2\n",
			"PASS: testAfter\n",
			"1 passed, 1 failed\n",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.d.Name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "prog_test"+tt.d.Ext)
			if err := os.WriteFile(path, []byte(tt.src), 0o644); err != nil {
				t.Fatal(err)
			}
			bin := filepath.Join(dir, "prog.bin")
			c := compiler.New(nil)
			c.SetDialect(tt.d)
			if err := c.BuildTest(path, bin); err != nil {
				t.Fatalf("build failed: %v", err)
			}
			cmd := exec.Command(bin)
			cmd.Env = isolatedEnv()
			var out bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &out
			err := cmd.Run()
			exit, ok := errors.AsType[*exec.ExitError](err)
			if !ok || exit.ExitCode() != 1 {
				t.Errorf("want exit status 1, got %v", err)
			}
			got := strings.ReplaceAll(out.String(), dir+string(filepath.Separator), "")
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in:\n%s", want, got)
				}
			}
		})
	}
}
