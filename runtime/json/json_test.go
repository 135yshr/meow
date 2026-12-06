package json

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
)

func TestUnravelScalars(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"string", `"cat"`, "cat"},
		{"true", "true", "true"},
		{"false", "false", "false"},
		{"null", "null", "()"},
		{"whole number", "42", "42"},
		{"negative whole number", "-7", "-7"},
		{"fraction", "2.5", "2.5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flat(Unravel(meowrt.NewString(tt.in)))
			if got.String() != tt.want {
				t.Errorf("got %q, want %q", got.String(), tt.want)
			}
		})
	}
}

// JSON has one number type and Meow has two. A whole value has to come back as
// an Int, or an id read from an API arrives reading 42.0.
func TestWholeNumbersBecomeInts(t *testing.T) {
	got := flat(Unravel(meowrt.NewString(`{"id": 42}`)))
	m, ok := got.(*meowrt.Map)
	if !ok {
		t.Fatalf("got %T, want a Map", got)
	}
	if _, ok := m.Items["id"].(*meowrt.Int); !ok {
		t.Errorf("id is %T, want *meowrt.Int", m.Items["id"])
	}
}

func TestFractionsStayFloats(t *testing.T) {
	got := flat(Unravel(meowrt.NewString(`{"ratio": 2.5}`)))
	m := got.(*meowrt.Map)
	if _, ok := m.Items["ratio"].(*meowrt.Float); !ok {
		t.Errorf("ratio is %T, want *meowrt.Float", m.Items["ratio"])
	}
}

// float64 cannot hold an int64 exactly past 2^53, so decoding every number
// through one silently corrupted large ids: 9007199254740993 came back as
// ...992, and MaxInt64 came back negative.
func TestLargeIntegersAreExact(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{"two to the 53 plus one", "9007199254740993"},
		{"max int64", strconv.FormatInt(math.MaxInt64, 10)},
		{"min int64", strconv.FormatInt(math.MinInt64, 10)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flat(Unravel(meowrt.NewString(tt.in)))
			if _, ok := got.(*meowrt.Int); !ok {
				t.Fatalf("got %T, want *meowrt.Int", got)
			}
			if got.String() != tt.in {
				t.Errorf("got %s, want %s", got.String(), tt.in)
			}
		})
	}
}

// Past int64 there is nothing exact left to offer. JSON numbers have no bound,
// so this reads as a Float rather than being refused — the same answer most
// readers give, and better than rejecting a valid document.
func TestIntegersBeyondInt64BecomeFloats(t *testing.T) {
	got := flat(Unravel(meowrt.NewString("99999999999999999999")))

	if _, ok := got.(*meowrt.Float); !ok {
		t.Errorf("got %T, want *meowrt.Float", got)
	}
}

// Decode stops at the end of the first value, so trailing text would otherwise
// go unnoticed.
func TestTrailingTextIsRejected(t *testing.T) {
	if !isMalformed(flat(Unravel(meowrt.NewString(`{"a":1} nonsense`)))) {
		t.Error("expected Malformed for text after the value")
	}
}

func TestUnravelNested(t *testing.T) {
	got := flat(Unravel(meowrt.NewString(`{"hits": [{"marker": "m1"}], "count": 1}`)))
	m, ok := got.(*meowrt.Map)
	if !ok {
		t.Fatalf("got %T, want a Map", got)
	}
	hits, ok := m.Items["hits"].(*meowrt.List)
	if !ok {
		t.Fatalf("hits is %T, want a List", m.Items["hits"])
	}
	if hits.Len() != 1 {
		t.Fatalf("got %d hits, want 1", hits.Len())
	}
	first := hits.Items[0].(*meowrt.Map)
	if first.Items["marker"].String() != "m1" {
		t.Errorf("marker = %q, want m1", first.Items["marker"].String())
	}
}

// Text that is not JSON is a JsonError rather than a panic: a reply turns out to
// be an HTML error page from a proxy often enough that a program has to be able
// to recover from it.
func TestUnravelRejectsNonJSON(t *testing.T) {
	tests := []struct {
		name string
		in   meowrt.Value
	}{
		{"html", meowrt.NewString("<html>nope</html>")},
		{"empty", meowrt.NewString("")},
		{"truncated object", meowrt.NewString("{unclosed")},
		{"not a string", meowrt.NewInt(1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !isMalformed(flat(Unravel(tt.in))) {
				t.Error("expected Malformed")
			}
		})
	}
}

func TestWind(t *testing.T) {
	tests := []struct {
		name string
		in   meowrt.Value
		want string
	}{
		{"string", meowrt.NewString("text"), `"text"`},
		{"int", meowrt.NewInt(1), "1"},
		{"bool", meowrt.NewBool(true), "true"},
		{"unit", meowrt.NewUnit(), "null"},
		{"litter", meowrt.NewList(meowrt.NewInt(1), meowrt.NewInt(2)), "[1,2]"},
		{"basket", meowrt.NewMap(map[string]meowrt.Value{"a": meowrt.NewInt(1)}), `{"a":1}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flat(Wind(tt.in))
			if got.String() != tt.want {
				t.Errorf("got %q, want %q", got.String(), tt.want)
			}
		})
	}
}

// Saying so beats writing something that reads back as a different value.
func TestWindRejectsShapelessValues(t *testing.T) {
	got := flat(Wind(meowrt.NewFunc("f", func(args ...meowrt.Value) meowrt.Value { return meowrt.NewUnit() })))
	if !isMalformed(got) {
		t.Error("expected Malformed")
	}
}

// A round trip preserves every value, but not the order the keys were written
// in: a basket is a Go map, which has no order, so the keys come back sorted.
// A litter's order is preserved, being a sequence.
func TestRoundTrip(t *testing.T) {
	original := `{"n":1,"nested":{"s":"two"},"list":[1,2]}`
	want := `{"list":[1,2],"n":1,"nested":{"s":"two"}}`

	got := flat(Wind(flat(Unravel(meowrt.NewString(original)))))
	if got.String() != want {
		t.Errorf("got %q, want %q", got.String(), want)
	}
}

// A document may be nested as deeply as its source asks, which would recurse
// until the stack ran out.
func TestUnravelBoundsNesting(t *testing.T) {
	deep := strings.Repeat("[", maxDepth+50) + strings.Repeat("]", maxDepth+50)

	if !isMalformed(flat(Unravel(meowrt.NewString(deep)))) {
		t.Error("expected Malformed for a document nested past the bound")
	}
}

func TestArityErrorsAreMalformed(t *testing.T) {
	tests := []struct {
		name string
		got  meowrt.Value
	}{
		{"unravel with no argument", flat(Unravel())},
		{"unravel with two", flat(Unravel(meowrt.NewString("1"), meowrt.NewString("2")))},
		{"wind with no argument", flat(Wind())},
		{"wind with two", flat(Wind(meowrt.NewInt(1), meowrt.NewInt(2)))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !isMalformed(tt.got) {
				t.Errorf("expected Malformed, got %s", tt.got.String())
			}
		})
	}
}

// isMalformed reports whether v is the Malformed(message) of a JsonError.
func isMalformed(v meowrt.Value) bool {
	k, ok := v.(*meowrt.Kitty)
	return ok && k.Sum == "JsonError" && k.TypeName == "Malformed" && len(k.Fields) == 1
}

// flat is what a call came back with: the value inside an Ok, or the error
// inside an Err, so that a test reads either as it is.
func flat(v meowrt.Value) meowrt.Value {
	if meowrt.IsErr(v) {
		return meowrt.TryError(v)
	}
	if k, ok := v.(*meowrt.Kitty); ok && k.Sum == meowrt.SumResult && k.TypeName == meowrt.VariantOk {
		return meowrt.TryValue(v)
	}
	return v
}
