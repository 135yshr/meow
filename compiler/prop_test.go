package compiler_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

// A prop_ function is told by its name, so a Whisker file and its meow
// equivalent generate the same Go.
func TestPropWhiskerAndMeowGenerateTheSameGo(t *testing.T) {
	meowSrc := "meow prop_a(x int, s string) {\n  seed(1, \"a\")\n  judge(x == x)\n}\n"
	wskSrc := "fn propA(x Int, s String) {\n  seed(1, \"a\")\n  assert(x == x)\n}\n"
	m, err := compiler.New(nil).CompileTestToGo(meowSrc, "p_test.nyan")
	if err != nil {
		t.Fatal(err)
	}
	w := compiler.New(nil)
	w.SetDialect(dialect.Whisker)
	g, err := w.CompileTestToGo(wskSrc, "p_test.nyan")
	if err != nil {
		t.Fatal(err)
	}
	if sameWords(m) != sameWords(g) {
		t.Errorf("meow and Whisker differ:\n%s\n---\n%s", m, g)
	}
}

// runProps builds a test file and runs its binary with the given environment,
// the way `meow test -seed -prop-count` does. It returns what the binary
// printed and whether it exited with a failure.
func runProps(t *testing.T, src string, env ...string) (out string, failed bool) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p_test.nyan")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "p.bin")
	if err := compiler.New(nil).BuildTest(path, bin); err != nil {
		t.Fatalf("build failed: %v", err)
	}
	cmd := exec.Command(bin)
	cmd.Env = append(isolatedEnv(), env...)
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	return buf.String(), err != nil
}

func TestPropPassesAndReportsTheCaseCount(t *testing.T) {
	out, failed := runProps(t, `
meow prop_order_is_symmetric(a int, b int) {
  judge((a < b) == (b > a))
}
meow test_plain() {
  judge(1 == 1)
}
`)
	if failed {
		t.Fatalf("should pass:\n%s", out)
	}
	for _, want := range []string{"PASS: prop_order_is_symmetric (100 cases)", "PASS: test_plain", "All 2 tests passed"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestPropCountFlagAndSeedAreHonoured(t *testing.T) {
	src := `
meow prop_ok(a int) {
  judge(a == a)
}
`
	out, _ := runProps(t, src, "MEOW_PROP_COUNT=500")
	if !strings.Contains(out, "(500 cases)") {
		t.Errorf("want 500 cases:\n%s", out)
	}
	if out, failed := runProps(t, src, "MEOW_PROP_COUNT=0"); !failed || !strings.Contains(out, "Hiss!") {
		t.Errorf("count 0 should be a Hiss! error:\n%s", out)
	}
}

func TestPropFailureIsShrunkAndReportsTheSeed(t *testing.T) {
	src := `
meow prop_small(x int) {
  judge(x < 10, "too big")
}
`
	out, failed := runProps(t, src, "MEOW_PROP_SEED=42")
	if !failed {
		t.Fatalf("should fail:\n%s", out)
	}
	for _, want := range []string{"FAIL: prop_small", "x = 10", "original: x = ", "seed: 42", "too big"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	again, _ := runProps(t, src, "MEOW_PROP_SEED=42")
	if again != out {
		t.Errorf("same seed, different report:\n%s\n---\n%s", out, again)
	}
}

func TestPropExamplesRunFirstAndAreNotCounted(t *testing.T) {
	out, failed := runProps(t, `
meow prop_example(x int, y int) {
  seed(3, 4)
  judge(!(x == 3 && y == 4))
}
`, "MEOW_PROP_SEED=1")
	if !failed || !strings.Contains(out, "falsified by an example") {
		t.Errorf("the example (3, 4) should fail first:\n%s", out)
	}
	ok, failed := runProps(t, `
meow prop_example(x int) {
  seed(3)
  judge(yarn)
}
`)
	if failed || !strings.Contains(ok, "(100 cases)") {
		t.Errorf("examples must not count toward 100:\n%s", ok)
	}
}

func TestPropHandledErrIsNotAFailure(t *testing.T) {
	out, failed := runProps(t, `
meow refuse_zero(x int) landing[int, string] {
  sniff (x == 0) {
    tumbled("zero")
  } scratch {
    landed(x)
  }
}

meow prop_recovered(x int) {
  nyan r = settle(refuse_zero(0), 0)
  judge(r == 0)
}
`)
	if failed {
		t.Errorf("a recovered Err is not a failure:\n%s", out)
	}
}

func TestPropRejectsWhatItCannotGenerate(t *testing.T) {
	cases := map[string]struct{ src, want string }{
		"no annotation": {"meow prop_a(x) {\n judge(yarn)\n}\n", "type annotation"},
		"no parameters": {"meow prop_b() {\n judge(yarn)\n}\n", "takes no parameters"},
		"bad type":      {"meow prop_c(x basket) {\n judge(yarn)\n}\n", "cannot be generated"},
		"seed arity":    {"meow prop_d(x int) {\n seed(1, 2)\n judge(yarn)\n}\n", "seed 1 has 2 values but function takes 1 parameters"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := compiler.New(nil).CompileTestToGo(tc.src, "p_test.nyan")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want error containing %q, got %v", tc.want, err)
			}
		})
	}
}
