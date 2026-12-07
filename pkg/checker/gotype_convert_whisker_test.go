package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/types"
	"github.com/135yshr/meow/pkg/whisker"
)

// A capital in a Whisker member is still refused where it is not a Go type
// being converted to; where the Go packages are not known it is left to the
// backend, which does know.
func TestWhiskerCapitalMemberIsStillRefusedUnlessItIsAType(t *testing.T) {
	gp := fakeGo{"strings.ToUpper": goFn("strings", "ToUpper", types.GoFunc{Params: []types.GoParam{prm(tString)}, Results: []types.Type{tString}})}
	tests := map[string]struct {
		src  string
		pkgs types.GoPackages
		want string
	}{
		"a function":          {"import go \"strings\"\nx := strings.ToUpper(\"a\")\n", gp, "write toUpper"},
		"an unknown member":   {"import go \"strings\"\nx := strings.Nope(\"a\")\n", gp, "write nope"},
		"a value's method":    {"import go \"strings\"\nx := \"a\"\ny := x.Upper()\n", gp, "write upper"},
		"no packages: a type": {"import go \"time\"\nx := time.Duration(5)\n", nil, ""},
	}
	for name, tc := range tests {
		prog, perrs := whisker.Parse(tc.src, "t.wsk")
		if len(perrs) > 0 {
			t.Fatal(perrs)
		}
		var opts []checker.Option
		if tc.pkgs != nil {
			opts = append(opts, checker.WithGoPackages(tc.pkgs))
		}
		_, errs := checker.NewWithDialect(dialect.Whisker, opts...).Check(prog)
		got := messages(errs)
		if (tc.want == "" && got != "") || !strings.Contains(got, tc.want) {
			t.Errorf("%s: errors %q, want one containing %q", name, got, tc.want)
		}
	}
}
