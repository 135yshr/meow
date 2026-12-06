package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/types"
	"github.com/135yshr/meow/pkg/whisker"
)

func wskCheck(t *testing.T, src string) []*checker.TypeError {
	t.Helper()
	prog, perrs := whisker.Parse(src, "t.wsk")
	if len(perrs) > 0 {
		t.Fatal(perrs)
	}
	_, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	return errs
}

func messages(errs []*checker.TypeError) string {
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Message + "\n")
	}
	return b.String()
}

func TestTupleTypesAreChecked(t *testing.T) {
	for name, src := range map[string]string{
		"literal against its type": "nyan p (int, string) = (1, \"a\")\n",
		"result":                   "meow f() (int, string) { bring (1, \"a\") }\nnyan (a, b) = f()\nnya(a + 1, b + \"x\")\n",
		"in a list":                "nyan xs litter[(int, int)] = [(1, 2)]\n",
		"generic":                  "meow first[A, B](p (A, B)) A { peek(p) { (a, _) => a } }\nnya(first((1, \"x\")) + 1)\n",
		"equality":                 "nya((1, \"a\") == (1, \"a\"))\n",
		"unit is not a tuple":      "nyan u = ()\n",
	} {
		if _, errs := check(t, src); len(errs) > 0 {
			t.Errorf("%s: unexpected errors %v", name, errs)
		}
	}
	for name, tc := range map[string]struct{ src, want string }{
		"wrong element":  {"nyan p (int, string) = (1, 2)\n", "declared as (int, string) but assigned (int, int)"},
		"wrong size":     {"nyan p (int, int) = (1, 2, 3)\n", "declared as (int, int) but assigned (int, int, int)"},
		"compare shapes": {"nya((1, 2) == (1, \"a\"))\n", "Cannot compare (int, int) and (int, string)"},
		"element types":  {"nyan (a, b) = (1, \"x\")\nnya(a + b)\n", "Cannot add int and string"},
		"not a tuple":    {"nyan (a, b) = 3\n", "a tuple pattern can never match a value of type int"},
		"arity":          {"nyan (a, b, c) = (1, 2)\n", "a tuple pattern of 3 elements can never match a value of type (int, int), which has 2"},
		"bound twice":    {"nyan (a, a) = (1, 2)\n", "already declared in this scope"},
		"result type":    {"meow f() (int, string) { bring (1, 2) }\n", ""},
	} {
		_, errs := check(t, tc.src)
		if tc.want == "" {
			if len(errs) == 0 {
				t.Errorf("%s: want an error", name)
			}
			continue
		}
		if !strings.Contains(messages(errs), tc.want) {
			t.Errorf("%s: want %q, got %q", name, tc.want, messages(errs))
		}
	}
}

func TestTupleTypeIsNamedInTheDialectsWords(t *testing.T) {
	errs := wskCheck(t, "p (Int, String) := (1, 2)\n")
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "declared as (Int, String) but assigned (Int, Int)") {
		t.Errorf("got %v", errs)
	}
}

func TestBindingTypesComeFromTheTuple(t *testing.T) {
	info, errs := check(t, "nyan (n, s) = (1, \"a\")\n")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if _, ok := info.VarTypes["n"].(types.IntType); !ok {
		t.Errorf("n is %v, want int", info.VarTypes["n"])
	}
	if _, ok := info.VarTypes["s"].(types.StringType); !ok {
		t.Errorf("s is %v, want string", info.VarTypes["s"])
	}
}

// resultPair is the four ways two results can come out.
const resultPair = "kitty E { A, B }\nmeow f(a landing[int, E], b landing[string, E]) int {\n  bring peek((a, b)) {\n%s\n  }\n}\n"

func TestTuplePatternsThatCoverEveryCase(t *testing.T) {
	for _, arms := range []string{
		"(landed(x), landed(y)) => 1, (tumbled(e), landed(_)) => 2, (landed(_), tumbled(e)) => 3, (tumbled(e1), tumbled(e2)) => 4",
		"(landed(x), _) => 1, (tumbled(_), _) => 2",
		"(landed(x), landed(y)) => 1, _ => 2",
		"(a, b) => 1",
		"(landed(_), landed(_)) => 1, (tumbled(A), _) => 2, (tumbled(B), _) => 3, (landed(_), tumbled(_)) => 4",
	} {
		_, errs := check(t, strings.Replace(resultPair, "%s", arms, 1))
		if len(errs) > 0 {
			t.Errorf("%s: unexpected errors %v", arms, errs)
		}
	}
}

func TestTuplePatternsThatMissAShape(t *testing.T) {
	for arms, missing := range map[string]string{
		// Each of the four arms dropped in turn.
		"(tumbled(e), landed(_)) => 2, (landed(_), tumbled(e)) => 3, (tumbled(e1), tumbled(e2)) => 4": "(landed(_), landed(_))",
		"(landed(x), landed(y)) => 1, (landed(_), tumbled(e)) => 3, (tumbled(e1), tumbled(e2)) => 4":  "(tumbled(_), landed(_))",
		"(landed(x), landed(y)) => 1, (tumbled(e), landed(_)) => 2, (tumbled(e1), tumbled(e2)) => 4":  "(landed(_), tumbled(_))",
		"(landed(x), landed(y)) => 1, (tumbled(e), landed(_)) => 2, (landed(_), tumbled(e)) => 3":     "(tumbled(_), tumbled(_))",
		"(landed(x), _) => 1": "(tumbled(_), _)",
		"(landed(x), landed(y)) sniff (x > 0) => 1, (tumbled(_), _) => 2, (landed(_), tumbled(_)) => 3": "(landed(_), landed(_))",
		"(landed(_), landed(_)) => 1, (tumbled(A), _) => 2, (landed(_), tumbled(_)) => 4":               "(tumbled(B), _)",
	} {
		_, errs := check(t, strings.Replace(resultPair, "%s", arms, 1))
		if len(errs) != 1 || !strings.Contains(errs[0].Message, "does not cover "+missing+";") {
			t.Errorf("%s: want an error naming %s, got %v", arms, missing, errs)
		}
	}
}

func TestTuplePatternsOverLiterals(t *testing.T) {
	_, errs := check(t, "meow f(p (int, int)) int { bring peek(p) { (0, _) => 0, (_, 0) => 1 } }\n")
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "does not cover (_, _)") {
		t.Errorf("got %v", errs)
	}
	_, errs = check(t, "meow f(p (int, int)) int { bring peek(p) { (0, _) => 0, (_, 0) => 1, (_, _) => 2 } }\n")
	if len(errs) > 0 {
		t.Errorf("unexpected errors %v", errs)
	}
	_, errs = check(t, "meow f(p (bool, bool)) int { bring peek(p) { (yarn, _) => 0, (hairball, yarn) => 1 } }\n")
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "does not cover (hairball, hairball)") {
		t.Errorf("got %v", errs)
	}
}

func TestNestedAndListPatternsInATuple(t *testing.T) {
	_, errs := check(t, "meow f(p ((int, int), litter[int])) int { bring peek(p) { ((a, b), []) => 0, ((a, b), [_, .._]) => 1 } }\n")
	if len(errs) > 0 {
		t.Errorf("unexpected errors %v", errs)
	}
	_, errs = check(t, "meow f(p ((int, int), litter[int])) int { bring peek(p) { ((a, b), []) => 0 } }\n")
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "does not cover ((_, _), [_, .._])") {
		t.Errorf("got %v", errs)
	}
}

func TestTuplePatternBindingTypes(t *testing.T) {
	_, errs := check(t, "meow f(p (int, string)) int { bring peek(p) { (a, b) => b } }\n")
	if len(errs) != 0 {
		// The arm gives a string where the function says int.
		if !strings.Contains(messages(errs), "string") {
			t.Errorf("got %v", errs)
		}
	} else {
		t.Error("want b to be a string, so the arm is not an int")
	}
	_, errs = check(t, "meow f(p (int, string)) int { bring peek(p) { (a, b) => a + len(b) } }\n")
	if len(errs) > 0 {
		t.Errorf("unexpected errors %v", errs)
	}
	_, errs = check(t, "meow f(p (int, int)) int { bring peek(p) { (a, a) => a } }\n")
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "a is bound twice") {
		t.Errorf("got %v", errs)
	}
}

func TestTuplePatternNeverMatches(t *testing.T) {
	for name, src := range map[string]string{
		"an int":      "meow f(n int) int { bring peek(n) { (a, b) => 1, _ => 0 } }\n",
		"a list":      "meow f(n litter[int]) int { bring peek(n) { (a, b) => 1, _ => 0 } }\n",
		"other arity": "meow f(n (int, int, int)) int { bring peek(n) { (a, b) => 1, _ => 0 } }\n",
	} {
		_, errs := check(t, src)
		if !strings.Contains(messages(errs), "can never match") {
			t.Errorf("%s: got %v", name, errs)
		}
	}
	// A value of no known type is checked when the program runs.
	if _, errs := check(t, "nyan f = paw(x) { peek(x) { (a, b) => a, _ => 0 } }\n"); len(errs) > 0 {
		t.Errorf("unexpected errors %v", errs)
	}
}

func TestWhiskerTupleExhaustiveness(t *testing.T) {
	const head = "fn f(a Result[Int, String], b Result[Int, String]) Int {\n  match (a, b) {\n"
	full := head + "    (Ok(x), Ok(y)) => 1,\n    (Err(e), Ok(_)) => 2,\n    (Ok(_), Err(e)) => 3,\n    (Err(e1), Err(e2)) => 4\n  }\n}\n"
	if errs := wskCheck(t, full); len(errs) > 0 {
		t.Errorf("unexpected errors %v", errs)
	}
	short := head + "    (Ok(x), Ok(y)) => 1,\n    (Err(e), Ok(_)) => 2,\n    (Ok(_), Err(e)) => 3\n  }\n}\n"
	errs := wskCheck(t, short)
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "match does not cover (Err(_), Err(_))") {
		t.Errorf("got %v", errs)
	}
}

func TestSiftIsTypedFromTheResults(t *testing.T) {
	_, errs := check(t, `nyan rs litter[landing[int, string]] = [landed(1), tumbled("x")]
nyan (oks, errs) = sift(rs)
nya(len(oks) + 1, len(errs) + 1)
nyan total = peek(oks) { [x, .._] => x + 1, _ => 0 }
nyan msg = peek(errs) { [e, .._] => e + "!", _ => "" }
`)
	if len(errs) > 0 {
		t.Errorf("unexpected errors %v", errs)
	}
	_, errs = check(t, "nyan rs litter[landing[int, string]] = []\nnyan (oks, errs) = sift(rs)\nnya(oks[0] + errs[0])\n")
	if !strings.Contains(messages(errs), "Cannot add") {
		// oks holds ints and errs strings: they cannot be added.
		t.Errorf("want the element types told apart, got %v", errs)
	}
	for src, want := range map[string]string{
		"nya(sift())":                        "sift",
		"nya(sift([1, 2], 3))":               "sift",
		"nyan (a, b, c) = sift([landed(1)])": "can never match",
	} {
		if _, errs := check(t, src+"\n"); !strings.Contains(messages(errs), want) {
			t.Errorf("%s: got %v", src, errs)
		}
	}
}

func TestSiftIsPartitionInWhisker(t *testing.T) {
	if errs := wskCheck(t, "rs List[Result[Int, String]] := [Ok(1), Err(\"x\")]\n(oks, errs) := partition(rs)\nprint(oks, errs)\n"); len(errs) > 0 {
		t.Errorf("unexpected errors %v", errs)
	}
	if errs := wskCheck(t, "print(sift([]))\n"); len(errs) == 0 {
		t.Error("sift is meow's name: Whisker writes partition")
	}
}

func TestSiftIsPure(t *testing.T) {
	_, errs := check(t, "meow f(rs litter[landing[int, string]]) int {\n  nyan (oks, errs) = sift(rs)\n  bring len(oks)\n}\nnya(f([]))\n")
	if len(errs) > 0 {
		t.Errorf("unexpected errors %v", errs)
	}
}
