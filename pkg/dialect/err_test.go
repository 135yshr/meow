package dialect_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// err and hiss are gone: a program writes Err(...) or its own function.
func TestErrAndHissAreLeftToTheProgram(t *testing.T) {
	if _, ok := dialect.Whisker.Builtin("err"); ok {
		t.Error("err reaches a builtin in Whisker, want it left to the program")
	}
	if _, ok := dialect.Meow.Builtin("hiss"); ok {
		t.Error("hiss reaches a builtin in meow, want it left to the program")
	}
	if _, ok := dialect.Whisker.Builtin("fail"); ok {
		t.Error("fail reaches a builtin in Whisker, want it left to the program")
	}
}
