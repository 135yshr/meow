package whisker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/whisker"
)

const returnMessage = "return was removed: a function gives the value of the last expression of its body; for an early exit, give each path its value with if/else or match (whisker fmt rewrites most of them)"

// [決定] return is gone, and the word stays reserved. Writing one is a compile
// error with one message, at the word, wherever it stands: the returned
// expression is read and dropped, so nothing follows from it.
func TestReturnIsACompileError(t *testing.T) {
	tests := []struct {
		name, src string
		line, col int
	}{
		{"in a function", "fn f(x Int) Int {\n  return x\n}\n", 2, 3},
		{"bare", "fn f() {\n  return\n}\n", 2, 3},
		{"in a lambda", "g := fn(x Int) {\n  return x\n}\n", 2, 3},
		{"in an if branch", "fn f(x Int) Int {\n  if x > 0 {\n    return 1\n  }\n  x\n}\n", 3, 5},
		{"in an else branch", "fn f(x Int) Int {\n  if x > 0 {\n    1\n  } else {\n    return 2\n  }\n}\n", 5, 5},
		{"in a match arm block", "fn f(x Int) Int {\n  match x {\n    1 => {\n      return 2\n    },\n    _ => 3\n  }\n}\n", 4, 7},
		{"returning a lambda with a block", "fn f() fn(Int) Int {\n  return fn(x Int) {\n    x\n  }\n}\n", 2, 3},
		{"at the top level", "return 1\n", 1, 1},
		{"followed by a comment", "fn f(x Int) Int {\n  return x // gone\n}\n", 2, 3},
		{"as a match arm's value", "fn f(x Int) Int {\n  match x {\n    0 => return 1,\n    _ => 2\n  }\n}\n", 3, 10},
		{"as a binding's value", "fn f() Int {\n  y := return 5\n  y\n}\n", 2, 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := whisker.Parse(tt.src, "t.wsk")
			if len(errs) != 1 {
				t.Fatalf("got %d errors %v, want exactly one", len(errs), errs)
			}
			if errs[0].Message != returnMessage {
				t.Errorf("message = %q, want %q", errs[0].Message, returnMessage)
			}
			if errs[0].Pos.Line != tt.line || errs[0].Pos.Column != tt.col {
				t.Errorf("at %d:%d, want %d:%d", errs[0].Pos.Line, errs[0].Pos.Column, tt.line, tt.col)
			}
		})
	}
}

// [決定] The word is reserved: it cannot name a binding, a parameter or a function.
func TestReturnCannotBeAName(t *testing.T) {
	for _, src := range []string{
		"return := 1\n",
		"fn return() Int { 1 }\n",
		"fn f(return Int) Int { 1 }\n",
	} {
		if _, errs := whisker.Parse(src, "t.wsk"); len(errs) == 0 {
			t.Errorf("%q: parsed, want an error", src)
		}
	}
}
