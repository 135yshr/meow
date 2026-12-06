package checker_test

import (
	"strings"
	"testing"
)

// The file, http and json modules are gone from meow: Go's own packages do
// their work. An import of one is refused with the Go package to use.
func TestMeowRefusesTheModulesGoDoesBetter(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"file", `the file module is gone: nab go "os" and call os.read_file / os.write_file in a pounce function`},
		{"http", `the http module is gone: nab go "net/http" and call http.get / http.post in a pounce function`},
		{"json", `the json module is gone: nab go "encoding/json" and call json.marshal / json.valid`},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			_, errs := check(t, "nab \""+tt.path+"\"\nnya(1)\n")
			if len(errs) != 1 || !strings.Contains(errs[0].Message, tt.want) {
				t.Fatalf("got %v, want one error saying %q", errs, tt.want)
			}
		})
	}
}

// The other modules are still there, and so is a Go package of the same name.
func TestMeowKeepsItsOtherModulesAndGoPackages(t *testing.T) {
	for _, src := range []string{
		"nab \"clock\"\nnya(clock.now() > 0)\n",
		"nab \"env\"\nnya(env.hunt(\"HOME\", \"\"))\n",
		"nab go \"os\"\nnab go \"net/http\"\nnab go \"encoding/json\" tag j\nnya(1)\n",
	} {
		if _, errs := check(t, src); len(errs) > 0 {
			t.Errorf("%q: %v", src, errs)
		}
	}
}

// The extra conversions are not builtins: the core has chew_int, chew_float,
// voice, fluff and clip. Writing one of the others says what to write.
func TestMeowRefusesTheConversionsOutsideTheCore(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{`nya(to_int("4"))`, `to_int is gone: chew_int(s) reads text, clip(x) drops the fraction of a float`},
		{`nya(to_bytes("a"))`, `to_bytes is gone: a conversion that fine is Go's: nab go "unicode/utf8", or write it with shred`},
		{`nya(to_runes("a"))`, `to_runes is gone: a conversion that fine is Go's: nab go "unicode/utf8", or write it with shred`},
		{`nya(round(2.5, 0))`, `round is gone: rounding is Go's: nab go "math" and write math.round(x)`},
		{`nya(lick([1.5], round))`, `round is gone: rounding is Go's: nab go "math" and write math.round(x)`},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			_, errs := check(t, tt.src)
			if len(errs) == 0 || !strings.Contains(errs[0].Message, "undefined variable") || !strings.Contains(errs[0].Message, tt.want) {
				t.Fatalf("got %v, want an undefined name saying %q", errs, tt.want)
			}
		})
	}
}

// A program that defines a name of its own is unaffected.
func TestAProgramMayStillDefineRound(t *testing.T) {
	if _, errs := check(t, "meow round(x int) int { x }\nnya(round(2))\n"); len(errs) > 0 {
		t.Errorf("a function named round: %v", errs)
	}
}

// The seven conversions are still there.
func TestTheSevenConversionsAreStillBuiltins(t *testing.T) {
	src := "nya(chew_int(\"4\"))\nnya(chew_float(\"4.5\"))\nnya(voice(4))\nnya(fluff(4))\nnya(clip(4.5))\nnya(sheathe(4))\nnya(unsheathe(4u))\n"
	if _, errs := check(t, src); len(errs) > 0 {
		t.Errorf("got %v", errs)
	}
}
