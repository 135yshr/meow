package meowrt

import (
	"math"
	"strings"
	"testing"
)

func TestUpperLowerTrim(t *testing.T) {
	tests := []struct {
		name string
		got  Value
		want string
	}{
		{"upper", Upper(NewString("cat")), "CAT"},
		{"upper of empty", Upper(NewString("")), ""},
		{"lower", Lower(NewString("CAT")), "cat"},
		{"trim spaces", Trim(NewString("  cat  ")), "cat"},
		{"trim tabs and newlines", Trim(NewString("\t cat \n")), "cat"},
		{"trim of blank", Trim(NewString("   ")), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got.String() != tt.want {
				t.Errorf("got %q, want %q", tt.got.String(), tt.want)
			}
		})
	}
}

func TestReplace(t *testing.T) {
	// Every occurrence, not just the first.
	got := Replace(NewString("a-b-c"), NewString("-"), NewString("+"))
	if got.String() != "a+b+c" {
		t.Errorf("got %q, want a+b+c", got.String())
	}
}

// An empty search string would have ReplaceAll insert the replacement between
// every character, which is never what was meant.
func TestReplaceRejectsAnEmptySearch(t *testing.T) {
	if _, ok := defectAsFurball(func() Value { return Replace(NewString("cat"), NewString(""), NewString("x")) }).(*Furball); !ok {
		t.Error("expected a Furball")
	}
}

func TestPad(t *testing.T) {
	tests := []struct {
		name  string
		s     string
		width int64
		want  string
	}{
		{"right", "ab", 5, "ab   "},
		{"left", "ab", -5, "   ab"},
		{"exactly wide enough", "abc", 3, "abc"},
		{"already wider is kept whole", "abcdef", 3, "abcdef"},
		{"zero width", "ab", 0, "ab"},
		// Counted in characters, as nibble and track are, so a column lines up
		// for text that is not all ASCII.
		{"counts characters not bytes", "あい", 4, "あい  "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Pad(NewString(tt.s), NewInt(tt.width))
			if got.String() != tt.want {
				t.Errorf("got %q, want %q", got.String(), tt.want)
			}
		})
	}
}

// The width is bounded before its sign is dropped: negating the most negative
// int64 leaves it negative, so checking afterwards would let it through.
func TestPadRejectsAnAbsurdWidth(t *testing.T) {
	for _, width := range []int64{math.MaxInt64, math.MinInt64, maxPad + 1, -maxPad - 1} {
		if _, ok := defectAsFurball(func() Value { return Pad(NewString("a"), NewInt(width)) }).(*Furball); !ok {
			t.Errorf("expected a Furball for a width of %d", width)
		}
	}
}

func TestSort(t *testing.T) {
	tests := []struct {
		name string
		in   *List
		want string
	}{
		{"ints", NewList(NewInt(3), NewInt(1), NewInt(2)), "[1, 2, 3]"},
		{"strings", NewList(NewString("pear"), NewString("apple")), "[apple, pear]"},
		{"floats", NewList(NewFloat(2.5), NewFloat(1.5)), "[1.5, 2.5]"},
		{"ints and floats together", NewList(NewFloat(1.5), NewInt(1)), "[1, 1.5]"},
		{"empty", NewList(), "[]"},
		{"one element", NewList(NewString("only")), "[only]"},
		// Past 2^53 a float64 has no digits left to tell these apart with, so
		// comparing through one would leave them in the order they arrived.
		{
			"whole numbers too large for a float to tell apart",
			NewList(NewInt(9007199254740993), NewInt(9007199254740992)),
			"[9007199254740992, 9007199254740993]",
		},
		{
			"the ends of the int64 range",
			NewList(NewInt(math.MaxInt64), NewInt(math.MinInt64)),
			"[-9223372036854775808, 9223372036854775807]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sort(tt.in); got.String() != tt.want {
				t.Errorf("got %q, want %q", got.String(), tt.want)
			}
		})
	}
}

// Sorting must not disturb the litter it was given, which a program may still
// be holding.
func TestSortLeavesTheOriginalAlone(t *testing.T) {
	original := NewList(NewInt(3), NewInt(1), NewInt(2))

	Sort(original)

	if original.String() != "[3, 1, 2]" {
		t.Errorf("original became %q", original.String())
	}
}

// There is no answer to "is 1 before \"a\"", and inventing one would put a
// program's output at the mercy of which happened to come first.
func TestSortRefusesWhatItCannotOrder(t *testing.T) {
	tests := []struct {
		name string
		in   Value
	}{
		{"numbers and strings", NewList(NewInt(1), NewString("a"))},
		{"baskets", NewList(NewMap(map[string]Value{}), NewMap(map[string]Value{}))},
		// Refused with nothing to compare it to as well, so that a program
		// reading variable-length data does not start failing only once a
		// second element turns up.
		{"a single basket", NewList(NewMap(map[string]Value{}))},
		{"not a litter", NewString("cat")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := defectAsFurball(func() Value { return Sort(tt.in) }).(*Furball); !ok {
				t.Error("expected a Furball")
			}
		})
	}
}

func TestReverse(t *testing.T) {
	if got := Reverse(NewList(NewInt(1), NewInt(2), NewInt(3))); got.String() != "[3, 2, 1]" {
		t.Errorf("got %q, want [3, 2, 1]", got.String())
	}
	if got := Reverse(NewList()); got.String() != "[]" {
		t.Errorf("got %q, want []", got.String())
	}
	if _, ok := defectAsFurball(func() Value { return Reverse(NewString("cat")) }).(*Furball); !ok {
		t.Error("expected a Furball for a non-litter")
	}
}

func TestReverseLeavesTheOriginalAlone(t *testing.T) {
	original := NewList(NewInt(1), NewInt(2))

	Reverse(original)

	if original.String() != "[1, 2]" {
		t.Errorf("original became %q", original.String())
	}
}

func TestRound(t *testing.T) {
	tests := []struct {
		name   string
		x      Value
		places int64
		want   string
	}{
		{"two places", NewFloat(3.14159), 2, "3.14"},
		{"no places", NewFloat(3.14159), 0, "3"},
		// Half away from zero, the arithmetic convention, rather than Go's
		// half-to-even: a reader expects 2.5 to print as 3.
		{"half up", NewFloat(2.5), 0, "3"},
		{"half up from an odd number", NewFloat(3.5), 0, "4"},
		{"half away from zero when negative", NewFloat(-2.5), 0, "-3"},
		// A whole number is already rounded, and stays an Int rather than
		// printing 42.0.
		{"an int is unchanged", NewInt(42), 2, "42"},
		// Rounded on the digits the number reads as. Scaling by a power of ten
		// instead put 1.005 just under 100.5 and answered 1.
		{"a decimal halfway case", NewFloat(1.005), 2, "1.01"},
		{"a decimal halfway case when negative", NewFloat(-1.005), 2, "-1.01"},
		{"carrying through nines", NewFloat(0.999), 2, "1"},
		// Scaling this by ten would overflow to +Inf.
		{"near the top of the range", NewFloat(math.MaxFloat64), 1, "1.7976931348623157e+308"},
		{"fewer digits than asked for", NewFloat(1.5), 6, "1.5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Round(tt.x, NewInt(tt.places))
			if got.String() != tt.want {
				t.Errorf("got %q, want %q", got.String(), tt.want)
			}
		})
	}
}

func TestRoundRejectsPlacesOutOfRange(t *testing.T) {
	for _, places := range []int64{-1, maxRoundPlaces + 1} {
		if _, ok := defectAsFurball(func() Value { return Round(NewFloat(1.5), NewInt(places)) }).(*Furball); !ok {
			t.Errorf("expected a Furball for %d places", places)
		}
	}
}

func TestRoundRejectsANonNumber(t *testing.T) {
	if _, ok := defectAsFurball(func() Value { return Round(NewString("cat"), NewInt(2)) }).(*Furball); !ok {
		t.Error("expected a Furball")
	}
}

// A Furball handed in comes back out, so a failure earlier in a chain is not
// swallowed by the helper it flows into.
// A failure is a value, not a string or a list: a helper handed one is misused,
// which is a defect, not something it passes on.
func TestHelpersRefuseAFurballAsTheirArgument(t *testing.T) {
	boom := &Furball{Message: "boom"}
	tests := []struct {
		name string
		call func() Value
	}{
		{"upper", func() Value { return Upper(boom) }},
		{"lower", func() Value { return Lower(boom) }},
		{"trim", func() Value { return Trim(boom) }},
		{"replace", func() Value { return Replace(boom, NewString("a"), NewString("b")) }},
		{"pad", func() Value { return Pad(boom, NewInt(2)) }},
		{"sort", func() Value { return Sort(boom) }},
		{"reverse", func() Value { return Reverse(boom) }},
		{"round", func() Value { return Round(boom, NewInt(2)) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, ok := defectAsFurball(tt.call).(*Furball)
			if !ok {
				t.Fatal("expected a defect")
			}
			if !strings.Contains(f.Message, "Furball") {
				t.Errorf("got %q, want it to say what it was given", f.Message)
			}
		})
	}
}

// A function whose result may fail leaves its failures in a list as elements.
func TestLickKeepsAFailureAsAnElement(t *testing.T) {
	half := NewFunc("half", func(args ...Value) Value {
		n := args[0].(*Int).Val
		if n%2 == 1 {
			return &Furball{Message: "Hiss! odd, nya~"}
		}
		return NewInt(n / 2)
	})
	got := Lick(NewList(NewInt(2), NewInt(3), NewInt(4)), half).(*List)
	if len(got.Items) != 3 {
		t.Fatalf("got %d elements, want 3", len(got.Items))
	}
	if _, failed := got.Items[1].(*Furball); !failed || got.Items[0].String() != "1" || got.Items[2].String() != "2" {
		t.Errorf("got %s", got)
	}
}
