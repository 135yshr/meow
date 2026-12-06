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

func TestTasteLitterDecodesEachElement(t *testing.T) {
	decoderWords(t)
	d := TasteLitter(TasteInt)
	if got := decoded(d, NewList(NewInt(1), NewInt(2), NewInt(3))); got != "Ok([1, 2, 3])" {
		t.Errorf("a list gave %q", got)
	}
	if got := decoded(d, NewList()); got != "Ok([])" {
		t.Errorf("an empty list gave %q", got)
	}
}

func TestAListFailureSaysWhichElement(t *testing.T) {
	decoderWords(t)
	d := TasteLitter(TasteInt)
	if got := decoded(d, NewList(NewInt(1), NewString("x"))); got != "Err(at [1]: expected Int, found String)" {
		t.Errorf("gave %q", got)
	}
}

func TestTasteLitterRefusesWhatIsNotAList(t *testing.T) {
	decoderWords(t)
	d := TasteLitter(TasteInt)
	if got := decoded(d, NewString("x")); got != "Err(at the top: expected List, found String)" {
		t.Errorf("gave %q", got)
	}
	if got := decoded(d, NewMap(nil)); got != "Err(at the top: expected List, found Dict)" {
		t.Errorf("gave %q", got)
	}
}

func TestTasteBasketDecodesEachValue(t *testing.T) {
	decoderWords(t)
	d := TasteBasket(TasteInt)
	m := NewMap(map[string]Value{"a": NewInt(1), "b": NewInt(2)})
	if got := decoded(d, m); got != "Ok({a: 1, b: 2})" {
		t.Errorf("gave %q", got)
	}
	bad := NewMap(map[string]Value{"k": NewString("x")})
	if got := decoded(d, bad); got != "Err(at .k: expected Int, found String)" {
		t.Errorf("gave %q", got)
	}
	if got := decoded(d, NewList()); got != "Err(at the top: expected Dict, found List)" {
		t.Errorf("gave %q", got)
	}
}

func TestTasteBasketReportsTheFirstBadKeyInSortedOrder(t *testing.T) {
	decoderWords(t)
	d := TasteBasket(TasteInt)
	m := NewMap(map[string]Value{"d": NewString("x"), "b": NewBool(true), "c": NewFloat(1.5), "a": NewInt(1)})
	for i := range 100 {
		if got := decoded(d, m); got != "Err(at .b: expected Int, found Bool)" {
			t.Fatalf("run %d gave %q", i, got)
		}
	}
}

func dict(kv ...any) *Map {
	m := map[string]Value{}
	for i := 0; i < len(kv); i += 2 {
		m[kv[i].(string)] = kv[i+1].(Value)
	}
	return NewMap(m)
}

func TestSniffOutReadsAFieldAndNestedPathsAreJoined(t *testing.T) {
	decoderWords(t)
	d := SniffOut(NewString("age"), TasteInt)
	if got := decoded(d, dict("age", NewInt(4))); got != "Ok(4)" {
		t.Errorf("gave %q", got)
	}
	if got := decoded(d, dict("age", NewString("x"))); got != "Err(at .age: expected Int, found String)" {
		t.Errorf("gave %q", got)
	}
	nested := SniffOut(NewString("a"), SniffOut(NewString("b"), TasteInt))
	if got := decoded(nested, dict("a", dict("b", NewString("x")))); got != "Err(at .a.b: expected Int, found String)" {
		t.Errorf("gave %q", got)
	}
}

func TestAFailureNamesTheWholePath(t *testing.T) {
	decoderWords(t)
	d := SniffOut(NewString("users"), TasteLitter(SniffOut(NewString("age"), TasteInt)))
	users := NewList(dict("age", NewInt(1)), dict("age", NewInt(2)), dict("age", NewString("x")))
	if got := decoded(d, dict("users", users)); got != "Err(at .users[2].age: expected Int, found String)" {
		t.Errorf("gave %q", got)
	}
}

func TestSniffOutSaysAMissingFieldAndANonDict(t *testing.T) {
	decoderWords(t)
	d := SniffOut(NewString("name"), TasteString)
	if got := decoded(d, dict()); got != "Err(at .name: missing field)" {
		t.Errorf("gave %q", got)
	}
	if got := decoded(d, NewList()); got != "Err(at the top: expected Dict, found List)" {
		t.Errorf("gave %q", got)
	}
	inner := SniffOut(NewString("a"), d)
	if got := decoded(inner, dict("a", dict())); got != "Err(at .a.name: missing field)" {
		t.Errorf("gave %q", got)
	}
}

func TestSniffMaybeReadsAFieldThatMayBeAbsent(t *testing.T) {
	decoderWords(t)
	d := SniffMaybe(NewString("email"), TasteString)
	for _, c := range []struct {
		in   Value
		want string
	}{
		{dict(), "Ok(None)"},
		{dict("email", NewUnit()), "Ok(None)"},
		{dict("email", NewString("a@b")), "Ok(Some(a@b))"},
		{dict("email", NewInt(1)), "Err(at .email: expected String, found Int)"},
		{NewList(), "Err(at the top: expected Dict, found List)"},
	} {
		if got := decoded(d, c.in); got != c.want {
			t.Errorf("%v gave %q, want %q", c.in, got, c.want)
		}
	}
}
