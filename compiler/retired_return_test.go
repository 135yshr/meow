package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
)

// [決定] bring is a compile error: the compiler reads a source with the
// dialect itself, never the formatter's copy that still reads the word.
func TestCompilingBringIsRefused(t *testing.T) {
	c := compiler.New(nil)
	_, err := c.CompileToGo("meow f(x int) int {\n  bring x\n}\nnya(f(1))\n", "t.nyan")
	if err == nil || !strings.Contains(err.Error(), "bring was removed: a function gives the value of the last expression of its body") {
		t.Errorf("got %v, want the message that says bring was removed", err)
	}
	_, err = c.CompileToGo("nyan bring = 1\n", "t.nyan")
	if err == nil {
		t.Error("bring is reserved, so it cannot name a variable")
	}
}
