package compiler_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
)

// runWithCompanion builds m_test.nyan beside m.nyan, as `meow test` does, and
// runs it. It returns the output and whether the run failed.
func runWithCompanion(t *testing.T, source, test string, env ...string) (output string, failed bool) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "m.nyan"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	testPath := filepath.Join(dir, "m_test.nyan")
	if err := os.WriteFile(testPath, []byte(test), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "m.bin")
	if err := compiler.New(nil).BuildTest(testPath, bin); err != nil {
		t.Fatalf("build failed: %v", err)
	}
	cmd := exec.Command(bin)
	cmd.Env = append(isolatedEnv(), env...)
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	return buf.String(), err != nil
}

const anyTest = "meow test_nothing() {\n  judge(yarn)\n}\n"

func TestContractOfAPureFunctionIsTriedAutomatically(t *testing.T) {
	out, failed := runWithCompanion(t, `
trill meow clamp(x int) int
  beg x > 0
  vow prey >= 0
  vow prey <= 100
{
  sniff (x > 100) { bring 100 }
  bring x
}
`, anyTest)
	if failed || !strings.Contains(out, "PASS: contract of clamp (100 cases)") {
		t.Errorf("failed=%v:\n%s", failed, out)
	}
}

func TestABrokenContractIsFalsifiedAndShrunk(t *testing.T) {
	src := `
trill meow bad(x int) int
  vow prey >= 0
{
  sniff (x >= 10) { bring 0 - 1 }
  bring 0
}
`
	out, failed := runWithCompanion(t, src, anyTest, "MEOW_PROP_SEED=7")
	if !failed {
		t.Fatalf("should fail:\n%s", out)
	}
	for _, want := range []string{"FAIL: contract of bad", "x = 10", "seed: 7"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestInputsThatBreakRequiresAreDroppedNotCounted(t *testing.T) {
	// Half of all ints are positive, so 100 valid cases need about 200 tries.
	out, failed := runWithCompanion(t, "trill meow f(x int) int\n  beg x > 0\n  vow prey > 0\n{\n  bring x\n}\n", anyTest)
	if failed || !strings.Contains(out, "(100 cases)") {
		t.Errorf("failed=%v:\n%s", failed, out)
	}
}

func TestAContractThatAlmostNothingSatisfiesIsSkipped(t *testing.T) {
	out, failed := runWithCompanion(t, "trill meow f(x int) int\n  beg x == 123456789\n  vow prey > 0\n{\n  bring x\n}\n", anyTest)
	if failed {
		t.Errorf("a skip is not a failure:\n%s", out)
	}
	if !strings.Contains(out, "SKIP: contract of f") || !strings.Contains(out, "(1 skipped)") {
		t.Errorf("want a SKIP:\n%s", out)
	}
}

func TestOnlyPureFunctionsWithGeneratableParamsAreTried(t *testing.T) {
	out, failed := runWithCompanion(t, `
meow impure(x int) int
  vow prey >= 0
{
  bring 0 - 1
}
trill meow takes_a_basket(b basket) int
  vow prey >= 0
{
  bring 0 - 1
}
trill meow no_ensures(x int) int
  beg x > 0
{
  bring x
}
`, anyTest)
	if failed || strings.Contains(out, "contract of") {
		t.Errorf("none of these should be tried:\n%s", out)
	}
}

func TestContractChecksFollowSeedAndPropCount(t *testing.T) {
	out, _ := runWithCompanion(t, "trill meow f(x int) int\n  vow prey == x\n{\n  bring x\n}\n", anyTest, "MEOW_PROP_COUNT=7")
	if !strings.Contains(out, "PASS: contract of f (7 cases)") {
		t.Errorf("-prop-count should apply:\n%s", out)
	}
}
