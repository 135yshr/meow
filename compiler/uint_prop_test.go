package compiler_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
)

// runPropsWith is runProps for a compiler of any dialect; file is the test
// file's name, whose extension says the dialect.
func runPropsWith(t *testing.T, c *compiler.Compiler, file, src string, env ...string) (out string, failed bool) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, file)
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "p.bin")
	if err := c.BuildTest(path, bin); err != nil {
		t.Fatalf("build failed: %v", err)
	}
	cmd := exec.Command(bin)
	cmd.Env = append(isolatedEnv(), env...)
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	return buf.String(), err != nil
}

// A property may take a UInt, and is run on values past the largest Int.
func TestPropTakesUInt(t *testing.T) {
	cases := []struct {
		name, file string
		c          *compiler.Compiler
		pass, fail string
	}{
		{"meow", "p_test.nyan", compiler.New(nil),
			"meow prop_uint_ok(x uint) {\n  judge(x >= 0u)\n}\n",
			"meow prop_uint_small(x uint, n int) {\n  judge(x < 10u)\n}\n"},
		{"whisker", "p_test.wsk", whiskerCompiler(),
			"fn propUintOk(x UInt) {\n  assert(x >= 0u)\n}\n",
			"fn propUintSmall(x UInt, n Int) {\n  assert(x < 10u)\n}\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, failed := runPropsWith(t, tc.c, tc.file, tc.pass)
			if failed || !strings.Contains(out, "(100 cases)") {
				t.Fatalf("should pass:\n%s", out)
			}
			out, failed = runPropsWith(t, tc.c, tc.file, tc.fail, "MEOW_PROP_SEED=42")
			if !failed || !regexp.MustCompile(`x = 10\b`).MatchString(out) {
				t.Fatalf("should fail and shrink x to 10:\n%s", out)
			}
		})
	}
}

// The edge phase reaches the largest UInt, which no Int can hold.
func TestPropMeetsTheLargestUInt(t *testing.T) {
	out, failed := runPropsWith(t, compiler.New(nil), "p_test.nyan",
		"meow prop_not_max(x uint) {\n  judge(x != 18446744073709551615u)\n}\n", "MEOW_PROP_SEED=1")
	if !failed || !strings.Contains(out, "x = 18446744073709551615") {
		t.Fatalf("the largest UInt should be generated:\n%s", out)
	}
}

// A seed example of a property may be a UInt literal.
func TestPropSeedUInt(t *testing.T) {
	out, failed := runPropsWith(t, compiler.New(nil), "p_test.nyan",
		"meow prop_seeded(x uint) {\n  seed(77u)\n  judge(x != 77u)\n}\n", "MEOW_PROP_SEED=1")
	if !failed || !strings.Contains(out, "falsified by an example") {
		t.Fatalf("the example 77u should fail first:\n%s", out)
	}
}

func fuzzUIntFile(t *testing.T, name, src string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// A fuzz target may take a UInt, and a seed 5u is a corpus entry.
func TestFuzzTakesUInt(t *testing.T) {
	cases := []struct {
		name, file string
		c          *compiler.Compiler
		src        string
	}{
		{"meow", "fuzz_u.nyan", compiler.New(nil),
			"meow fuzz_uint(x uint) {\n  seed(7u)\n  judge(x != 7u)\n}\n"},
		{"whisker", "fuzz_u.wsk", whiskerCompiler(),
			"fn fuzzUint(x UInt) {\n  seed(7u)\n  assert(x != 7u)\n}\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := fuzzUIntFile(t, tc.file, tc.src)
			var err error
			out := captureStdio(t, func() { err = tc.c.RunFuzz(path, fuzzTime) })
			if err == nil {
				t.Fatalf("the seed 7u should fail the target:\n%s", out)
			}
			if !strings.Contains(out, "x=7u") {
				t.Errorf("the report should name the input as 7u:\n%s", out)
			}
		})
	}
	path := fuzzUIntFile(t, "fuzz_ok.nyan", "meow fuzz_ok(x uint) {\n  seed(5u)\n  judge(x >= 0u)\n}\n")
	var err error
	out := captureStdio(t, func() { err = compiler.New(nil).RunFuzz(path, fuzzTime) })
	if err != nil {
		t.Fatalf("fuzz run failed: %v\n%s", err, out)
	}
}

func TestPropAndFuzzMessagesListUInt(t *testing.T) {
	_, err := compiler.New(nil).CompileTestToGo("meow prop_c(x basket) {\n judge(yarn)\n}\n", "p_test.nyan")
	if err == nil || !strings.Contains(err.Error(), "int, uint, float, string, bool or litter") {
		t.Errorf("prop message: %v", err)
	}
	_, _, _, err = compiler.New(nil).CompileFuzzToGo("meow fuzz_l(xs litter) {\n  seed([1, 2])\n}\n", "x_fuzz.nyan")
	if err == nil || !strings.Contains(err.Error(), "int, uint, float, string or bool") {
		t.Errorf("fuzz message: %v", err)
	}
	_, err = whiskerCompiler().CompileTestToGo("fn propX(x Dict[Int]) {\n  assert(true)\n}\n", "p_test.wsk")
	if err == nil || !strings.Contains(err.Error(), "Int, UInt, Float, String, Bool or List") {
		t.Errorf("whisker prop message: %v", err)
	}
}
