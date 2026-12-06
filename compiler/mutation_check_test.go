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
// unless it is run: a `?` is only a match once the checker has desugared it.
// Without the checker the generated code has no `?` to run.
func TestMutationRunsTheCheckerSoATryIsDesugared(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "guard.nyan")
	test := filepath.Join(dir, "guard_test.nyan")
	if err := os.WriteFile(src, []byte(`meow check(x int) landing[int, string] {
  sniff (x < 0) {
    bring tumbled("negative")
  }
  bring landed(7)
}
meow twice(x int) landing[int, string] {
  nyan v = check(x)?
  bring landed(v * 2)
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(test, []byte(`meow test_twice() {
  expect(settle(twice(1), 0), 14)
  expect(settle(twice(-5), 99), 99)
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
	if !strings.Contains(out, "Survived:") {
		t.Errorf("no report:\n%s", out)
	}
	// The rest of the block after a ? is the program's own, so it is mutated.
	if strings.Contains(out, "Total mutants: 0") {
		t.Errorf("no mutants were made of the code after a ?:\n%s", out)
	}
}

// runMutation writes a source and its test to a directory, runs mutation
// testing and answers the report.
func runMutation(t *testing.T, source, test string) string {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join(dir, "unit.nyan")
	tst := filepath.Join(dir, "unit_test.nyan")
	if err := os.WriteFile(src, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tst, []byte(test), 0o644); err != nil {
		t.Fatal(err)
	}
	var runErr error
	out := captureStdout(t, func() {
		runErr = compiler.New(nil).RunMutationTest(src, []string{tst})
	})
	if runErr != nil {
		t.Fatalf("RunMutationTest: %v\n%s", runErr, out)
	}
	return out
}

// With type information a typed function is generated from typed code, which
// has to honor the mutants too: a test that checks the sum kills them both.
func TestMutationKillsMutantsInATypedFunction(t *testing.T) {
	out := runMutation(t,
		"meow add(a int, b int) int {\n  bring a + b\n}\n",
		"meow test_add() {\n  expect(add(2, 3), 5, \"sum\")\n}\n")
	if !strings.Contains(out, "Total mutants: 2") || !strings.Contains(out, "Killed: 2") || !strings.Contains(out, "Survived: 0") {
		t.Errorf("want both mutants killed:\n%s", out)
	}
}

// A returned Err is an ordinary value, and the test that expects it kills the
// mutants that change it.
func TestMutationKillsMutantsAroundAReturnedErr(t *testing.T) {
	out := runMutation(t,
		"meow check(x int) landing[int, string] {\n  sniff (x < 0) {\n    bring tumbled(\"neg\")\n  }\n  bring landed(x + 1)\n}\n",
		"meow test_check() {\n  expect(check(1), landed(2))\n  expect(check(-5), tumbled(\"neg\"))\n  expect(check(0), landed(1))\n}\n")
	if !strings.Contains(out, "Survived: 0") {
		t.Errorf("want every mutant killed:\n%s", out)
	}
}

// A list pattern's length is mutated in a peek a function returns, which is
// generated as statements rather than as a value: a test that tells the lengths
// apart kills the mutants.
func TestMutationKillsListLengthSwaps(t *testing.T) {
	out := runMutation(t,
		"meow shape(xs litter[int]) string {\n  peek(xs) {\n    [] => \"none\",\n    [a] => \"one\",\n    [a, .._] => \"many\"\n  }\n}\n",
		"meow test_shape() {\n  expect(shape([]), \"none\")\n  expect(shape([1]), \"one\")\n  expect(shape([1, 2]), \"many\")\n}\n")
	// [] and [a] match longer lists; [a, .._] matches one element only.
	if strings.Count(out, "let list pattern") != 0 || !strings.Contains(out, "Total mutants: 7") || !strings.Contains(out, "Survived: 0") {
		t.Errorf("want the three length swaps, the three strings and the return all killed:\n%s", out)
	}
}

// The literals a pattern compares with and the elements of a tuple are
// mutated, and a test that reads them kills the mutants.
func TestMutationKillsMutantsInPatternsAndTuples(t *testing.T) {
	out := runMutation(t,
		"meow first(xs litter[int]) (int, string) {\n  peek(xs) {\n    [7, .._] => (1, \"seven\"),\n    _ => (0, \"other\")\n  }\n}\n",
		"meow test_first() {\n  expect(first([7, 3]), (1, \"seven\"))\n  expect(first([0]), (0, \"other\"))\n  expect(first([]), (0, \"other\"))\n}\n")
	if strings.Contains(out, "Total mutants: 0") || !strings.Contains(out, "Survived: 0") {
		t.Errorf("want every mutant killed:\n%s", out)
	}
}

// A peek a function returns is generated as statements, each arm returning on
// its own; replacing what is returned has to reach it all the same.
func TestMutationReplacesAReturnedPeek(t *testing.T) {
	out := runMutation(t,
		"meow sign(x int) int {\n  peek(x) {\n    0 => 0,\n    _ => 1\n  }\n}\nmeow count(xs litter[int]) int {\n  peek(xs) {\n    [] => 0,\n    [_, ..rest] => 1 + count(rest)\n  }\n}\nmeow last(xs litter[int], d int) int {\n  peek(xs) {\n    [] => d,\n    [x, ..rest] => last(rest, x)\n  }\n}\n",
		"meow test_sign() {\n  expect(sign(0), 0)\n  expect(sign(5), 1)\n  expect(count([4, 4, 4]), 3)\n  expect(last([1, 2, 3], 9), 3)\n  expect(last([], 9), 9)\n}\n")
	if strings.Contains(out, "replace return with nil") || !strings.Contains(out, "Survived: 0") {
		t.Errorf("want every mutant killed, the returned peeks included:\n%s", out)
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
