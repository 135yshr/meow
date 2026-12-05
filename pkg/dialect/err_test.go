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

// The method that gives an error its text is part of the dialect: meow's mew,
// Whisker's message.
func TestErrorMethodNames(t *testing.T) {
	if dialect.Meow.ErrorMethod != "mew" {
		t.Errorf("meow ErrorMethod = %q, want mew", dialect.Meow.ErrorMethod)
	}
	if dialect.Whisker.ErrorMethod != "message" {
		t.Errorf("Whisker ErrorMethod = %q, want message", dialect.Whisker.ErrorMethod)
	}
}
