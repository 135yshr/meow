package parser_test

import (
	"testing"
)

// `f()?` is a postfix, read where a call and a subscript are: tighter than any
// operator, and as many of them as are written (#254).
func TestPostfixQuestionBindsTighterThanOperators(t *testing.T) {
	for src, want := range map[string]string{
		"f()?":           "Try(Call(f; ))",
		"f(1)? + 2":      "Binary(Try(Call(f; 1)) + 2)",
		"1 + f()?":       "Binary(1 + Try(Call(f; )))",
		"xs[0]?":         "Try(Index(xs, 0))",
		"f()?.name":      "Member(Try(Call(f; )), name)",
		"f()?(2)":        "Call(Try(Call(f; )); 2)",
		"f()??":          "Try(Try(Call(f; )))",
		"-f()?":          "*ast.UnaryExpr",
		"o.get(1)?":      "Try(Call(Member(o, get); 1))",
		"x |=| f()? ":    "Try(Pipe(x, Call(f; )))",
		"x |=| f?":       "Try(Pipe(x, f))",
		"x |=| f?? ":     "Try(Try(Pipe(x, f)))",
		"x |=| f? |=| g": "Pipe(Try(Pipe(x, f)), g)",
		"x |=| f(y?)":    "Pipe(x, Call(f; Try(y)))",
		"(a |=| f)?":     "Try(Pipe(a, f))",
		"parse(s)? * 2 ": "Binary(Try(Call(parse; s)) * 2)",
	} {
		if got := shape(valueOf(t, src)); got != want {
			t.Errorf("%q parsed to %s, want %s", src, got, want)
		}
	}
}

func TestPostfixQuestionAsAStatement(t *testing.T) {
	prog := parse(t, "check(5)?\nnyan n = f()? + 1\n")
	if len(prog.Stmts) != 2 {
		t.Fatalf("got %d statements, want 2", len(prog.Stmts))
	}
}

// A ? that follows nothing is a syntax error, not a silent token.
func TestQuestionWithNoOperandIsRefused(t *testing.T) {
	if got := parseErrorText("nyan x = ?\n"); got == "" {
		t.Error("a ? with nothing before it was accepted")
	}
}
