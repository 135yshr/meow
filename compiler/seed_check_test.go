package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

// A seed of the wrong type used to reach the Go compiler as a build error
// (`mismatched type in call to (*testing.F).Add`), and only under `-fuzz`. It
// is a compile error now, found by `meow test` as well, that says how to write
// the number the parameter wants.
func TestASeedOfAnotherNumberTypeIsACompileErrorWithoutFuzz(t *testing.T) {
	for name, tc := range map[string]struct{ src, want string }{
		"uint gets int":  {"meow fuzz_a(x uint) {\n  seed(7)\n}\n", "write 7u"},
		"int gets uint":  {"meow fuzz_a(x int) {\n  seed(7u)\n}\n", "write 7"},
		"float gets int": {"meow fuzz_a(x float) {\n  seed(7)\n}\n", "write 7.0"},
		"int gets float": {"meow fuzz_a(x int) {\n  seed(7.0)\n}\n", "write 7"},
		"prop uint":      {"meow prop_a(x uint) {\n  seed(7)\n  judge(yarn)\n}\n", "write 7u"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := compiler.New(nil).CompileTestToGo(tc.src, "s_test.nyan")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("CompileTestToGo: got %v, want %q", err, tc.want)
			}
			if !strings.Contains(err.Error(), "s_test.nyan:2:") || !strings.Contains(err.Error(), "Hiss!") {
				t.Errorf("error %q should carry its position and open with Hiss!", err)
			}
			if strings.HasPrefix(tc.src, "meow fuzz") {
				if _, _, _, err := compiler.New(nil).CompileFuzzToGo(tc.src, "s_fuzz.nyan"); err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("CompileFuzzToGo: got %v, want %q", err, tc.want)
				}
			}
		})
	}
}

func TestWhiskerSeedErrorsAreInWhiskersVoice(t *testing.T) {
	for name, tc := range map[string]struct{ src, want string }{
		"uint gets int":  {"fn fuzzA(x UInt) {\n  seed(7)\n}\n", "write 7u"},
		"float gets int": {"fn fuzzA(x Float) {\n  seed(7)\n}\n", "write 7.0"},
		"not a literal":  {"fn fuzzA(x Int) {\n  seed(1 + 2)\n}\n", "must be a literal"},
		"litter":         {"fn fuzzA(xs List[Int]) {\n  assert(true)\n}\n", "cannot be fuzzed"},
		"count":          {"fn propA(x Int) {\n  seed(1, 2)\n  assert(true)\n}\n", "seed 1 has 2 values"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := whiskerCompiler().CompileTestToGo(tc.src, "s_test.wsk")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			said := dialect.Whisker.Say(err.Error())
			if !strings.Contains(said, "s_test.wsk:") || !strings.Contains(said, "error:") || strings.Contains(said, "Hiss!") {
				t.Errorf("said %q, want Whisker's error: with a position", said)
			}
		})
	}
}

// A fuzz seed that is not a literal used to become 0 without a word.
func TestAFuzzSeedThatIsNotALiteralIsACompileError(t *testing.T) {
	for name, src := range map[string]string{
		"a name":     "nyan x = 1\nmeow fuzz_a(n int) {\n  seed(x)\n}\n",
		"arithmetic": "meow fuzz_a(n int) {\n  seed(1 + 2)\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, _, err := compiler.New(nil).CompileFuzzToGo(src, "s_fuzz.nyan"); err == nil || !strings.Contains(err.Error(), "must be a literal") {
				t.Errorf("got %v", err)
			}
		})
	}
}

// A prop seed may be an expression, as it always could.
func TestAPropSeedMayStillBeAnExpression(t *testing.T) {
	src := "meow prop_a(x int) {\n  seed(1 + 2)\n  judge(yarn)\n}\n"
	if _, err := compiler.New(nil).CompileTestToGo(src, "s_test.nyan"); err != nil {
		t.Errorf("got %v", err)
	}
}

// Seeds of the right types give the Go fuzz corpus entries of the right Go types.
func TestFuzzSeedsOfTheRightTypesBecomeCorpusEntries(t *testing.T) {
	src := "meow fuzz_a(i int, u uint, f float, s string, b bool) {\n  seed(-3, 7u, 1.5, \"a\", yarn)\n  judge(yarn)\n}\n"
	_, tests, _, err := compiler.New(nil).CompileFuzzToGo(src, "s_fuzz.nyan")
	if err != nil {
		t.Fatal(err)
	}
	if want := `f.Add(int64(-3), uint64(7), float64(1.5), "a", true)`; !strings.Contains(tests, want) {
		t.Errorf("generated Go has no %s:\n%s", want, tests)
	}
}
