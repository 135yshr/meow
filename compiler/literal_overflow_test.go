package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
)

// TestAnIntegerLiteralPastInt64IsACompileError: an int is 64 bits, so a
// literal that does not fit is refused rather than wrapped.
func TestAnIntegerLiteralPastInt64IsACompileError(t *testing.T) {
	c := compiler.New(nil)
	_, err := c.CompileToGo("nya(9223372036854775808)\n", "prog.nyan")
	if err == nil || !strings.Contains(err.Error(), "9223372036854775808 overflows int") {
		t.Errorf("got %v, want the literal refused", err)
	}
	if _, err := c.CompileToGo("nyan x = 9223372036854775807\nnya(x)\n", "prog.nyan"); err != nil {
		t.Errorf("the largest int is a literal: %v", err)
	}
}
