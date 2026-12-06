package parser_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

const bringMessage = "bring was removed: a function gives the value of the last expression of its body; for an early exit, give each path its value with sniff/scratch or peek (meow fmt rewrites most of them)"

// [決定] bring is gone, and the word stays reserved. Writing one is a compile
// error with one message, at the word, wherever it stands: the returned
// expression is read and dropped, so nothing follows from it.
func TestBringIsACompileError(t *testing.T) {
	tests := []struct {
		name, src string
		line, col int
	}{
		{"in a function", "meow f(x int) int {\n  bring x\n}\n", 2, 3},
		{"bare", "meow f() {\n  bring\n}\n", 2, 3},
		{"in a lambda", "nyan g = paw(x) {\n  bring x\n}\n", 2, 3},
		{"in a lambda that is an argument", "nya(lick([1], paw(x) {\n  bring x\n}))\n", 2, 3},
		{"in a sniff branch", "meow f(x int) int {\n  sniff (x > 0) {\n    bring 1\n  }\n  x\n}\n", 3, 5},
		{"in a scratch branch", "meow f(x int) int {\n  sniff (x > 0) {\n    1\n  } scratch {\n    bring 2\n  }\n}\n", 5, 5},
		{"in a peek arm block", "meow f(x int) int {\n  peek (x) {\n    1 => {\n      bring 2\n    },\n    _ => 3\n  }\n}\n", 4, 7},
		{"returning a lambda with a block", "meow f() paw(int) int {\n  bring paw(x) {\n    x\n  }\n}\n", 2, 3},
		{"returning a sniff", "meow f(x int) int {\n  bring sniff (x > 0) { 1 } scratch { 2 }\n}\n", 2, 3},
		{"at the top level", "bring 1\n", 1, 1},
		{"followed by a comment", "meow f(x int) int {\n  bring x # gone\n}\n", 2, 3},
		{"bare, followed by a comment", "meow f() {\n  bring # gone\n}\n", 2, 3},
		{"as a peek arm's value", "meow f(x int) int {\n  peek (x) {\n    0 => bring 1,\n    _ => 2\n  }\n}\n", 3, 10},
		{"as a binding's value", "meow f() int {\n  nyan y = bring 5\n  y\n}\n", 2, 12},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := parser.New(lexer.New(tt.src, "t.nyan").Tokens()).Parse()
			if len(errs) != 1 {
				t.Fatalf("got %d errors %v, want exactly one", len(errs), errs)
			}
			if errs[0].Message != bringMessage {
				t.Errorf("message = %q, want %q", errs[0].Message, bringMessage)
			}
			if errs[0].Pos.Line != tt.line || errs[0].Pos.Column != tt.col {
				t.Errorf("at %d:%d, want %d:%d", errs[0].Pos.Line, errs[0].Pos.Column, tt.line, tt.col)
			}
		})
	}
}

// [決定] The word is reserved: it cannot name a variable, a parameter or a
// function, so a program never reads it as a name it did not mean.
func TestBringCannotBeAName(t *testing.T) {
	for _, src := range []string{
		"nyan bring = 1\n",
		"meow bring() int { 1 }\n",
		"meow f(bring int) int { 1 }\n",
	} {
		_, errs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
		if len(errs) == 0 {
			t.Errorf("%q: parsed, want an error", src)
		}
	}
}

// A bring where an expression is wanted is told the same thing, not that nil is gone.
func TestBringWhereAnExpressionIsWantedSaysWhatReplacedIt(t *testing.T) {
	_, errs := parser.New(lexer.New("nyan x = bring\n", "t.nyan").Tokens()).Parse()
	if len(errs) != 1 || errs[0].Message != bringMessage {
		t.Errorf("got %v, want the one message %q", errs, bringMessage)
	}
}

// The helper builds the one sentence, in each dialect's words.
func TestRetiredReturnMessage(t *testing.T) {
	got := parser.RetiredReturnMessage("return", "if/else", "match", "whisker fmt")
	want := "return was removed: a function gives the value of the last expression of its body; for an early exit, give each path its value with if/else or match (whisker fmt rewrites most of them)"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
