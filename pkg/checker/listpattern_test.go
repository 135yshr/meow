package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/types"
	"github.com/135yshr/meow/pkg/whisker"
)

// listPeek wraps arms in a function over a litter[int] and checks it.
func listPeek(t *testing.T, arms string) []*checker.TypeError {
	t.Helper()
	_, errs := check(t, "meow f(xs litter[int]) int {\n  peek(xs) {\n"+arms+"\n  }\n}\n")
	return errs
}

func TestListPatternsThatCoverEveryList(t *testing.T) {
	for _, arms := range []string{
		"[] => 0, [_, .._] => 1",
		"[] => 0, [x] => 1, [x, y, .._] => 2",
		"[] => 0, [x] => 1, [x, y] => 2, [x, y, z, ..r] => 3",
		"[x, ..r] => 1, [] => 0",
		"_ => 0",
		"[..r] => 0",
		"[] => 0, [_, ..r] => 1, _ => 2",
		"[] => 0, [0, .._] => 1, [x, .._] => 2",
	} {
		if errs := listPeek(t, arms); len(errs) > 0 {
			t.Errorf("%s: unexpected errors %v", arms, errs)
		}
	}
}

func TestListPatternsThatMissAList(t *testing.T) {
	for arms, missing := range map[string]string{
		"[] => 0":                              "[_, .._]",
		"[x, ..r] => 1":                        "[]",
		"[] => 0, [_, _, .._] => 1":            "[_]",
		"[] => 0, [x] => 1":                    "[_, _, .._]",
		"[] => 0, [x] => 1, [x, y] => 2":       "[_, _, _, .._]",
		"[] => 0, [0, .._] => 1":               "[_]",
		"[] => 0, [x, ..r] sniff (x > 0) => 1": "[_, .._]",
		"[0] => 0, [x, .._] => 1":              "[]",
	} {
		errs := listPeek(t, arms)
		if len(errs) != 1 || !strings.Contains(errs[0].Message, "does not cover "+missing+";") {
			t.Errorf("%s: want an error naming %s, got %v", arms, missing, errs)
		}
	}
}

func TestNestedListPatternsAreCheckedForCoverage(t *testing.T) {
	_, errs := check(t, `meow f(xs litter[litter[int]]) int {
  peek(xs) { [] => 0, [[], ..r] => 1, [[a, ..b], ..r] => 2 }
}`)
	if len(errs) != 0 {
		t.Errorf("unexpected errors %v", errs)
	}
	_, errs = check(t, `meow f(xs litter[litter[int]]) int {
  peek(xs) { [] => 0, [[], ..r] => 1 }
}`)
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "does not cover [[_, .._]]") {
		t.Errorf("want the missing nested shape named, got %v", errs)
	}
}

func TestListPatternBindingTypes(t *testing.T) {
	// The element is an int and the rest a litter[int].
	_, errs := check(t, `meow f(xs litter[int]) string {
  peek(xs) { [] => "", [x, ..r] => x }
}`)
	if !strings.Contains(errorsText(errs), "expected string but got int") {
		t.Errorf("want x to be an int, got %v", errs)
	}
	_, errs = check(t, `meow f(xs litter[int]) int {
  peek(xs) { [] => 0, [x, ..r] => r }
}`)
	if !strings.Contains(errorsText(errs), "expected int but got list[int]") {
		t.Errorf("want r to be a litter, got %v", errs)
	}
	info, errs := check(t, `meow f(xs litter[int]) int {
  peek(xs) { [] => 0, [x, ..r] => x + len(r) }
}`)
	if len(errs) > 0 {
		t.Errorf("unexpected errors %v", errs)
	}
	_ = info
	_ = types.IntType{}
}

func TestAListPatternOnAnUnknownTypeIsAllowed(t *testing.T) {
	_, errs := check(t, `nyan f = paw(xs) { peek(xs) { [] => 0, [x, ..r] => x } }`)
	if len(errs) > 0 {
		t.Errorf("unexpected errors %v", errs)
	}
}

func TestAListPatternOnANonListIsAnError(t *testing.T) {
	_, errs := check(t, `meow f(n int) int {
  peek(n) { [a] => 1, _ => 2 }
}`)
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "a list pattern can never match a value of type int") {
		t.Errorf("got %v", errs)
	}
}

func TestAListPatternBindsEachNameOnce(t *testing.T) {
	errs := listPeek(t, "[x, x] => 0, _ => 1")
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "x is bound twice") {
		t.Errorf("got %v", errs)
	}
}

func TestWhiskerListPatternCoverage(t *testing.T) {
	src := "fn f(xs List[Int]) Int {\n  match xs { [] => 0, [x] => 1 }\n}\n"
	prog, perrs := whisker.Parse(src, "t.wsk")
	if len(perrs) > 0 {
		t.Fatal(perrs)
	}
	_, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "match does not cover [_, _, .._]") {
		t.Errorf("got %v", errs)
	}
}

// errorsText joins the messages of errs, so a test can look for one anywhere
// in the list without depending on the order the checker reports them in.
func errorsText(errs []*checker.TypeError) string {
	msgs := make([]string, 0, len(errs))
	for _, e := range errs {
		msgs = append(msgs, e.Message)
	}
	return strings.Join(msgs, "\n")
}
