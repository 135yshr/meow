package compiler_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func buildAndRun(t *testing.T, c *compiler.Compiler, path string, extraEnv ...string) (string, error) {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "t.bin")
	if err := c.BuildTest(path, bin); err != nil {
		return "", err
	}
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), extraEnv...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// 3-D07: errors in a test file are reported at the test file's own line, and
// errors in the companion at the companion's file and line.
func TestCompanionErrorPositions(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"math.nyan":      "meow add(a int, b int) int {\n  bring a + b\n}\n\n\n\n\n\n\n\nnyan bad = 1 + \"x\"\n",
		"math_test.nyan": "nab \"testing\"\nmeow test_ok() {\n  expect(1, 1)\n}\nnya(undefined_thing)\n",
	})
	_, err := buildAndRun(t, compiler.New(nil), filepath.Join(dir, "math_test.nyan"))
	if err == nil {
		t.Fatal("expected a compile error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "math_test.nyan:5:5") {
		t.Errorf("test-file error should be at math_test.nyan:5:5, got:\n%s", msg)
	}
	if !strings.Contains(msg, "math.nyan:11") {
		t.Errorf("companion error should be at math.nyan:11, got:\n%s", msg)
	}
}

// 3-D08: coverage includes the code under test, with positions per file.
func TestCompanionCoverage(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"m.nyan":      "meow used(x int) int {\n  bring x + 1\n}\nmeow unused(x int) int {\n  bring x + 2\n}\n",
		"m_test.nyan": "nab \"testing\"\nmeow test_used() {\n  expect(used(1), 2)\n}\n",
	})
	profile := filepath.Join(dir, "cover.out")
	c := compiler.New(nil)
	c.EnableCoverage(profile)
	if _, err := buildAndRun(t, c, filepath.Join(dir, "m_test.nyan"), "MEOW_COVERPROFILE="+profile); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	if !strings.Contains(got, "m.nyan:2.") || !strings.Contains(got, "m.nyan:5.") {
		t.Errorf("profile should cover m.nyan statements:\n%s", got)
	}
	if !strings.Contains(got, "m.nyan:5.3,5.4 1 0") {
		t.Errorf("unused function body should be recorded as not hit:\n%s", got)
	}
}

// 3-D05 / 3-D06: a catwalk_ function without an Output block is an error, a bare
// "#" is an empty line, and an empty Output block means no output.
func TestCatwalkOutputBlocks(t *testing.T) {
	c := compiler.New(nil)

	dir := writeFiles(t, map[string]string{
		"a_test.nyan": "meow catwalk_misplaced() {\n  nya(\"x\")\n}\n# Output:\n# x\n",
	})
	_, err := buildAndRun(t, c, filepath.Join(dir, "a_test.nyan"))
	if err == nil || !strings.Contains(err.Error(), "has no # Output: block") {
		t.Errorf("want missing-Output error, got %v", err)
	}

	dir = writeFiles(t, map[string]string{
		"b_test.nyan": "meow catwalk_blank() {\n  nya(\"a\")\n  nya(\"\")\n  nya(\"b\")\n  # Output:\n  # a\n  #\n  # b\n}\n" +
			"meow catwalk_silent() {\n  nyan x = 1\n  # Output:\n}\n",
	})
	out, err := buildAndRun(t, c, filepath.Join(dir, "b_test.nyan"))
	if err != nil {
		t.Fatalf("catwalk should pass: %v\n%s", err, out)
	}
	if !strings.Contains(out, "PASS: catwalk_blank") || !strings.Contains(out, "PASS: catwalk_silent") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

// 3-D21: a fuzz parameter that cannot be fuzzed is refused up front.
func TestFuzzRefusesUnfuzzableParameter(t *testing.T) {
	src := "meow fuzz_list(xs litter) {\n  seed([1, 2])\n}\n"
	_, _, _, err := compiler.New(nil).CompileFuzzToGo(src, "x_fuzz.nyan")
	if err == nil || !strings.Contains(err.Error(), "cannot be fuzzed") {
		t.Errorf("want a cannot-be-fuzzed error, got %v", err)
	}
}

func whiskerCompiler() *compiler.Compiler {
	c := compiler.New(nil)
	c.SetDialect(dialect.Whisker)
	return c
}

// In Whisker the output-comparing test is example_: a bare "//" is an empty
// line, and an empty Output block means no output.
func TestWhiskerExampleOutputBlocks(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"a_test.wsk": "fn example_blank() {\n  print(\"a\")\n  print(\"\")\n  print(\"b\")\n  // Output:\n  // a\n  //\n  // b\n}\n" +
			"fn example_silent() {\n  x := 1\n  // Output:\n}\n",
	})
	out, err := buildAndRun(t, whiskerCompiler(), filepath.Join(dir, "a_test.wsk"))
	if err != nil {
		t.Fatalf("example_ should pass: %v\n%s", err, out)
	}
	if !strings.Contains(out, "PASS: example_blank") || !strings.Contains(out, "PASS: example_silent") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

// An example_ function with no Output block is treated as a catwalk_ one is.
func TestWhiskerExampleWithoutOutputBlock(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"a_test.wsk": "fn example_misplaced() {\n  print(\"x\")\n}\n// Output:\n// x\n",
	})
	_, err := buildAndRun(t, whiskerCompiler(), filepath.Join(dir, "a_test.wsk"))
	if err == nil || !strings.Contains(err.Error(), "has no // Output: block") {
		t.Errorf("want missing-Output error, got %v", err)
	}
	if err != nil && strings.Contains(err.Error(), "catwalk") {
		t.Errorf("Whisker's error must not say catwalk: %v", err)
	}
}

// Whisker keeps no migration period: a catwalk_ function is an error that
// says to rename it, not a function that silently goes unrun.
func TestWhiskerCatwalkFunctionIsAnError(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"a_test.wsk": "effect fn catwalk_greeting() {\n  print(\"hi\")\n  // Output:\n  // hi\n}\n",
	})
	_, err := buildAndRun(t, whiskerCompiler(), filepath.Join(dir, "a_test.wsk"))
	if err == nil {
		t.Fatal("want an error for catwalk_greeting in a Whisker test file")
	}
	if !strings.Contains(err.Error(), "rename it to example_greeting") {
		t.Errorf("error should say to rename it to example_greeting, got %v", err)
	}
}

// In meow, example_ is an ordinary function: it is not an output test, so it
// is neither run nor held to an Output block.
func TestMeowExampleFunctionIsNotAnOutputTest(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"a_test.nyan": "pounce meow example_greeting() {\n  nya(\"hi\")\n}\n" +
			"meow test_ok() {\n  judge(yarn)\n}\n",
	})
	out, err := buildAndRun(t, compiler.New(nil), filepath.Join(dir, "a_test.nyan"))
	if err != nil {
		t.Fatalf("example_ should be an ordinary function in meow: %v\n%s", err, out)
	}
	if strings.Contains(out, "example_greeting") || strings.Contains(out, "hi") {
		t.Errorf("example_greeting must not be run in meow:\n%s", out)
	}
}
