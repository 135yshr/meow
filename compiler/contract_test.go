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
  bring head(xs)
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

nya(f(2))
nya(gag(paw() { f(0) }))
nya(gag(paw() { f(5) }))
nya(f(0) ~> "caught")
nya(gag(paw() { first([1]) }))
nya(gag(paw() { first([]) }))
nya(gag(paw() { first([1, 2, 3]) }))
nya(gag(paw() { first([0 - 4]) }))
nya(fact(5))
nya(gag(paw() { fact(0 - 1) }))
nya(noContract(1))
`

const contractWant = `2
Hiss! f: requires x > 0 was violated, nya~
Hiss! f: ensures result >= 0 was violated (result = -3), nya~
caught
1
Hiss! first: requires len(xs) > 0 was violated, nya~
Hiss! first: requires len(xs) < 3 was violated, nya~
Hiss! first: ensures result > 0 was violated (result = -4), nya~
120
Hiss! fact: requires n >= 0 was violated, nya~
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
nya(gag(paw() { f(1, 0) }))
`)
	if !strings.Contains(got, "requires y > 0") || strings.Contains(got, "requires x > 0") {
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
nya(gag(paw() { c.take(5) }))
nya(outer(4))
nya(gag(paw() { outer(0) }))
`)
	want := "1\nHiss! take: requires k <= self.n was violated, nya~\n8\nHiss! inner: requires y > 0 was violated, nya~\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestAContractThatFailsItselfIsPassedOn(t *testing.T) {
	got := bothAgree(t, `
meow f(xs litter) int
  beg head(xs) > 0
{
  bring 1
}
nya(gag(paw() { f([]) }))
`)
	if got == "" || strings.Contains(got, "was violated") {
		t.Errorf("got %q", got)
	}
}
