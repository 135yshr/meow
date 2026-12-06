package verify_test

import (
	"strings"
	"testing"
)

// A UInt is a 64-bit vector read as unsigned: comparisons and division use the
// unsigned operators, and a counterexample is read back without a sign. Like an
// Int it wraps in the solver and no overflow side condition is generated, so a
// proof is about the inputs for which nothing leaves 0 up to 2^64-1.
func TestAUIntIsAnUnsignedBitVector(t *testing.T) {
	const meowSrc = "meow bucket(h uint) uint\n  beg h > 0u\n  vow prey < 1024u\n{\n  bring h % 1024u\n}\n"
	const wskSrc = "fn bucket(h UInt) UInt\n  requires h > 0u\n  ensures result < 1024u\n{\n  return h % 1024u\n}\n"
	for name, src := range map[string]string{"meow": meowSrc, "whisker": wskSrc} {
		v, err := translate(t, src, "bucket")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(v.Params) != 1 || v.Params[0].Bits != 64 || v.Params[0].Signed {
			t.Errorf("%s: params %+v, want one unsigned 64-bit", name, v.Params)
		}
		s := script(v)
		for _, want := range []string{"(_ BitVec 64)", "bvurem", "bvult", "bvugt", "(_ bv1024 64)"} {
			if !strings.Contains(s, want) {
				t.Errorf("%s: script lacks %q:\n%s", name, want, s)
			}
		}
		for _, not := range []string{"bvsrem", "bvslt", "bvsgt"} {
			if strings.Contains(s, not) {
				t.Errorf("%s: script has the signed %q", name, not)
			}
		}
	}
}

// The largest literal is a bit vector of all ones, not a negative number.
func TestAUIntLiteralAboveTheLargestIntIsItself(t *testing.T) {
	v, err := translate(t, "meow top(h uint) uint\n  vow prey == 18446744073709551615u\n{\n  bring 18446744073709551615u\n}\n", "top")
	if err != nil {
		t.Fatal(err)
	}
	if s := script(v); !strings.Contains(s, "(_ bv18446744073709551615 64)") {
		t.Errorf("script lacks the literal:\n%s", s)
	}
}

// A pattern over a UInt literal is translated, and compared as unsigned.
func TestAUIntLiteralPattern(t *testing.T) {
	v, err := translate(t, "meow cls(h uint) uint\n  vow prey < 3u\n{\n  bring peek(h) {\n    0u => 0u,\n    18446744073709551615u => 1u,\n    _ => 2u\n  }\n}\n", "cls")
	if err != nil {
		t.Fatal(err)
	}
	if s := script(v); !strings.Contains(s, "(_ bv18446744073709551615 64)") {
		t.Errorf("pattern literal is not the largest value:\n%s", s)
	}
}
