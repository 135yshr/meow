package compiler_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
)

// A result type written on a test function is the checker's error, found
// before any Go is built, whichever way the test file is compiled.
func TestATestFunctionWithAResultTypeIsACheckerError(t *testing.T) {
	cases := []struct {
		name string
		c    func() *compiler.Compiler
		file string
		src  string
		want string
	}{
		{"test", func() *compiler.Compiler { return compiler.New(nil) }, "a_test.nyan", "meow test_eq() bool {\n  1 == 2\n}\n", "test function test_eq returns nothing: state what it checks with judge"},
		{"prop", func() *compiler.Compiler { return compiler.New(nil) }, "a_test.nyan", "meow prop_small(n int) bool {\n  n != n\n}\n", "property function prop_small returns nothing"},
		{"whisker", whiskerCompiler, "a_test.wsk", "fn testEq() Bool {\n  1 == 2\n}\n", "test function testEq returns nothing: state what it checks with assert"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeFiles(t, map[string]string{tc.file: tc.src})
			err := tc.c().BuildTest(filepath.Join(dir, tc.file), filepath.Join(t.TempDir(), "t.bin"))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("BuildTest: got %v, want %q", err, tc.want)
			}
			if strings.Contains(err.Error(), "go build") {
				t.Errorf("the error comes from go build: %v", err)
			}
		})
	}
}

func TestAFuzzFunctionWithAResultTypeIsACheckerError(t *testing.T) {
	_, _, _, err := compiler.New(nil).CompileFuzzToGo("meow fuzz_x(n int) bool {\n  seed(1)\n  n != n\n}\n", "x_fuzz.nyan")
	if err == nil || !strings.Contains(err.Error(), "fuzz function fuzz_x returns nothing") {
		t.Errorf("got %v, want the checker's error", err)
	}
}

// A program that is not a test file may name a function test_ and give it a type.
func TestAResultTypeOnATestNamedFunctionOutsideATestFileIsAllowed(t *testing.T) {
	if _, err := compiler.New(nil).CompileToGo("meow test_eq() bool {\n  yarn\n}\nnya(test_eq())\n", "a.nyan"); err != nil {
		t.Errorf("got %v, want none", err)
	}
}
