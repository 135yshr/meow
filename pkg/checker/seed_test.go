package checker_test

import (
	"strings"
	"testing"
)

// A seed is an example the test runner uses before it makes inputs of its own,
// so each value has to be the type of the parameter it stands for. Int, UInt and
// Float are never mixed, here as everywhere, so a seed that is off by one of
// them is an error that says how to write the one the parameter wants.
func TestASeedOfAnotherNumberTypeIsRefusedWithTheRightSpelling(t *testing.T) {
	for name, tc := range map[string]struct{ src, want string }{
		"fuzz uint gets int":     {"meow fuzz_a(x uint) {\n  seed(7)\n}\n", "write 7u"},
		"fuzz int gets uint":     {"meow fuzz_a(x int) {\n  seed(7u)\n}\n", "write 7"},
		"fuzz float gets int":    {"meow fuzz_a(x float) {\n  seed(7)\n}\n", "write 7.0"},
		"fuzz int gets float":    {"meow fuzz_a(x int) {\n  seed(7.0)\n}\n", "write 7"},
		"fuzz negative float":    {"meow fuzz_a(x float) {\n  seed(-3)\n}\n", "write -3.0"},
		"prop uint gets int":     {"meow prop_a(x uint) {\n  seed(7)\n  judge(yarn)\n}\n", "write 7u"},
		"prop int gets uint":     {"meow prop_a(x int) {\n  seed(7u)\n  judge(yarn)\n}\n", "write 7"},
		"prop float gets int":    {"meow prop_a(x float) {\n  seed(7)\n  judge(yarn)\n}\n", "write 7.0"},
		"prop int gets float":    {"meow prop_a(x int) {\n  seed(7.0)\n  judge(yarn)\n}\n", "write 7"},
		"second value":           {"meow fuzz_a(s string, x uint) {\n  seed(\"a\", 7)\n}\n", "write 7u"},
		"second seed is counted": {"meow fuzz_a(x uint) {\n  seed(1u)\n  seed(7)\n}\n", "seed 2"},
	} {
		_, errs := check(t, tc.src)
		got := messages(errs)
		if !strings.Contains(got, tc.want) {
			t.Errorf("%s: errors %q, want %q", name, got, tc.want)
		}
		if len(errs) != 1 {
			t.Errorf("%s: %d errors, want 1: %q", name, len(errs), got)
		}
	}
}

func TestASeedOfAnotherTypeIsAnOrdinaryMismatch(t *testing.T) {
	for name, src := range map[string]string{
		"fuzz string gets int":  "meow fuzz_a(s string) {\n  seed(1)\n}\n",
		"fuzz bool gets string": "meow fuzz_a(b bool) {\n  seed(\"a\")\n}\n",
		"prop string gets bool": "meow prop_a(s string) {\n  seed(yarn)\n  judge(yarn)\n}\n",
		"prop litter gets int":  "meow prop_a(xs litter) {\n  seed(1)\n  judge(yarn)\n}\n",
	} {
		_, errs := check(t, src)
		got := messages(errs)
		if !strings.Contains(got, "seed 1 of") || strings.Contains(got, "write ") {
			t.Errorf("%s: errors %q, want a plain mismatch with no spelling to suggest", name, got)
		}
	}
}

func TestASeedOfTheRightTypeIsAccepted(t *testing.T) {
	for name, src := range map[string]string{
		"negative int":     "meow fuzz_a(x int) {\n  seed(-3)\n}\n",
		"uint":             "meow fuzz_a(x uint) {\n  seed(7u)\n}\n",
		"float":            "meow fuzz_a(x float) {\n  seed(1.5)\n}\n",
		"negative float":   "meow fuzz_a(x float) {\n  seed(-1.5)\n}\n",
		"string":           "meow fuzz_a(s string) {\n  seed(\"a\")\n}\n",
		"bool":             "meow fuzz_a(b bool) {\n  seed(yarn)\n  seed(hairball)\n}\n",
		"several":          "meow fuzz_a(a int, s string, f float) {\n  seed(1, \"x\", 2.5)\n  seed(-1, \"\", 0.0)\n}\n",
		"prop list":        "meow prop_a(xs litter) {\n  seed([1, 2, 3])\n  judge(yarn)\n}\n",
		"prop empty":       "meow prop_a(xs litter) {\n  seed([])\n  judge(yarn)\n}\n",
		"prop uint":        "meow prop_a(x uint) {\n  seed(7u)\n  judge(yarn)\n}\n",
		"not a test":       "pounce meow helper(x uint) {\n  seed(7)\n}\n",
		"seed then lambda": "meow fuzz_a(x int) {\n  seed(1)\n  nyan f = paw(y) { y }\n}\n",
	} {
		if _, errs := check(t, src); len(errs) > 0 {
			t.Errorf("%s: errors %q, want none", name, messages(errs))
		}
	}
}

// A fuzz seed becomes an entry of Go's fuzz corpus, whose value has to be known
// before the fuzzer starts, so it is a literal. It used to turn into 0 without a
// word.
func TestAFuzzSeedIsALiteral(t *testing.T) {
	for name, src := range map[string]string{
		"a name":       "nyan x = 1\nmeow fuzz_a(n int) {\n  seed(x)\n}\n",
		"a parameter":  "meow fuzz_a(n int) {\n  seed(n)\n}\n",
		"arithmetic":   "meow fuzz_a(n int) {\n  seed(1 + 2)\n}\n",
		"a call":       "meow fuzz_a(n int) {\n  seed(len(\"ab\"))\n}\n",
		"a list":       "meow fuzz_a(n int) {\n  seed([1])\n}\n",
		"second value": "meow fuzz_a(n int, m int) {\n  seed(1, 1 + 2)\n}\n",
	} {
		_, errs := check(t, src)
		if !strings.Contains(messages(errs), "must be a literal") {
			t.Errorf("%s: errors %q, want a literal asked for", name, messages(errs))
		}
	}
}

// A prop seed may still be any expression that does not need the body.
func TestAPropSeedMayBeAnExpressionButNotUseWhatTheBodyBinds(t *testing.T) {
	ok := "nyan sample = [1, 2]\nmeow prop_a(n int, xs litter) {\n  seed(1 + 2, sample)\n  judge(yarn)\n}\n"
	if _, errs := check(t, ok); len(errs) > 0 {
		t.Errorf("errors %q, want none", messages(errs))
	}
	for name, src := range map[string]string{
		"a parameter": "meow prop_b(x int) {\n  seed(x)\n  judge(yarn)\n}\n",
		"in an expr":  "meow prop_b(x int) {\n  seed(x + 1)\n  judge(yarn)\n}\n",
		"a local":     "meow prop_a(xs litter) {\n  nyan example = [1, 2, 3]\n  seed(example)\n  judge(len(xs) >= 0)\n}\n",
		"bound later": "meow prop_a(xs litter) {\n  seed(example)\n  nyan example = [1, 2, 3]\n  judge(len(xs) >= 0)\n}\n",
	} {
		_, errs := check(t, src)
		got := messages(errs)
		if !strings.Contains(got, "which the function binds") {
			t.Errorf("%s: errors %q, want the name refused", name, got)
		}
		if len(errs) != 1 || errs[0].Pos.Line == 0 {
			t.Errorf("%s: want one error with a position, got %v", name, errs)
		}
	}
	// A name bound only in a nested block is not in scope at the seed.
	nested := "nyan sample = [1, 2]\nmeow prop_d(xs litter) {\n  seed(sample)\n  sniff (hairball) {\n    nyan sample = [3, 4]\n    nya(sample)\n  }\n  judge(len(xs) >= 0)\n}\n"
	if _, errs := check(t, nested); len(errs) > 0 {
		t.Errorf("errors %q, want none", messages(errs))
	}
}

func TestAFuzzParameterIsOneOfTheFiveTypesGoFuzzes(t *testing.T) {
	for name, src := range map[string]string{
		"litter":       "meow fuzz_a(xs litter) {\n  seed([1])\n}\n",
		"typed litter": "meow fuzz_a(xs litter[int]) {\n  judge(yarn)\n}\n",
		"a user type":  "collar Color = int\nmeow fuzz_a(c Color) {\n  judge(yarn)\n}\n",
		"mystery":      "meow fuzz_a(x mystery) {\n  judge(yarn)\n}\n",
	} {
		_, errs := check(t, src)
		got := messages(errs)
		if !strings.Contains(got, "parameter") || !strings.Contains(got, "cannot be fuzzed (use int, uint, float, string or bool)") {
			t.Errorf("%s: errors %q, want the type refused with the five listed", name, got)
		}
	}
	_, errs := check(t, "meow fuzz_a(x) {\n  judge(yarn)\n}\n")
	if !strings.Contains(messages(errs), "must have a type annotation") {
		t.Errorf("errors %q, want the missing annotation named", messages(errs))
	}
	for _, ty := range []string{"int", "uint", "float", "string", "bool"} {
		if _, errs := check(t, "meow fuzz_a(x "+ty+") {\n  judge(yarn)\n}\n"); len(errs) > 0 {
			t.Errorf("%s: errors %q, want none", ty, messages(errs))
		}
	}
	// A property takes a litter; only a fuzz target does not.
	if _, errs := check(t, "meow prop_a(xs litter) {\n  judge(yarn)\n}\n"); len(errs) > 0 {
		t.Errorf("prop litter: errors %q, want none", messages(errs))
	}
}

func TestASeedWithTheWrongNumberOfValuesIsAnError(t *testing.T) {
	for name, tc := range map[string]struct{ src, want string }{
		"fuzz too many": {"meow fuzz_a(x int) {\n  seed(1, 2)\n}\n", "fuzz function fuzz_a: seed 1 has 2 values but function takes 1 parameters"},
		"fuzz too few":  {"meow fuzz_a(x int, y int) {\n  seed(1)\n}\n", "seed 1 has 1 values but function takes 2 parameters"},
		"fuzz none":     {"meow fuzz_a(x int) {\n  seed()\n}\n", "seed 1 has 0 values"},
		"prop too many": {"meow prop_a(x int) {\n  seed(1, 2)\n  judge(yarn)\n}\n", "property function prop_a: seed 1 has 2 values but function takes 1 parameters"},
		"second seed":   {"meow prop_a(x int) {\n  seed(1)\n  seed(1, 2)\n  judge(yarn)\n}\n", "seed 2 has 2 values"},
	} {
		_, errs := check(t, tc.src)
		got := messages(errs)
		if !strings.Contains(got, tc.want) {
			t.Errorf("%s: errors %q, want %q", name, got, tc.want)
		}
		if len(errs) != 1 || errs[0].Pos.Line == 0 {
			t.Errorf("%s: want one error with a position, got %v", name, errs)
		}
	}
}

func TestWhiskerSeedsAreCheckedToo(t *testing.T) {
	for name, tc := range map[string]struct{ src, want string }{
		"uint gets int":  {"fn fuzzA(x UInt) {\n  seed(7)\n}\n", "write 7u"},
		"int gets uint":  {"fn fuzzA(x Int) {\n  seed(7u)\n}\n", "write 7"},
		"float gets int": {"fn fuzzA(x Float) {\n  seed(7)\n}\n", "write 7.0"},
		"int gets float": {"fn fuzzA(x Int) {\n  seed(7.0)\n}\n", "write 7"},
		"prop uint":      {"fn propA(x UInt) {\n  seed(7)\n  assert(true)\n}\n", "write 7u"},
		"not a literal":  {"fn fuzzA(x Int) {\n  seed(1 + 2)\n}\n", "must be a literal"},
		"not a name":     {"fn fuzzA(x Int) {\n  seed(x)\n}\n", "must be a literal"},
		"litter":         {"fn fuzzA(xs List[Int]) {\n  assert(true)\n}\n", "cannot be fuzzed (use Int, UInt, Float, String or Bool)"},
		"count":          {"fn fuzzA(x Int) {\n  seed(1, 2)\n}\n", "seed 1 has 2 values but function takes 1 parameters"},
		"prop binds":     {"fn propA(x Int) {\n  seed(x)\n  assert(true)\n}\n", "which the function binds"},
	} {
		got := messages(wskCheck(t, tc.src))
		if !strings.Contains(got, tc.want) {
			t.Errorf("%s: errors %q, want %q", name, got, tc.want)
		}
	}
	ok := "fn fuzzA(x Int, u UInt, f Float, s String, b Bool) {\n  seed(-1, 7u, 1.5, \"a\", true)\n}\nfn propB(n Int) {\n  seed(1 + 2)\n  assert(true)\n}\n"
	if errs := wskCheck(t, ok); len(errs) > 0 {
		t.Errorf("errors %q, want none", messages(errs))
	}
}
