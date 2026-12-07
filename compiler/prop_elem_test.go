package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
)

// The generator names a property is built with carry the element type of a
// litter parameter.
func TestPropListGeneratorNames(t *testing.T) {
	cases := map[string]struct{ src, want string }{
		"string": {"meow prop_a(xs litter[string]) {\n judge(yarn)\n}\n", `[]string{"list[string]"}`},
		"nested": {"meow prop_a(xs litter[litter[uint]]) {\n judge(yarn)\n}\n", `[]string{"list[list[uint]]"}`},
		"bare":   {"meow prop_a(xs litter) {\n judge(yarn)\n}\n", `[]string{"list"}`},
		"float":  {"meow prop_a(xs litter[float], b bool) {\n judge(yarn)\n}\n", `[]string{"list[float]", "bool"}`},
		"int":    {"meow prop_a(xs litter[int]) {\n judge(yarn)\n}\n", `[]string{"list[int]"}`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := compiler.New(nil).CompileTestToGo(tc.src, "p_test.nyan")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(got, tc.want) {
				t.Errorf("generated Go lacks %s:\n%s", tc.want, got)
			}
		})
	}
}

func TestPropWhiskerListGeneratorName(t *testing.T) {
	got, err := whiskerCompiler().CompileTestToGo("fn propA(xs List[UInt]) {\n  assert(true)\n}\n", "p_test.wsk")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `[]string{"list[uint]"}`) {
		t.Errorf("generated Go lacks list[uint]:\n%s", got)
	}
}

// An element type that cannot be generated is an error that lists the types
// that can, not a silent list of ints.
func TestPropRejectsListOfUngeneratable(t *testing.T) {
	for _, src := range []string{
		"meow prop_a(xs litter[basket[int]]) {\n judge(yarn)\n}\n",
		"meow prop_a(xs litter[litter[basket[int]]]) {\n judge(yarn)\n}\n",
		"meow prop_a(xs litter[(int, int)]) {\n judge(yarn)\n}\n",
	} {
		_, err := compiler.New(nil).CompileTestToGo(src, "p_test.nyan")
		if err == nil || !strings.Contains(err.Error(), "cannot be generated") || !strings.Contains(err.Error(), "uint") {
			t.Errorf("%s: want a cannot-be-generated error naming the usable types, got %v", src, err)
		}
	}
}
