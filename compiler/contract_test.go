package compiler_test

import (
	"strings"
	"testing"
)

// bothAgree runs a program both ways, holds the two outputs to each other, and
// returns it.
func bothAgree(t *testing.T, src string) string {
	t.Helper()
	compiled, cfail := runCompiled(t, src)
	interpreted, ifail := runInterpreted(t, src)
	if cfail != "" || ifail != "" {
		t.Fatalf("a program failed: compiled %q, interpreted %q", cfail, ifail)
	}
	if compiled != interpreted {
		t.Errorf("backends disagree:\ncompiled:\n%s\ninterpreted:\n%s", compiled, interpreted)
	}
	return compiled
}

const contractProgram = `
# Typed: every type is native, so the check is written in native Go.
meow f(x int) int
  beg x > 0
  vow prey >= 0
{
  sniff (x == 5) { bring 0 - 3 }
  bring x
}

# Boxed: a litter is not a native type.
meow first(xs litter) int
  beg len(xs) > 0
  beg len(xs) < 3
  vow prey > 0
{
  bring unwrap_or(head(xs), 0)
}

meow fact(n int) int
  beg n >= 0
{
  sniff (n <= 1) { bring 1 }
  bring n * fact(n - 1)
}

meow noContract(x int) int {
  bring x + 1
}

# A broken contract is a defect, so betray is the one thing that can look at it.
nya(f(2))
nya(betray(paw() { f(0) }).clause)
nya(betray(paw() { f(5) }).clause)
nya(first([1]))
nya(betray(paw() { first([]) }).clause)
nya(betray(paw() { first([1, 2, 3]) }).clause)
nya(betray(paw() { first([0 - 4]) }).clause)
nya(fact(5))
nya(betray(paw() { fact(0 - 1) }).clause)
nya(noContract(1))
`

const contractWant = `2
x > 0
prey >= 0
1
len(xs) > 0
len(xs) < 3
prey > 0
120
n >= 0
2
`

func TestContractsAreCheckedAtRunTime(t *testing.T) {
	if got := bothAgree(t, contractProgram); got != contractWant {
		t.Errorf("got:\n%s\nwant:\n%s", got, contractWant)
	}
}

func TestOnlyTheViolatedRequiresIsNamed(t *testing.T) {
	got := bothAgree(t, `
meow f(x int, y int) int
  beg x > 0
  beg y > 0
{
  bring x + y
}
nya(betray(paw() { f(1, 0) }).clause)
`)
	if got != "y > 0\n" {
		t.Errorf("got %q", got)
	}
}

func TestContractOnAMethodAndANestedFunction(t *testing.T) {
	got := bothAgree(t, `
kitty Counter { n: int }

groom Counter {
  meow take(k int) int
    beg k <= self.n
    vow prey >= 0
  {
    bring self.n - k
  }
}

meow outer(x int) int {
  meow inner(y int) int
    beg y > 0
  {
    bring y * 2
  }
  bring inner(x)
}

nyan c = Counter(3)
nya(c.take(2))
nya(betray(paw() { c.take(5) }).clause)
nya(outer(4))
nya(betray(paw() { outer(0) }).function)
`)
	want := "1\nk <= self.n\n8\ninner\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// A clause that cannot be worked out is a defect of its own, not a broken
// contract: the program ends, with the reason the clause failed.
func TestAContractThatFailsItselfIsADefect(t *testing.T) {
	src := `
meow f(xs litter) int
  beg 1 / len(xs) > 0
{
  bring 1
}
nya(f([]))
`
	for name, run := range map[string]func(*testing.T, string) (string, string){"compiled": runCompiled, "interpreted": runInterpreted} {
		out, failure := run(t, src)
		if out != "" || failure == "" || strings.Contains(failure, "Yowl!") || strings.Contains(failure, "beg") {
			t.Errorf("%s: printed %q and failed with %q, want a defect that is not a broken contract", name, out, failure)
		}
	}
}
