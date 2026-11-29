package compiler

import (
	"strings"
	"testing"
)

// What `go build` says of a program's mistake with a Go package is about a file
// nobody wrote. It is said at the place the program wrote it instead.
func TestBuildErrorsAboutGoPackagesAreSaidInMeow(t *testing.T) {
	tests := []struct {
		name, source, goLine, goMsg, want string
	}{
		{
			"a type used as a value",
			"nab go \"net/url\" tag u\nnya(u.values({}).encode())\n",
			`meow.CallGo("u.values", go_u.Values)`,
			"go_u.Values (type) is not an expression",
			"p.nyan:2:5: Hiss! u.values is a Go type, not a value",
		},
		{
			"a constant too big",
			"nab go \"math\"\nnya(math.MaxUint64)\n",
			`meow.FromGo(go_math.MaxUint64)`,
			"cannot use go_math.MaxUint64 (untyped int constant 18446744073709551615) as int value in argument to meow.FromGo (overflows)",
			"p.nyan:2:5: Hiss! math.MaxUint64 is 18446744073709551615, which does not fit in an Int",
		},
		{
			"a generic function",
			"nab go \"slices\"\nnya(slices.contains([1], 1))\n",
			`meow.CallGo("slices.contains", go_slices.Contains)`,
			"in call to meow.CallGo, cannot infer S (declared at $GOROOT/src/slices/slices.go:117:15)",
			"p.nyan:2:5: Hiss! slices.contains is a generic function",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			goCode := "package main\n" + tt.goLine + "\n"
			out := "# meow_build\n./main.go:2:3: " + tt.goMsg + "\n"
			got := explainBuildErrors(out, goCode, tt.source, "p.nyan")
			if !strings.Contains(got, tt.want) {
				t.Errorf("got %q, want it to contain %q", got, tt.want)
			}
			if strings.Contains(got, "main.go") {
				t.Errorf("still names the generated file: %q", got)
			}
		})
	}

	// Anything else is left as Go said it.
	other := "./main.go:2:3: undefined: nope\n"
	if got := explainBuildErrors(other, "package main\nx\n", "", "p.nyan"); got != other {
		t.Errorf("rewrote %q as %q", other, got)
	}
}
