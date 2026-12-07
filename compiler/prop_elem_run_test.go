package compiler_test

import (
	"strings"
	"testing"
)

// A litter[string] parameter is given lists of strings, and a failing input
// shrinks to a list of one empty string, not to a list of ints.
func TestPropListOfStringIsRunOnStrings(t *testing.T) {
	out, failed := runProps(t, "meow prop_a(xs litter[string]) {\n  nya(xs)\n  judge(yarn)\n}\n", "MEOW_PROP_SEED=3")
	if failed || !strings.Contains(out, `"`) {
		t.Fatalf("should pass and print strings:\n%s", out)
	}
	if strings.Contains(out, "9223372036854775807") {
		t.Fatalf("an Int was generated:\n%s", out)
	}
	out, failed = runProps(t, "meow prop_b(xs litter[string]) {\n  judge(len(xs) == 0)\n}\n", "MEOW_PROP_SEED=3")
	if !failed || !strings.Contains(out, "xs = []\n") {
		t.Fatalf("should fail and shrink to one empty string (printed []):\n%s", out)
	}
}

func TestPropListOfOtherElementTypes(t *testing.T) {
	cases := map[string]struct{ src, want string }{
		"uint":  {"meow prop_a(xs litter[uint]) {\n  nya(xs)\n  judge(yarn)\n}\n", "18446744073709551615"},
		"float": {"meow prop_a(xs litter[float]) {\n  nya(xs)\n  judge(yarn)\n}\n", "."},
		"bool":  {"meow prop_a(xs litter[bool]) {\n  nya(xs)\n  judge(yarn)\n}\n", "true"},
		"nest":  {"meow prop_a(xs litter[litter[int]]) {\n  nya(xs)\n  judge(yarn)\n}\n", "[["},
		"bare":  {"meow prop_a(xs litter) {\n  nya(xs)\n  judge(yarn)\n}\n", "9223372036854775807"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			out, failed := runProps(t, tc.src, "MEOW_PROP_SEED=1")
			if failed || !strings.Contains(out, tc.want) {
				t.Fatalf("want output containing %q:\n%s", tc.want, out)
			}
		})
	}
}

func TestPropWhiskerListOfUInt(t *testing.T) {
	out, failed := runPropsWith(t, whiskerCompiler(), "p_test.wsk",
		"fn propA(xs List[UInt]) {\n  print(xs)\n  assert(true)\n}\n", "MEOW_PROP_SEED=1")
	if failed || !strings.Contains(out, "18446744073709551615") {
		t.Fatalf("should reach the largest UInt in a list:\n%s", out)
	}
}

// The contract check of a function uses the same generators.
func TestContractOfListOfStringParam(t *testing.T) {
	out, failed := runWithCompanion(t, `
meow same(xs litter[string]) litter[string]
  vow len(prey) == 0
{
  xs
}
`, anyTest, "MEOW_PROP_SEED=3")
	if !failed || !strings.Contains(out, "[]") {
		t.Errorf("failed=%v, want a counter-example [\"\"]:\n%s", failed, out)
	}
}
