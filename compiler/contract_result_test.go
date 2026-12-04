package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

// prey is the returned value; a binding the program calls result is its own.
func TestPreyIsNotABindingCalledResult(t *testing.T) {
	got := bothAgree(t, `
nyan result = 7
meow f() int
  vow prey == result
{
  bring 8
}
meow g() int
  vow prey == result
{
  bring 7
}
nya(betray(paw() { f() }).clause)
nya(betray(paw() { f() }).values)
nya(g())
`)
	want := "prey == result\n{prey: 8}\n7\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// A parameter or a global called result is left alone where the contract
// does not use the returned value: it must still compile and run.
func TestAParameterCalledResultSurvivesAPrecondition(t *testing.T) {
	got := bothAgree(t, `
nyan result = yarn
meow flagged() int
  beg result
{
  bring 1
}
meow h(result int) int
  beg result > 0
{
  bring result
}
nya(flagged())
nya(h(5))
nya(betray(paw() { h(0) }).clause)
`)
	want := "1\n5\nresult > 0\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestPreyInAFunctionWithNoValueIsRefusedEvenWithABindingCalledResult(t *testing.T) {
	prog, perrs := parser.New(lexer.New("nyan result = 1\nmeow f()\n  vow prey > 0\n{\n  nya(1)\n}\n", "p.nyan").Tokens()).Parse()
	if len(perrs) > 0 {
		t.Fatal(perrs)
	}
	_, errs := checker.New().Check(prog)
	var found bool
	for _, e := range errs {
		found = found || strings.Contains(e.Error(), "returns no value")
	}
	if !found {
		t.Errorf("errors: %v", errs)
	}
}
