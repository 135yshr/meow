package compiler_test

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/135yshr/meow/compiler"
)

// meow test works on UInt: an assertion compares two, and a mutant of a UInt
// function still builds (a UInt literal is left as it is, an operator swaps).
func TestUIntInMeowTestAndMutation(t *testing.T) {
	src := writeSrc(t, "m.nyan", "meow twice(x uint) uint {\n  bring x * 2u + 0u\n}\n")
	test := writeSrc(t, "m_test.nyan", "meow test_twice() {\n  expect(twice(2u), 4u)\n  judge(twice(3u) > 5u)\n}\n")
	if err := compiler.New(nil).RunMutationTest(src, []string{test}); err != nil {
		t.Errorf("mutation run: %v", err)
	}
	bin := filepath.Join(t.TempDir(), "t")
	prog := "meow add1(x uint) uint {\n  bring x + 1u\n}\nmeow test_add1() {\n  expect(add1(18446744073709551614u), 18446744073709551615u)\n}\n"
	if err := compiler.New(nil).BuildTest(writeSrc(t, "u_test.nyan", prog), bin); err != nil {
		t.Fatalf("build test: %v", err)
	}
	if out, err := exec.Command(bin).CombinedOutput(); err != nil {
		t.Errorf("run: %v\n%s", err, out)
	}
}
