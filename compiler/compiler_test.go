package compiler_test

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
)

var update = flag.Bool("update", false, "update golden files")

func TestGoldenFiles(t *testing.T) {
	entries, err := filepath.Glob(filepath.Join("..", "testdata", "*.nyan"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("no test data files found")
	}

	c := compiler.New(nil)

	for _, nyanFile := range entries {
		base := filepath.Base(nyanFile)
		if strings.HasSuffix(base, "_test.nyan") {
			continue
		}
		name := strings.TrimSuffix(base, ".nyan")
		t.Run(name, func(t *testing.T) {
			goldenFile := strings.TrimSuffix(nyanFile, ".nyan") + ".golden"

			// Compile to binary
			tmpBin, err := os.CreateTemp("", "meow-test-*")
			if err != nil {
				t.Fatal(err)
			}
			tmpBin.Close()
			defer os.Remove(tmpBin.Name())

			if err = c.Build(nyanFile, tmpBin.Name()); err != nil {
				t.Fatalf("build failed: %v", err)
			}

			// Run binary and capture output
			cmd := exec.Command(tmpBin.Name())
			var stdout bytes.Buffer
			cmd.Stdout = &stdout
			if err = cmd.Run(); err != nil {
				t.Fatalf("run failed: %v", err)
			}

			got := stdout.String()

			if *update {
				if err = os.WriteFile(goldenFile, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}

			want, err := os.ReadFile(goldenFile)
			if err != nil {
				t.Fatalf("cannot read golden file: %v", err)
			}

			if got != string(want) {
				t.Errorf("output mismatch:\ngot:\n%s\nwant:\n%s", got, string(want))
			}
		})
	}
}

func TestGoldenTestFiles(t *testing.T) {
	entries, err := filepath.Glob(filepath.Join("..", "testdata", "*_test.nyan"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Skip("no test data files found")
	}

	c := compiler.New(nil)

	for _, nyanFile := range entries {
		name := strings.TrimSuffix(filepath.Base(nyanFile), ".nyan")
		t.Run(name, func(t *testing.T) {
			goldenFile := strings.TrimSuffix(nyanFile, ".nyan") + ".golden"

			tmpBin, err := os.CreateTemp("", "meow-test-golden-*")
			if err != nil {
				t.Fatal(err)
			}
			tmpBin.Close()
			defer os.Remove(tmpBin.Name())

			if err = c.BuildTest(nyanFile, tmpBin.Name()); err != nil {
				t.Fatalf("build failed: %v", err)
			}

			cmd := exec.Command(tmpBin.Name())
			var stdout bytes.Buffer
			cmd.Stdout = &stdout
			if err = cmd.Run(); err != nil {
				t.Fatalf("run failed: %v", err)
			}

			got := stdout.String()

			if *update {
				if err = os.WriteFile(goldenFile, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}

			want, err := os.ReadFile(goldenFile)
			if err != nil {
				t.Fatalf("cannot read golden file: %v", err)
			}

			if got != string(want) {
				t.Errorf("output mismatch:\ngot:\n%s\nwant:\n%s", got, string(want))
			}
		})
	}
}

// MEOW_STRICT_EFFECTS=1 turns the effect rules on, so a function that is not
// marked pounce cannot print; without it the same program compiles.
func TestStrictEffectsFromTheEnvironment(t *testing.T) {
	const src = "meow f(x int) int {\n  nya(x)\n  bring x\n}\nf(1)\n"
	t.Setenv(compiler.StrictEffectsEnv, "")
	if _, err := compiler.New(nil).CompileToGo(src, "e.nyan"); err != nil {
		t.Fatalf("effects are off by default, got: %v", err)
	}
	t.Setenv(compiler.StrictEffectsEnv, "1")
	_, err := compiler.New(nil).CompileToGo(src, "e.nyan")
	if err == nil || !strings.Contains(err.Error(), "function f is pure, so it cannot call nya") {
		t.Fatalf("expected an effect error, got: %v", err)
	}
	const marked = "pounce meow f(x int) int {\n  nya(x)\n  bring x\n}\nf(1)\n"
	if _, err := compiler.New(nil).CompileToGo(marked, "e.nyan"); err != nil {
		t.Fatalf("a pounce function may print, got: %v", err)
	}
}

func TestParseErrors(t *testing.T) {
	c := compiler.New(nil)
	_, err := c.CompileToGo(`nyan = 42`, "bad.nyan")
	if err == nil {
		t.Fatal("expected error for bad syntax")
	}
	if !strings.Contains(err.Error(), "Hiss!") {
		t.Errorf("expected cat-themed error, got: %s", err)
	}
}

// A program's exit status is how it tells a shell, cron or a CI step what it
// found, so it has to survive being compiled and run. The golden files cannot
// cover this: their harness treats a non-zero status as a failed run.
func TestScramSetsTheExitStatus(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   int
	}{
		{"a status", "nya(\"checked\")\nscram(3)\n", 3},
		{"success", "nya(\"checked\")\nscram(0)\n", 0},
		{"no argument means success", "scram()\n", 0},
		// Reaching the end is success, the same as a process that ran out of
		// statements.
		{"never scrammed", "nya(\"checked\")\n", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runSource(t, tt.source); got != tt.want {
				t.Errorf("exited with %d, want %d", got, tt.want)
			}
		})
	}
}

// What follows scram must not run: a check that decided it is done has decided.
func TestScramStopsTheProgram(t *testing.T) {
	dir := t.TempDir()
	nyanPath := filepath.Join(dir, "prog.nyan")
	source := "nya(\"before\")\nscram(0)\nnya(\"after\")\n"
	if err := os.WriteFile(nyanPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	binPath := filepath.Join(dir, "prog")
	if err := compiler.New(nil).Build(nyanPath, binPath); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	out, err := exec.Command(binPath).Output()
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}

	if string(out) != "before\n" {
		t.Errorf("got %q, want %q", string(out), "before\n")
	}
}

// env.haul reads what the program was started with, so a program can be told
// what to work on rather than having it written into its source.
func TestHaulReadsTheCommandLine(t *testing.T) {
	dir := t.TempDir()
	nyanPath := filepath.Join(dir, "prog.nyan")
	source := "nab \"env\"\neach(env.haul(), paw(a) { nya(a) })\n"
	if err := os.WriteFile(nyanPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	binPath := filepath.Join(dir, "prog")
	if err := compiler.New(nil).Build(nyanPath, binPath); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	// -v among them because a program is entitled to its own flags.
	out, err := exec.Command(binPath, "--target", "https://example.test", "-v").Output()
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}

	want := "--target\nhttps://example.test\n-v\n"
	if string(out) != want {
		t.Errorf("got %q, want %q", string(out), want)
	}
}

// runSource builds source and reports the status the program exited with.
func runSource(t *testing.T, source string) int {
	t.Helper()
	dir := t.TempDir()
	nyanPath := filepath.Join(dir, "prog.nyan")
	if err := os.WriteFile(nyanPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	binPath := filepath.Join(dir, "prog")
	if err := compiler.New(nil).Build(nyanPath, binPath); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	cmd := exec.Command(binPath)
	err := cmd.Run()
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode()
	}
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	return 0
}

// Run is what `meow run` calls, and it is the piece that hands the program its
// arguments and reports back the status it ended on. Running the binary
// directly, as the tests above do, would leave both untested.
func TestRunForwardsArgumentsAndReportsTheStatus(t *testing.T) {
	dir := t.TempDir()
	nyanPath := filepath.Join(dir, "prog.nyan")
	// Ends on the number of arguments it was handed, so one run proves both
	// that they arrived and that the status came back.
	source := "nab \"env\"\nscram(len(env.haul()))\n"
	if err := os.WriteFile(nyanPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	err := compiler.New(nil).Run(nyanPath, "--target", "https://example.test", "-v")

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("got %v, want an exit status", err)
	}
	if exitErr.ExitCode() != 3 {
		t.Errorf("exited with %d, want 3", exitErr.ExitCode())
	}
}

// A program that ends well is not an error, so nothing is reported.
func TestRunReportsNoErrorWhenTheProgramSucceeds(t *testing.T) {
	dir := t.TempDir()
	nyanPath := filepath.Join(dir, "prog.nyan")
	if err := os.WriteFile(nyanPath, []byte("scram(0)\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := compiler.New(nil).Run(nyanPath); err != nil {
		t.Errorf("got %v, want no error", err)
	}
}

// A fully typed function returns a native Go type and cannot pass a Furball
// back, so a refused status is raised there rather than dropped. Emitting a
// bare call left the program running as if nothing had been asked: this printed
// 7 and succeeded.
func TestScramRefusedInsideATypedFunction(t *testing.T) {
	dir := t.TempDir()
	nyanPath := filepath.Join(dir, "prog.nyan")
	source := "meow f() int {\n  scram(300)\n  bring 7\n}\nnya(to_string(f()))\n"
	if err := os.WriteFile(nyanPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	binPath := filepath.Join(dir, "prog")
	if err := compiler.New(nil).Build(nyanPath, binPath); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	out, err := exec.Command(binPath).CombinedOutput()

	if _, ok := errors.AsType[*exec.ExitError](err); !ok {
		t.Fatalf("got %v and output %q, want a failure", err, string(out))
	}
	if !strings.Contains(string(out), "0 to 255") {
		t.Errorf("output %q, want the reason the status was refused", string(out))
	}
}

// A failure says what went wrong; without a position it does not say where, and
// finding which of two hundred lines asked for that number is the reader's
// problem. The golden harness cannot cover this: it captures stdout, and a
// failure is reported on stderr.
func TestAFailureSaysWhereItHappened(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			"a runtime failure at the top level",
			"nya(\"starting\")\nnyan zero = 0\nnya(to_string(1 / zero))\n",
			"prog.nyan:3:1: Hiss! Division by zero, nya~",
		},
		{
			// Inside a fully typed function, where failure travels as a panic
			// rather than as a value.
			"a failure inside a typed function",
			"meow ratio(a int, b int) float | furball {\n  sniff (b == 0) {\n    bring hiss(\"cannot divide by zero\")\n  }\n  bring to_float(a) / to_float(b)\n}\nnya(to_string(ratio(1, 0)?))\n",
			"prog.nyan:3:5: Hiss! cannot divide by zero",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			nyanPath := filepath.Join(dir, "prog.nyan")
			if err := os.WriteFile(nyanPath, []byte(tt.source), 0o644); err != nil {
				t.Fatal(err)
			}
			binPath := filepath.Join(dir, "prog")
			if err := compiler.New(nil).Build(nyanPath, binPath); err != nil {
				t.Fatalf("build failed: %v", err)
			}

			cmd := exec.Command(binPath)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			if err := cmd.Run(); err == nil {
				t.Fatal("expected the program to fail")
			}

			// The path is the temporary directory's, so only the file name and
			// position are compared.
			got := strings.TrimSpace(stderr.String())
			if !strings.HasSuffix(got, tt.want) {
				t.Errorf("got %q, want it to end with %q", got, tt.want)
			}
		})
	}
}

// A call that comes back must leave the program where the call was made, and a
// call that fails must not. Both are checked here because the position is a
// single note the runtime keeps, and a call is what can leave it stale.
func TestAFailureIsBlamedOnTheRightLine(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			// The call succeeds; the failure is in the next argument.
			"after a call that succeeded",
			"meow ok(n int) int {\n  nyan doubled = n * 2\n  bring doubled\n}\nnya(\"starting\")\nnya(to_string(ok(1)), to_string(1 / 0))\n",
			"prog.nyan:6:1: Hiss! Division by zero, nya~",
		},
		{
			// The failure is inside the call, so that is the line to report.
			"inside a call",
			"meow bad(s string) float | furball {\n  nya(\"converting\")\n  bring to_float(s)?\n}\nnya(bad(\"nope\")?)\n",
			"prog.nyan:3:3: Hiss! Cannot read \"nope\" as a Float, nya~",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			nyanPath := filepath.Join(dir, "prog.nyan")
			if err := os.WriteFile(nyanPath, []byte(tt.source), 0o644); err != nil {
				t.Fatal(err)
			}
			binPath := filepath.Join(dir, "prog")
			if err := compiler.New(nil).Build(nyanPath, binPath); err != nil {
				t.Fatalf("build failed: %v", err)
			}

			cmd := exec.Command(binPath)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			if err := cmd.Run(); err == nil {
				t.Fatal("expected the program to fail")
			}

			if got := strings.TrimSpace(stderr.String()); !strings.HasSuffix(got, tt.want) {
				t.Errorf("got %q, want it to end with %q", got, tt.want)
			}
		})
	}
}

// Only a test binary that really ran is allowed to be quiet about its failure,
// because only it has already named the tests it failed. A binary that never
// started fails with something that is not an exit status at all, and wrapping
// that as though the tests had run left `meow test` with nothing to say.
func TestRunTestMarksOnlyABinaryThatRan(t *testing.T) {
	dir := t.TempDir()

	failing := filepath.Join(dir, "failing_test.nyan")
	if err := os.WriteFile(failing, []byte("meow test_math() {\n  expect(1 + 1, 3)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := compiler.New(nil).RunTest(failing)

	var ran *compiler.TestsFailed
	if !errors.As(err, &ran) {
		t.Fatalf("got %T (%v), want the tests to be marked as having run", err, err)
	}
	// What it carries is an exit status, and nothing else ever should be.
	if _, ok := errors.AsType[*exec.ExitError](err); !ok {
		t.Errorf("got %T underneath, want an exit status", ran.Err)
	}

	passing := filepath.Join(dir, "passing_test.nyan")
	if err := os.WriteFile(passing, []byte("meow test_math() {\n  expect(1 + 1, 2)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := compiler.New(nil).RunTest(passing); err != nil {
		t.Errorf("got %v, want no error", err)
	}
}

// A build holds one version of a module, so one path pinned to two versions
// is a mistake rather than a choice. Keeping whichever came last would build
// something the program did not ask for.
func TestAPathPinnedTwoWaysIsRefused(t *testing.T) {
	c := compiler.New(nil)

	_, err := c.CompileToGo(
		"nab go \"net/url@v1.2.3\"\nnab go \"net/url@v1.3.0\" tag u\nnya(1)",
		"pinned.nyan")

	if err == nil {
		t.Fatal("got no error, want one about the two versions")
	}
	for _, want := range []string{"net/url", "v1.2.3", "v1.3.0"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("says %q, want it to name %q", err, want)
		}
	}
}

// The same version written twice is agreement rather than conflict.
func TestAPathPinnedTheSameWayTwiceIsFine(t *testing.T) {
	c := compiler.New(nil)

	if _, err := c.CompileToGo(
		"nab go \"net/url@v1.2.3\"\nnab go \"net/url@v1.2.3\" tag u\nnya(1)",
		"pinned.nyan"); err != nil {
		t.Errorf("got %v, want no error", err)
	}
}

// The aws package was removed once `nab go` could reach the SDK directly. A
// program that used it should be told where its package went rather than only
// that the name means nothing.
func TestAPackageMeowDoesNotHaveSaysWhatThereIs(t *testing.T) {
	c := compiler.New(nil)

	_, err := c.CompileToGo("nab \"aws\"\nnya(1)", "old.nyan")

	if err == nil {
		t.Fatal("got no error, want one about the package")
	}
	said := err.Error()
	if !strings.Contains(said, `"aws"`) {
		t.Errorf("says %q, want it to name what was asked for", said)
	}
	if !strings.Contains(said, "nab go") {
		t.Errorf("says %q, want it to point at nab go", said)
	}

	// The list of what there is has to be read apart from the name asked for,
	// which supplies an "aws" of its own — checking the whole message for one
	// would pass even with aws still on the list.
	after, found := strings.CutPrefix(said[strings.Index(said, "—")+len("—"):], " it has ")
	if !found {
		t.Fatalf("says %q, want it to say what there is", said)
	}
	list, _, found := strings.Cut(after, ".")
	if !found {
		t.Fatalf("says %q, want the list to end", said)
	}
	if strings.Contains(list, "aws") {
		t.Errorf("the list is %q, want aws gone from it", list)
	}
	for _, want := range []string{"clock", "env", "file", "http", "json", "random", "testing"} {
		if !strings.Contains(list, want) {
			t.Errorf("the list is %q, want %q on it", list, want)
		}
	}
}

// Calling a builtin with the wrong number of arguments used to reach the Go
// compiler, which answered `not enough arguments in call to meow.Lower` — a
// function the program never wrote, at a line of a file it cannot see. The
// playground meanwhile counted the arguments itself and answered with a
// Furball `~>` could catch, so the same program was a build failure on one
// backend and a recoverable value on the other (#155). Counted by the checker,
// it is refused in Meow's own words before either backend is handed it.
func TestABuiltinCalledWithTheWrongNumberOfArgumentsIsRefusedInMeowsWords(t *testing.T) {
	c := compiler.New(nil)

	_, err := c.CompileToGo(`nya(lower() ~> "x")`, "wrong.nyan")

	if err == nil {
		t.Fatal("got no error, want one about the number of arguments")
	}
	said := err.Error()
	if !strings.Contains(said, "lower requires 1 argument(s), got 0") {
		t.Errorf("says %q, want it to say what lower takes and what it got", said)
	}
	if strings.Contains(said, "meow.Lower") {
		t.Errorf("says %q, want it to name lower rather than the Go function", said)
	}
	if !strings.Contains(said, "wrong.nyan:1:5") {
		t.Errorf("says %q, want the position of the call in the .nyan file", said)
	}
}

// A pipe hands the builtin on its right the value on its left, so that value
// counts: `|=| round` reaches round with one argument where it wants two. This
// used to be `not enough arguments in call to meow.Round` for the same reason.
func TestAPipeIntoABuiltinWantingMoreIsRefused(t *testing.T) {
	c := compiler.New(nil)

	_, err := c.CompileToGo(`nya(3.14159 |=| round)`, "wrong.nyan")

	if err == nil {
		t.Fatal("got no error, want one about the number of arguments")
	}
	if said := err.Error(); !strings.Contains(said, "round requires 2 argument(s), got 1") {
		t.Errorf("says %q, want it to count the piped value", said)
	}
}

// And the form the tutorial teaches still compiles: the piped value is the
// argument lick is missing, not one too many.
func TestAPipedChainStillCompiles(t *testing.T) {
	c := compiler.New(nil)

	src := "[1, 2, 3]\n  |=| picky(paw(x) { x % 2 == 0 })\n  |=| lick(paw(x) { x * x })\n  |=| nya"
	if _, err := c.CompileToGo(src, "chain.nyan"); err != nil {
		t.Errorf("got %v, want the chain to compile", err)
	}
}
