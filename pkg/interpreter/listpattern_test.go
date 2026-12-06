package interpreter

import (
	"strings"
	"testing"
)

func TestListPatternsMatchByLengthAndElements(t *testing.T) {
	prelude := `meow shape(xs litter[int]) string {
  bring peek(xs) {
    [] => "empty",
    [0] => "zero",
    [x] => "one",
    [1, y] => "one then " + voice(y),
    [a, b, ..r] => "many " + voice(len(r))
  }
}
`
	for body, want := range map[string]string{
		`nya(shape([]))`:           "empty",
		`nya(shape([0]))`:          "zero",
		`nya(shape([7]))`:          "one",
		`nya(shape([1, 5]))`:       "one then 5",
		`nya(shape([2, 5]))`:       "many 0",
		`nya(shape([1, 2, 3, 4]))`: "many 2",
	} {
		if got := strings.TrimSpace(runMeow(t, prelude+body)); got != want {
			t.Errorf("%q printed %q, want %q", body, got, want)
		}
	}
}

func TestListPatternRestIsAList(t *testing.T) {
	got := runMeow(t, `meow tail_of(xs litter[int]) litter[int] {
  bring peek(xs) { [_, ..r] => r, _ => [] }
}
nya(tail_of([1, 2, 3]))
nya(tail_of([1]))
nya(tail_of([]))
`)
	if got != "[2, 3]\n[]\n[]\n" {
		t.Errorf("printed %q", got)
	}
}

func TestListPatternsNest(t *testing.T) {
	got := runMeow(t, `kitty Option { Some(value), None }
meow f(xs litter[Option]) string {
  bring peek(xs) {
    [Some(a), Some(b)] => "two " + voice(a + b),
    [Some(a), ..r] => "some " + voice(a),
    [None, ..r] => "none first",
    [] => "empty"
  }
}
nya(f([Some(1), Some(2)]))
nya(f([Some(1)]))
nya(f([None, Some(1)]))
nya(f([]))
meow g(xss litter[litter[int]]) int {
  bring peek(xss) { [[a, ..r], ..t] => a, [[], ..t] => 0, [] => -1 }
}
nya(g([[5, 6], [7]]))
nya(g([[], [7]]))
nya(g([]))
`)
	if got != "two 3\nsome 1\nnone first\nempty\n5\n0\n-1\n" {
		t.Errorf("printed %q", got)
	}
}

func TestAListPatternOnAnUnknownValueIsTestedWhenRun(t *testing.T) {
	got := runMeow(t, `nyan f = paw(v) { peek(v) { [] => "empty", [x, ..r] => "list", _ => "other" } }
nya(f([]), f([1]), f(3), f("ab"))
`)
	if got != "empty list other other\n" {
		t.Errorf("printed %q", got)
	}
}

func TestListPatternWithAGuard(t *testing.T) {
	got := runMeow(t, `meow f(xs litter[int]) string {
  bring peek(xs) { [x, .._] sniff (x > 5) => "big", [_, .._] => "small", [] => "none" }
}
nya(f([9]), f([1]), f([]))
`)
	if got != "big small none\n" {
		t.Errorf("printed %q", got)
	}
}

func TestWhiskerListPatterns(t *testing.T) {
	got, err := runWhisker(t, `fn total(xs List[Int], acc Int) Int {
  match xs {
    [] => acc,
    [x, ..rest] => total(rest, acc + x)
  }
}
print(total([1, 2, 3, 4], 0))
`)
	if err != nil || got != "10\n" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestATailCallInAListPatternArmRunsAsALoop(t *testing.T) {
	got, err := runMeowErr(t, `meow total(xs litter[int], acc int) int {
  peek(xs) { [] => acc, [x, ..rest] => total(rest, acc + x) }
}
nya(total(pace(0, 1000000), 0))
`)
	if err != nil || got != "499999500000\n" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestLiteralPatternOfAnotherKindDoesNotMatch(t *testing.T) {
	prelude := `kitty Option { Some(value), None }

meow describe(found Option) string {
  bring peek(found) {
    Some(0) => "zero",
    Some(Some(x)) => "nested " + voice(x),
    Some(x) => "got " + voice(x),
    None => "nothing"
  }
}
`
	for body, want := range map[string]string{
		`nya(describe(Some(0)))`:       "zero",
		`nya(describe(Some(Some(7))))`: "nested 7",
		`nya(describe(Some(4)))`:       "got 4",
		`nya(describe(None))`:          "nothing",
	} {
		if got := strings.TrimSpace(runMeow(t, prelude+body)); got != want {
			t.Errorf("%q printed %q, want %q", body, got, want)
		}
	}
}
