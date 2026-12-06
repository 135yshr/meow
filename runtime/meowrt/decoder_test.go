package meowrt

import (
	"math"
	"testing"
)

// decoderWords installs the words Whisker's programs hand the runtime, for the
// ones a decoder's messages use, until the test ends.
func decoderWords(t *testing.T) {
	t.Helper()
	UseWords(map[string]string{
		"int": "Int", "float": "Float", "string": "String", "bool": "Bool",
		"litter": "List", "basket": "Dict", "palate": "Decoder",
		"Hiss!": "error:", "nya~": "",
	})
	t.Cleanup(func() { UseWords(nil) })
}

// decoded is what decoding v with d gives, written out: Ok(3), Err(at ...).
func decoded(d, v Value) string { return Decode(d, v).String() }

func TestTasteIntDecodesAnInt(t *testing.T) {
	decoderWords(t)
	if got := decoded(TasteInt, NewInt(3)); got != "Ok(3)" {
		t.Errorf("an int gave %q", got)
	}
}

func TestTasteIntTakesAFloatOnlyWhenItIsWhole(t *testing.T) {
	decoderWords(t)
	if got := decoded(TasteInt, NewFloat(3.0)); got != "Ok(3)" {
		t.Errorf("3.0 gave %q", got)
	}
	if got := decoded(TasteInt, NewFloat(3.5)); got != "Err(at the top: expected Int, found Float)" {
		t.Errorf("3.5 gave %q", got)
	}
}

func TestTasteIntRefusesWhatNoIntHolds(t *testing.T) {
	decoderWords(t)
	for _, f := range []float64{1e300, math.NaN(), math.Inf(1), math.Inf(-1), 9223372036854775808} {
		if got := decoded(TasteInt, NewFloat(f)); got != "Err(at the top: expected Int, found Float)" {
			t.Errorf("%v gave %q", f, got)
		}
	}
	if got := decoded(TasteInt, NewFloat(-9223372036854775808)); got != "Ok(-9223372036854775808)" {
		t.Errorf("the smallest int gave %q", got)
	}
}

func TestTasteFloatTakesAnIntAsAFloat(t *testing.T) {
	decoderWords(t)
	r := Decode(TasteFloat, NewInt(3))
	k := r.(*Kitty)
	f, ok := k.Fields[k.FieldNames[0]].(*Float)
	if !ok || f.Val != 3 {
		t.Errorf("an int gave %v", r)
	}
	if got := decoded(TasteFloat, NewFloat(2.5)); got != "Ok(2.5)" {
		t.Errorf("a float gave %q", got)
	}
	if got := decoded(TasteFloat, NewString("2.5")); got != "Err(at the top: expected Float, found String)" {
		t.Errorf("a string gave %q", got)
	}
}

func TestTasteStringAndTasteBool(t *testing.T) {
	decoderWords(t)
	for _, c := range []struct {
		d, v Value
		want string
	}{
		{TasteString, NewString("hi"), "Ok(hi)"},
		{TasteString, NewInt(1), "Err(at the top: expected String, found Int)"},
		{TasteBool, NewBool(true), "Ok(true)"},
		{TasteBool, NewString("true"), "Err(at the top: expected Bool, found String)"},
	} {
		if got := decoded(c.d, c.v); got != c.want {
			t.Errorf("gave %q, want %q", got, c.want)
		}
	}
}

func TestADecoderSaysNullForNull(t *testing.T) {
	decoderWords(t)
	if got := decoded(TasteInt, NewUnit()); got != "Err(at the top: expected Int, found null)" {
		t.Errorf("null gave %q", got)
	}
}
