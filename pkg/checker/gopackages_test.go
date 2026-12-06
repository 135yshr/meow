package checker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/types"
)

type noGoPackages struct{ asked int }

func (n *noGoPackages) Member(path, written string) (types.GoMember, error) {
	n.asked++
	return types.GoMember{}, types.ErrGoUnavailable
}

func TestCheckerKeepsTheGoPackagesItIsGiven(t *testing.T) {
	gp := &noGoPackages{}
	ch := checker.NewWithDialect(dialect.Meow, checker.WithGoPackages(gp))
	if ch.GoPackages() != types.GoPackages(gp) {
		t.Errorf("GoPackages() = %v, want the one given", ch.GoPackages())
	}
	if checker.NewWithDialect(dialect.Meow).GoPackages() != nil {
		t.Error("a checker given none should have none")
	}
}

// A program checked with Go packages types as it does without them: nothing
// from Go is typed yet, so every member stays dynamic.
func TestGoPackagesDoNotChangeWhatIsInferred(t *testing.T) {
	src := "nab go \"time\"\nnab go \"strings\"\n\nnyan d = time.now()\nnyan u = strings.to_upper(\"x\")\nnyan n = 1 + 2\nnya(d, u, n)\n"
	prog, errs := parser.New(lexer.New(src, "p.nyan").Tokens()).Parse()
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	plain, plainErrs := checker.NewWithDialect(dialect.Meow).Check(prog)
	prog2, _ := parser.New(lexer.New(src, "p.nyan").Tokens()).Parse()
	gp := &noGoPackages{}
	withGo, withErrs := checker.NewWithDialect(dialect.Meow, checker.WithGoPackages(gp)).Check(prog2)
	if len(plainErrs) != len(withErrs) {
		t.Fatalf("errors differ: %v vs %v", plainErrs, withErrs)
	}
	for _, name := range []string{"d", "u", "n"} {
		a, b := plain.VarTypes[name], withGo.VarTypes[name]
		if a == nil || b == nil || a.String() != b.String() {
			t.Errorf("%s: %v without Go packages, %v with", name, a, b)
		}
	}
}
