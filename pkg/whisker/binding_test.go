package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/whisker"
)

// A binding is `x := 1`, and `x int := 1` with a type (#242).
func TestAColonEqualsBindsAName(t *testing.T) {
	prog, errs := whisker.Parse("x := 1\nsize uint8 := 255\nf fn(int) int := fn(x) { x * 2 }\n", "p.wsk")
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	if len(prog.Stmts) != 3 {
		t.Fatalf("got %d statements, want 3", len(prog.Stmts))
	}
	for i, want := range []struct {
		name  string
		typed bool
	}{{"x", false}, {"size", true}, {"f", true}} {
		v, ok := prog.Stmts[i].(*ast.VarStmt)
		if !ok {
			t.Fatalf("statement %d is %T, want a VarStmt", i, prog.Stmts[i])
		}
		if v.Name != want.name || (v.TypeAnn != nil) != want.typed || v.Implicit {
			t.Errorf("statement %d: name %q typed %v implicit %v", i, v.Name, v.TypeAnn != nil, v.Implicit)
		}
	}
}

func TestTheRetiredBindingsPointAtColonEquals(t *testing.T) {
	for src, want := range map[string]string{
		"let x = 1\n":                            "x := ...",
		"let x int = 1\n":                        "x int := ...",
		"x = 1\n":                                "x := ...",
		"x int = 1\n":                            "x int := ...",
		"fn f() int {\n  y = 2\n  return y\n}\n": "y := ...",
	} {
		_, errs := whisker.Parse(src, "p.wsk")
		if len(errs) == 0 {
			t.Errorf("%q: accepted, want an error pointing at :=", src)
			continue
		}
		if got := errs[0].Message; !strings.Contains(got, want) {
			t.Errorf("%q: says %q, want it to contain %q", src, got, want)
		}
	}
}

// A method's receiver is bound like a parameter: assigning to it is not
// called a missing binding (#242).
func TestAssigningToAReceiverIsNotAMissingBinding(t *testing.T) {
	src := "type Box struct {\n  n int\n}\nfn (b Box) get() int {\n  b = 3\n  return 1\n}\n"
	if _, errs := whisker.Parse(src, "p.wsk"); len(errs) > 0 {
		t.Errorf("parse: %v", errs)
	}
}

func TestTheBindingHintsAreReadable(t *testing.T) {
	for src, bad := range map[string]string{
		"let x\n":   "x  :=",
		"T = 1\n":   "T T :=",
		"let T = 1": "T T :=",
	} {
		_, errs := whisker.Parse(src, "p.wsk")
		if len(errs) == 0 {
			t.Fatalf("%q: accepted", src)
		}
		for _, e := range errs {
			if strings.Contains(e.Message, bad) || strings.Contains(e.Message, " T := ... with") {
				t.Errorf("%q: says %q", src, e.Message)
			}
		}
	}
}

func TestLetWithNoNameIsOneError(t *testing.T) {
	_, errs := whisker.Parse("let := 1\n", "p.wsk")
	if len(errs) != 1 {
		t.Errorf("got %d errors %v, want one", len(errs), errs)
	}
}

// let stays reserved, so it can name nothing; it is only used to point at :=.
func TestLetIsStillReserved(t *testing.T) {
	for _, src := range []string{"let := 1\n", "fn let() {}\n", "x := let\n"} {
		if _, errs := whisker.Parse(src, "p.wsk"); len(errs) == 0 {
			t.Errorf("%q: accepted, want an error", src)
		}
	}
}

// An assignment to a name that is already bound is still read as one, and
// refused by the checker, which points at := (#242).
func TestAssigningABoundNameIsRefusedAndPointsAtColonEquals(t *testing.T) {
	src := "total := 0\nfor i in [1, 2, 3] {\n  total = total + i\n}\n"
	prog, errs := whisker.Parse(src, "p.wsk")
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	_, checkErrs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	if len(checkErrs) == 0 {
		t.Fatal("accepted a reassignment")
	}
	msg := checkErrs[0].Error()
	if !strings.Contains(msg, "total := ...") || strings.Contains(msg, "let") {
		t.Errorf("says %q, want it to point at := and not at let", msg)
	}
}

func TestBindingTwiceInOneScopeIsStillRefused(t *testing.T) {
	prog, errs := whisker.Parse("x := 1\nx := 2\n", "p.wsk")
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	_, checkErrs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	if len(checkErrs) == 0 || !strings.Contains(checkErrs[0].Error(), "already declared in this scope") {
		t.Errorf("got %v, want already declared", checkErrs)
	}
}

// A function's own count hides the top-level one and leaves it alone, on the
// interpreter as in the compiled program.
func TestAColonEqualsInAFunctionHidesTheOuterName(t *testing.T) {
	got := interpret(t, dialect.Whisker, `count := 0

fn f() int {
  count := 5
  return count
}

print(f())
print(count)
`)
	if got != "5\n0\n" {
		t.Errorf("printed %q, want 5 then 0", got)
	}
}

func TestTypedColonEqualsRunsOnTheInterpreter(t *testing.T) {
	got := interpret(t, dialect.Whisker, "size uint8 := 255\ndouble fn(int) int := fn(x) { x * 2 }\nprint(size)\nprint(double(4))\n")
	if got != "255\n8\n" {
		t.Errorf("printed %q", got)
	}
}

func TestADictLiteralIsUnaffected(t *testing.T) {
	got := interpret(t, dialect.Whisker, "d := {\"a\": 1}\nprint(d[\"a\"])\n")
	if got != "1\n" {
		t.Errorf("printed %q", got)
	}
}
