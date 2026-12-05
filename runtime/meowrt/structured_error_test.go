package meowrt

import (
	"strings"
	"testing"
)

func badDigit(ch string) Value {
	return NewVariant("ParseError", "BadDigit", []string{"ch"}, NewString(ch))
}

// fail(V) with one user-defined value is an error that carries V (#237).
func TestHissWithAUserValueCarriesIt(t *testing.T) {
	v := badDigit("x")
	f, ok := Hiss(v).(*Furball)
	if !ok {
		t.Fatal("Hiss(variant) is not an error")
	}
	if f.Payload != v {
		t.Errorf("payload = %v, want the variant", f.Payload)
	}
	if want := `Hiss! BadDigit("x")`; f.Msg() != want {
		t.Errorf("message = %q, want %q", f.Message, want)
	}
	if !f.Raised {
		t.Error("a structured error is one the program raised")
	}
}

// Anything else keeps the message form: arguments joined with spaces.
func TestHissWithOtherArgumentsIsAMessage(t *testing.T) {
	cases := map[string][]Value{
		"Hiss! just words": {NewString("just words")},
		"Hiss! n 3":        {NewString("n"), NewInt(3)},
		"Hiss! 7":          {NewInt(7)},
		"Hiss! a b":        {NewString("a"), NewString("b")},
	}
	for want, args := range cases {
		f := Hiss(args...).(*Furball)
		if f.Msg() != want || f.Payload != nil {
			t.Errorf("Hiss = %q payload %v, want %q and no payload", f.Msg(), f.Payload, want)
		}
	}
	two := Hiss(badDigit("x"), badDigit("y")).(*Furball)
	if two.Payload != nil {
		t.Error("two arguments make a message, not a structured error")
	}
}

func TestAConstructorPatternTakesApartTheValueAnErrorCarries(t *testing.T) {
	f := Hiss(badDigit("x"))
	if !MatchConstructor(f, "BadDigit", 1) {
		t.Fatal("BadDigit(c) does not match the error")
	}
	if got := ConstructorField(f, 0).String(); got != "x" {
		t.Errorf("field = %q, want x", got)
	}
	if MatchConstructor(f, "Empty", 0) {
		t.Error("Empty matched a BadDigit error")
	}
	// An error that carries only a message, or that the runtime raised, is no
	// constructor of the program's.
	for _, e := range []Value{Hiss(NewString("words")), NewFurball("Hiss! Division by zero, nya~")} {
		if MatchConstructor(e, "BadDigit", 1) {
			t.Errorf("%v matched BadDigit", e)
		}
	}
}

func TestAFieldlessVariantPatternMatchesTheError(t *testing.T) {
	empty := NewVariant("ParseError", "Empty", nil)
	if !MatchValue(Hiss(empty), empty) {
		t.Error("Empty did not match fail(Empty)")
	}
	if MatchValue(Hiss(NewString("Empty")), empty) {
		t.Error("a message matched Empty")
	}
}

// The value survives being handled by gag, being failed again and being raised
// out of a typed function.
func TestTheValueSurvivesGagRaiseAndFailingAgain(t *testing.T) {
	boom := NewFunc("f", func(...Value) Value { return Hiss(badDigit("x")) })
	caught := Gag(boom)
	if !MatchConstructor(caught, "BadDigit", 1) {
		t.Error("gag lost the value")
	}
	if _, ok := caught.(*Furball); !ok {
		t.Fatal("gag did not return the error")
	}
	again := Hiss(caught).(*Furball)
	if again.Payload == nil || again.Handled {
		t.Errorf("failing with the error again: %+v", again)
	}
	typed := Gag(NewFunc("g", func(...Value) Value {
		return NewInt(int64(AsInt(Hiss(badDigit("y")))))
	}))
	if !MatchConstructor(typed, "BadDigit", 1) {
		t.Error("the typed bridge lost the value")
	}
	viaRaise := Gag(NewFunc("h", func(...Value) Value { panic(Raise(badDigit("z"))) }))
	if got := ConstructorField(viaRaise, 0).String(); got != "z" {
		t.Errorf("Raise lost the value: %q", got)
	}
}

func TestAStructuredErrorIsShownAsItsValue(t *testing.T) {
	defer UseWords(nil)
	UseWords(map[string]string{"Hiss!": "error:", "nya~": ""})
	kitty := NewKitty("ParseFailed", []string{"line", "col"}, NewInt(3), NewInt(7))
	for want, v := range map[string]Value{
		`error: BadDigit("x")`:                badDigit("x"),
		"error: ParseFailed{line: 3, col: 7}": kitty,
	} {
		if got := Hiss(v).String(); got != want {
			t.Errorf("shown as %q, want %q", got, want)
		}
	}
	if _, ok := Hiss(badDigit("x")).(*Furball); !ok {
		t.Error("a structured error is not an error value")
	}
}

func deepPayload(depth int) Value {
	v := badDigit("x")
	for i := 0; i < depth; i++ {
		v = NewVariant("Chain", "Link", []string{"next"}, v)
	}
	return v
}

// An error that is caught and never printed does not write out the value it
// carries: that would be work for nothing, and quadratic in how deep the value
// nests.
func TestACaughtStructuredErrorDoesNotFormatItsPayload(t *testing.T) {
	before := payloadFormats.Load()
	f := Hiss(deepPayload(2000)).(*Furball)
	again := Hiss(f).(*Furball)
	handled := markHandled(again)
	func() {
		defer func() { _ = recover() }()
		Propagate(again)
	}()
	if handled.Payload == nil {
		t.Fatal("the handled error lost its value")
	}
	if got := payloadFormats.Load() - before; got != 0 {
		t.Fatalf("the payload was formatted %d times, want 0", got)
	}
	if msg := handled.Msg(); !strings.HasPrefix(msg, "Hiss! Link(Link(") {
		t.Errorf("message = %.30q", msg)
	}
	if got := payloadFormats.Load() - before; got != 1 {
		t.Errorf("asking for the message formatted the payload %d times, want 1", got)
	}
}

// A new type shows as it is built, Code(404), not as the struct it is stored as.
func TestAStructuredErrorShowsAValueAsTheProgramWritesIt(t *testing.T) {
	code := NewKitty("Code", []string{"value"}, NewInt(404))
	pos := NewKitty("P", []string{"line", "col"}, NewInt(3), NewInt(7))
	for want, v := range map[string]Value{
		"Hiss! Code(404)":                  code,
		"Hiss! P{line: 3, col: 7}":         pos,
		"Hiss! P{line: 3, col: Code(404)}": NewKitty("P", []string{"line", "col"}, NewInt(3), code),
	} {
		if got := Hiss(v).(*Furball).Msg(); got != want {
			t.Errorf("message = %q, want %q", got, want)
		}
	}
}
