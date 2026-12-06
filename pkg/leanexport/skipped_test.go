package leanexport_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/leanexport"
)

// lines lists what was skipped as the CLI prints it, in order.
func lines(r *leanexport.Result) []string {
	var out []string
	for _, s := range r.Skipped {
		out = append(out, fmt.Sprintf("%s (%s)", s.Func, s.Reason))
	}
	return out
}

func TestAFunctionThatIsNotPureIsSkipped(t *testing.T) {
	r := export(t, `meow abs(x int) int
  vow prey >= 0
{
  sniff (x < 0) { bring 0 - x }
  bring x
}
pounce meow impure(x int) int {
  nya(x)
  bring x
}
`, leanexport.Options{})
	if !slices.Equal(r.Exported, []string{"abs"}) {
		t.Errorf("a pure function is still exported: %v", r.Exported)
	}
	if got, want := lines(r), []string{"impure (has side effects)"}; !slices.Equal(got, want) {
		t.Errorf("skipped %q, want %q", got, want)
	}
}

func TestSkippedComeInTheOrderOfTheFile(t *testing.T) {
	r := export(t, `pounce meow first(x int) int { bring x }
meow loopy(n int) int {
  nyan t = voice(n)
  bring n
}
meow ok(x int) int { bring x }
pounce meow last(x int) int { bring x }
`, leanexport.Options{})
	got := lines(r)
	if len(got) != 3 || got[0] != "first (has side effects)" || !strings.HasPrefix(got[1], "loopy (") ||
		got[2] != "last (has side effects)" {
		t.Errorf("skipped %q", got)
	}
	if !slices.Equal(r.Exported, []string{"ok"}) {
		t.Errorf("exported %v", r.Exported)
	}
}

func TestWhiskerSaysTheSameWords(t *testing.T) {
	r := export(t, `effect fn impure(x Int) Int {
  print(x)
  return x
}
fn id(x Int) Int { return x }
`, leanexport.Options{})
	want := []string{"impure (has side effects)"}
	if got := lines(r); !slices.Equal(got, want) {
		t.Errorf("skipped %q, want %q", got, want)
	}
	if !slices.Equal(r.Exported, []string{"id"}) {
		t.Errorf("exported %v", r.Exported)
	}
}
