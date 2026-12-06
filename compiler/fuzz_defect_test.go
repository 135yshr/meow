package compiler_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
)

// A contract that breaks inside a fuzz target is a defect and no Furball comes
// back to be looked at, so the case is failed from the panic: with the report
// and the input that provoked it (#240).
func TestAFuzzedContractViolationIsReported(t *testing.T) {
	dir := t.TempDir()
	src := `meow positive(x int) int
  beg x > 0
{
  bring x
}

meow fuzz_positive(x int) {
  seed(0)

  nyan _ = positive(x)
}
`
	path := filepath.Join(dir, "fuzz_positive.nyan")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	var err error
	out := captureStdio(t, func() {
		err = compiler.New(nil).RunFuzz(path, fuzzTime)
	})

	if err == nil {
		t.Fatalf("expected the fuzz run to fail, got:\n%s", out)
	}
	for _, want := range []string{
		"FAIL: FuzzPositive",
		"Hiss! fuzz_positive(x=0) broke a contract, nya~:",
		"Yowl! positive's beg was ignored: x > 0, nya~",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected the report to contain %q, got:\n%s", want, out)
		}
	}
}
