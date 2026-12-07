package meowrt

import (
	"math"
	"strings"
	"testing"
)

// decoderWords installs words other than meow's that a program may hand the
// runtime, for the ones a decoder's messages use, until the test ends.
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

// joinArgs is a function that answers its arguments, joined with commas.
func joinArgs() Value {
	return NewFunc("join", func(args ...Value) Value {
		parts := make([]string, len(args))
		for i, a := range args {
			parts[i] = a.String()
		}
		return NewString(strings.Join(parts, ","))
	})
}

func TestTasteMapAppliesAFunctionToWhatWasRead(t *testing.T) {
	decoderWords(t)
	double := NewFunc("double", func(args ...Value) Value { return NewInt(args[0].(*Int).Val * 2) })
	d := TasteMap(double, TasteInt)
	if got := decoded(d, NewInt(4)); got != "Ok(8)" {
		t.Errorf("gave %q", got)
	}
	if got := decoded(d, NewString("x")); got != "Err(at the top: expected Int, found String)" {
		t.Errorf("gave %q", got)
	}
}

func TestTasteMapNHandsTheValuesToTheFunctionInOrder(t *testing.T) {
	decoderWords(t)
	// The i-th field is read with the decoder for the i-th kind, so a swapped
	// pair would fail to decode or arrive in the wrong place.
	fields := []struct {
		key string
		d   Value
	}{
		{"a", TasteInt}, {"b", TasteString}, {"c", TasteBool}, {"d", TasteFloat},
		{"e", TasteInt}, {"f", TasteString}, {"g", TasteBool}, {"h", TasteFloat},
	}
	in := dict("a", NewInt(1), "b", NewString("x"), "c", NewBool(true), "d", NewFloat(1.5),
		"e", NewInt(2), "f", NewString("y"), "g", NewBool(false), "h", NewFloat(2.5))
	ds := make([]Value, len(fields))
	for i, f := range fields {
		ds[i] = SniffOut(NewString(f.key), f.d)
	}
	f := joinArgs()
	built := map[int]Value{
		2: TasteMap2(f, ds[0], ds[1]),
		3: TasteMap3(f, ds[0], ds[1], ds[2]),
		4: TasteMap4(f, ds[0], ds[1], ds[2], ds[3]),
		5: TasteMap5(f, ds[0], ds[1], ds[2], ds[3], ds[4]),
		6: TasteMap6(f, ds[0], ds[1], ds[2], ds[3], ds[4], ds[5]),
		7: TasteMap7(f, ds[0], ds[1], ds[2], ds[3], ds[4], ds[5], ds[6]),
		8: TasteMap8(f, ds[0], ds[1], ds[2], ds[3], ds[4], ds[5], ds[6], ds[7]),
	}
	all := []string{"1", "x", "true", "1.5", "2", "y", "false", "2.5"}
	for n, d := range built {
		want := "Ok(" + strings.Join(all[:n], ",") + ")"
		if got := decoded(d, in); got != want {
			t.Errorf("TasteMap%d gave %q, want %q", n, got, want)
		}
	}
}

func TestTasteMapNReportsTheLeftmostFailure(t *testing.T) {
	decoderWords(t)
	d := TasteMap3(joinArgs(),
		SniffOut(NewString("a"), TasteInt),
		SniffOut(NewString("b"), TasteInt),
		SniffOut(NewString("c"), TasteInt))
	in := dict("a", NewInt(1), "b", NewString("x"), "c", NewBool(true))
	if got := decoded(d, in); got != "Err(at .b: expected Int, found String)" {
		t.Errorf("gave %q", got)
	}
}

func TestTasteThenAppliesTheDecoderFMakesToTheSameValueAndPath(t *testing.T) {
	decoderWords(t)
	// The kind field says how to read the value field of the same object.
	pick := NewFunc("pick", func(args ...Value) Value {
		if args[0].(*String).Val == "n" {
			return SniffOut(NewString("value"), TasteInt)
		}
		return SniffOut(NewString("value"), TasteString)
	})
	d := SniffOut(NewString("item"), TasteThen(pick, SniffOut(NewString("kind"), TasteString)))
	if got := decoded(d, dict("item", dict("kind", NewString("n"), "value", NewInt(5)))); got != "Ok(5)" {
		t.Errorf("gave %q", got)
	}
	if got := decoded(d, dict("item", dict("kind", NewString("n"), "value", NewString("x")))); got != "Err(at .item.value: expected Int, found String)" {
		t.Errorf("gave %q", got)
	}
	if got := decoded(d, dict("item", dict("kind", NewInt(1)))); got != "Err(at .item.kind: expected String, found Int)" {
		t.Errorf("gave %q", got)
	}
}

func TestTasteThenWithAFunctionThatDoesNotMakeADecoderIsADefect(t *testing.T) {
	decoderWords(t)
	notDecoder := NewFunc("f", func(args ...Value) Value { return NewInt(1) })
	d := TasteThen(notDecoder, TasteInt)
	got := defectAsFurball(func() Value { return Decode(d, NewInt(1)) })
	f, ok := got.(*Furball)
	if !ok || !strings.Contains(f.Message, "taste_then") {
		t.Errorf("gave %v", got)
	}
}

func TestTasteServeIgnoresTheInputAndTasteSpitFails(t *testing.T) {
	decoderWords(t)
	if got := decoded(TasteServe(NewInt(7)), NewString("anything")); got != "Ok(7)" {
		t.Errorf("serve gave %q", got)
	}
	d := SniffOut(NewString("age"), TasteSpit(NewString("too young")))
	if got := decoded(d, dict("age", NewInt(1))); got != "Err(at .age: too young)" {
		t.Errorf("spit gave %q", got)
	}
	if got := decoded(TasteSpit(NewString("no")), NewInt(1)); got != "Err(at the top: no)" {
		t.Errorf("spit at the top gave %q", got)
	}
}

func TestTasteAnyTakesTheFirstDecoderThatReads(t *testing.T) {
	decoderWords(t)
	d := TasteAny(NewList(TasteInt, TasteString, TasteServe(NewString("never"))))
	if got := decoded(d, NewInt(1)); got != "Ok(1)" {
		t.Errorf("gave %q", got)
	}
	if got := decoded(d, NewString("s")); got != "Ok(s)" {
		t.Errorf("gave %q", got)
	}
}

func TestTasteAnyListsEveryFailureWhenNoneReads(t *testing.T) {
	decoderWords(t)
	d := SniffOut(NewString("id"), TasteAny(NewList(TasteInt, TasteString)))
	want := "Err(none of 2 decoders matched: (1) at .id: expected Int, found Float; (2) at .id: expected String, found Float)"
	if got := decoded(d, dict("id", NewFloat(1.5))); got != want {
		t.Errorf("gave %q", got)
	}
	if got := decoded(TasteAny(NewList()), NewInt(1)); got != "Err(none of 0 decoders matched)" {
		t.Errorf("an empty list gave %q", got)
	}
}

func TestTasteAnyWithAnElementThatIsNoDecoderIsADefect(t *testing.T) {
	decoderWords(t)
	got := defectAsFurball(func() Value { return TasteAny(NewList(TasteInt, NewInt(1))) })
	if f, ok := got.(*Furball); !ok || !strings.Contains(f.Message, "taste_any") {
		t.Errorf("gave %v", got)
	}
	got = defectAsFurball(func() Value { return TasteAny(NewInt(1)) })
	if f, ok := got.(*Furball); !ok || !strings.Contains(f.Message, "taste_any") {
		t.Errorf("a non-list gave %v", got)
	}
}

// Started green: the decoders already build new values and read in order.
func TestDecodingIsDeterministicAndLeavesTheInputAlone(t *testing.T) {
	decoderWords(t)
	in := dict("xs", NewList(NewInt(1), NewFloat(2), NewInt(3)), "name", NewString("x"))
	before := in.String()
	d := TasteMap2(joinArgs(), SniffOut(NewString("xs"), TasteLitter(TasteFloat)), SniffOut(NewString("name"), TasteString))
	first := decoded(d, in)
	for range 50 {
		if got := decoded(d, in); got != first {
			t.Fatalf("gave %q then %q", first, got)
		}
	}
	if in.String() != before {
		t.Errorf("the input became %s, was %s", in, before)
	}
}

// Started green: asDecoder already refuses what is not a decoder.
func TestDecodeWithAValueThatIsNoDecoderIsADefect(t *testing.T) {
	decoderWords(t)
	got := defectAsFurball(func() Value { return Decode(NewInt(1), NewInt(1)) })
	f, ok := got.(*Furball)
	if !ok || !strings.Contains(f.Message, "needs a Decoder, got Int") {
		t.Errorf("gave %v", got)
	}
}

// Started green.
func TestADecoderIsAValueOfItsOwnType(t *testing.T) {
	decoderWords(t)
	if TasteInt.Type() != "Decoder" || TasteInt.String() != "<Decoder>" {
		t.Errorf("a decoder is %q of type %q", TasteInt.String(), TasteInt.Type())
	}
	UseWords(nil)
	if TasteInt.String() != "<palate>" {
		t.Errorf("in meow a decoder is %q", TasteInt.String())
	}
}

// Started green: the words come from the table, and meow's are the default.
func TestAMeowProgramsMessagesUseMeowsWords(t *testing.T) {
	UseWords(nil)
	d := TasteLitter(TasteBasket(TasteInt))
	in := NewList(dict("a", NewString("x")))
	if got := decoded(d, in); got != "Err(at [0].a: expected int, found string)" {
		t.Errorf("gave %q", got)
	}
	if got := decoded(d, NewMap(nil)); got != "Err(at the top: expected litter, found basket)" {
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
