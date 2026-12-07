package dialect_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// hiss is gone: a program writes tumbled(...) or its own function.
func TestHissIsLeftToTheProgram(t *testing.T) {
	if _, ok := dialect.Meow.Builtin("hiss"); ok {
		t.Error("hiss reaches a builtin in meow, want it left to the program")
	}
}
