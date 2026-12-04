package linter

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/whisker"
)

func lintWhisker(t *testing.T, src string) []Diagnostic {
	t.Helper()
	prog, errs := whisker.Parse(src, "t.wsk")
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	return NewWithDialect(dialect.Whisker).Lint(prog)
}

// A := in an inner block that takes a name from an outer block of the same
// function is reported by default: the outer one is out of reach for the rest
// of the block, and a reader is likely to take the two for one (#242).
func TestAColonEqualsHidingAnOuterBlocksNameIsReported(t *testing.T) {
	diags := only(lintWhisker(t, `fn f(n int) int {
  total := 0
  if n > 0 {
    total := n
    print(total)
  }
  return total
}
`), "shadows-outer")
	if len(diags) != 1 {
		t.Fatalf("expected one diagnostic, got %d: %v", len(diags), diags)
	}
	if diags[0].Pos.Line != 4 {
		t.Errorf("reported on line %d, want line 4 — where the name is taken again", diags[0].Pos.Line)
	}
	if diags[0].Severity != Warning {
		t.Errorf("severity is %v, want a warning", diags[0].Severity)
	}
	if !strings.Contains(diags[0].Message, `"total"`) || !strings.Contains(diags[0].Message, ":=") {
		t.Errorf("says %q, want it to name total and :=", diags[0].Message)
	}
}

func TestAColonEqualsHidingAParameterOrLoopVariableIsReported(t *testing.T) {
	diags := only(lintWhisker(t, `fn f(n int, xs list) int {
  for x in xs {
    n := x
    print(n)
  }
  for i in xs {
    if i > 0 {
      i := 1
      print(i)
    }
  }
  return 0
}
`), "shadows-outer")
	if len(diags) != 2 {
		t.Fatalf("expected two diagnostics, got %d: %v", len(diags), diags)
	}
}

// A name from the top level is not reported: a function's locals naturally
// reuse the names a program is built from, and the top level is not a block of
// the same function.
func TestAColonEqualsHidingATopLevelNameIsNotReported(t *testing.T) {
	diags := only(lintWhisker(t, `count := 0

fn f() int {
  count := 5
  return count
}

for i in [1, 2] {
  count := i
  print(count)
}
print(count)
`), "shadows-outer")
	if len(diags) != 0 {
		t.Errorf("expected nothing, got %v", diags)
	}
}

// Names in sibling blocks do not meet.
func TestAColonEqualsInSiblingBlocksIsNotReported(t *testing.T) {
	diags := only(lintWhisker(t, `fn f(n int) int {
  if n > 0 {
    a := 1
    print(a)
  } else {
    a := 2
    print(a)
  }
  return 0
}
`), "shadows-outer")
	if len(diags) != 0 {
		t.Errorf("expected nothing, got %v", diags)
	}
}

// A lambda in a function is part of it: its block can hide the function's
// names.
func TestAColonEqualsInALambdaHidingTheFunctionsNameIsReported(t *testing.T) {
	diags := only(lintWhisker(t, `fn f(n int) int {
  base := n
  g := fn(x int) {
    base := x
    print(base)
  }
  g(base)
  return base
}
`), "shadows-outer")
	if len(diags) != 1 {
		t.Fatalf("expected one diagnostic, got %d: %v", len(diags), diags)
	}
}

// meow has no :=, and its rules are as they were.
func TestMeowHasNoShadowsOuterRule(t *testing.T) {
	diags := only(lint(t, `meow f(n int) int {
  nyan total = 0
  sniff (n > 0) {
    nyan total = n
    nya(total)
  }
  bring total
}
nya(f(1))`), "shadows-outer")
	if len(diags) != 0 {
		t.Errorf("expected nothing, got %v", diags)
	}
}
