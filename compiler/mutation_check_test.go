package compiler_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
)

// captureStdout runs f and answers what it wrote to standard output.
func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	defer func() { os.Stdout = old }()
	f()
	w.Close()
	os.Stdout = old
	return <-done
}

// `meow test -mutate` generates code from a program that no checker has seen
// unless it is run: a value returned from a function that may fail, of a type
// with a mew() method, is only a failure once the checker has rewritten it
// (#254). Without the checker `bring Oops` is a success, the baseline fails
// every test, and every mutant looks killed.
func TestMutationRunsTheCheckerSoAReturnedErrorFails(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "guard.nyan")
	test := filepath.Join(dir, "guard_test.nyan")
	if err := os.WriteFile(src, []byte(`kitty Bad {
  Oops
}
groom Bad {
  meow mew() string {
    bring "oops"
  }
}
meow check(x int) int | furball {
  sniff (x < 0) {
    bring Oops
  }
  bring 7
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(test, []byte(`meow test_check() {
  expect(check(1), 7)
  expect(check(-5) ~> 99, 99)
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	var runErr error
	out := captureStdout(t, func() {
		runErr = compiler.New(nil).RunMutationTest(src, []string{test})
	})
	if runErr != nil {
		t.Fatalf("RunMutationTest: %v\n%s", runErr, out)
	}
	if strings.Contains(out, "Survived: 0") {
		t.Errorf("every mutant was killed, which is what a baseline that fails looks like:\n%s", out)
	}
	if !strings.Contains(out, "Survived:") {
		t.Errorf("no report:\n%s", out)
	}
}

// A program that does not check is not mutated: the checker's errors come back.
func TestMutationReportsWhatTheCheckerRefuses(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "bad.nyan")
	test := filepath.Join(dir, "bad_test.nyan")
	if err := os.WriteFile(src, []byte("meow f(x int) int {\n  bring x + 1\n}\nnyan n int = \"a\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(test, []byte("meow test_f() {\n  expect(f(1), 2)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var runErr error
	captureStdout(t, func() {
		runErr = compiler.New(nil).RunMutationTest(src, []string{test})
	})
	if runErr == nil || !strings.Contains(runErr.Error(), "Hiss!") {
		t.Errorf("error = %v, want the type error", runErr)
	}
}
