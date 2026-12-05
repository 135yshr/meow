package dialect_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// err makes a failure value in Whisker as hiss does in meow, and both are the
// one builtin. fail, which err replaced, is not read any more (#258).
func TestErrIsWhiskersHiss(t *testing.T) {
	if got, ok := dialect.Whisker.BuiltinName("hiss"); !ok || got != "err" {
		t.Errorf("Whisker writes hiss as %q, %v; want err", got, ok)
	}
	if got, ok := dialect.Meow.BuiltinName("hiss"); !ok || got != "hiss" {
		t.Errorf("meow writes hiss as %q, %v; want hiss", got, ok)
	}
	if _, ok := dialect.Meow.Builtin("err"); ok {
		t.Error("err reaches a builtin in meow, want it left to the program")
	}
	if got, ok := dialect.Whisker.Builtin("err"); !ok || got != "hiss" {
		t.Errorf("Whisker.Builtin(\"err\") = %q, %v; want hiss", got, ok)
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
