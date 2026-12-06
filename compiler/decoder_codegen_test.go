package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

func TestADecoderConstantIsReadAsAGoVariable(t *testing.T) {
	code := transpile(t, dialect.Meow, "nyan d = taste_int\nnya(taste(d, 1))\n")
	if !strings.Contains(code, "meow.TasteInt") {
		t.Errorf("want meow.TasteInt in:\n%s", code)
	}
	if strings.Contains(code, `BuiltinFunc("taste_int"`) {
		t.Errorf("a decoder constant is a value, not a function:\n%s", code)
	}
	code = transpile(t, dialect.Whisker, "d := asString\nprint(decode(d, \"x\"))\n")
	if !strings.Contains(code, "meow.TasteString") || !strings.Contains(code, "meow.Decode(") {
		t.Errorf("want meow.TasteString and meow.Decode in:\n%s", code)
	}
}

func TestADecoderBuilderIsCalledByItsGoFunction(t *testing.T) {
	code := transpile(t, dialect.Meow, `nyan d = taste_map3(paw(a, b, c) { a }, taste_int, taste_int, taste_int)`+"\n")
	if !strings.Contains(code, "meow.TasteMap3(") {
		t.Errorf("want meow.TasteMap3 in:\n%s", code)
	}
}

func TestADecoderBuilderNamedAsAValueIsAFunction(t *testing.T) {
	code := transpile(t, dialect.Meow, "nyan ds = lick([1, 2], taste_serve)\nnya(len(ds))\n")
	if !strings.Contains(code, `meow.BuiltinFunc("taste_serve", 1,`) {
		t.Errorf("want taste_serve as a function value in:\n%s", code)
	}
}

func TestATypedFunctionThatDecodesBuildsAndRuns(t *testing.T) {
	const src = `meow age_of(v mystery) landing[int, string] {
  taste(sniff_out("age", taste_int), v)
}

nya(age_of({"age": 3}))
nya(age_of({"age": "x"}))
`
	out := runBinary(t, dialect.Meow, src)
	if out.stdout != "landed(3)\ntumbled(at .age: expected int, found string)\n" {
		t.Errorf("printed %q (stderr %q)", out.stdout, out.stderr)
	}
}
