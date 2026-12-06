package meowrt

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// A report is printed line by line, so a value in it is always one line, with
// every control character written out: nothing a value holds can start a line
// of its own or move the cursor.
func TestAReportShowsEachValueOnOneLine(t *testing.T) {
	for name, tt := range map[string]struct {
		val  Value
		want string
	}{
		"a string":          {NewString("a\nb"), `"a\nb"`},
		"an escape":         {NewString("\x1b[31mred"), `"\x1b[31mred"`},
		"a nested string":   {NewList(NewString("a\nb"), NewInt(1)), `["a\nb", 1]`},
		"a nested escape":   {NewList(NewString("\x1b[2J")), `["\x1b[2J"]`},
		"a dict":            {NewMap(map[string]Value{"k": NewString("x\ny"), "a": NewInt(1)}), `{a: 1, k: "x\ny"}`},
		"a dict key":        {NewMap(map[string]Value{"k\nz": NewInt(1)}), `{k\nz: 1}`},
		"a struct":          {NewKitty("P", []string{"name"}, NewString("a\r\nb")), `P{name: "a\r\nb"}`},
		"a variant":         {NewVariant("Opt", "Some", []string{"v"}, NewString("a\tb")), `Some("a\tb")`},
		"a quote":           {NewList(NewString(`say "hi"`)), `["say \"hi\""]`},
		"multi-byte":        {NewList(NewString("日本語\n")), `["日本語\n"]`},
		"a separator":       {NewString("a\u2028b"), "\"a\\u2028b\""},
		"a furball":         {&Furball{Message: "Hiss! a\nb"}, `Hiss! a\nb`},
		"an ordinary value": {NewInt(7), `7`},
	} {
		t.Run(name, func(t *testing.T) {
			got := Shorten(tt.val)
			if got != tt.want {
				t.Errorf("Shorten = %q, want %q", got, tt.want)
			}
			if strings.ContainsAny(got, "\n\r\x1b") {
				t.Errorf("%q is not one line of plain text", got)
			}
		})
	}
}

func TestAReportWithAnAwkwardValueIsExactlyItsLines(t *testing.T) {
	v := violation(t, func() {
		Violated(KindBeg, "f", "c", "p:1:1", "xs", NewList(NewString("one\nHiss! fake, nya~")), "n", NewInt(3))
	})
	if lines := strings.Split(v.Report(), "\n"); len(lines) != 3 {
		t.Errorf("report has %d lines, want 3:\n%s", len(lines), v.Report())
	}
	items := v.Value().(*Kitty).Fields["values"].(*Map).Items
	if got := items["xs"].(*List).Items[0].(*String).Val; got != "one\nHiss! fake, nya~" {
		t.Errorf("the values field holds %q, want the real value", got)
	}
}

// A value cut at 80 characters is cut where the text is still well formed: a
// string that was cut is closed first, and then comes the ellipsis.
func TestACutValueIsClosedBeforeTheEllipsis(t *testing.T) {
	long := strings.Repeat("x", 200)
	for name, tt := range map[string]struct {
		val  Value
		want string
	}{
		"a string":       {NewString(long), `"` + strings.Repeat("x", 78) + `"…`},
		"multi-byte":     {NewString(strings.Repeat("日", 200)), `"` + strings.Repeat("日", 78) + `"…`},
		"not in a split": {NewString(strings.Repeat("\n", 200)), `"` + strings.Repeat(`\n`, 39) + `"…`},
	} {
		t.Run(name, func(t *testing.T) {
			got := Shorten(tt.val)
			if got != tt.want {
				t.Errorf("Shorten = %q, want %q", got, tt.want)
			}
			if utf8.RuneCountInString(strings.TrimSuffix(got, "…")) > 80 || !utf8.ValidString(got) {
				t.Errorf("%q is longer than 80 characters or not valid text", got)
			}
		})
	}
	// A list cut inside a string closes that string.
	list := NewList(NewString(strings.Repeat("y", 100)))
	got := Shorten(list)
	if want := `["` + strings.Repeat("y", 77) + `"…`; got != want {
		t.Errorf("a cut list = %q, want %q", got, want)
	}
	// A value that fits is not cut, at exactly 80.
	exact := NewString(strings.Repeat("z", 78))
	if got := Shorten(exact); got != `"`+strings.Repeat("z", 78)+`"` {
		t.Errorf("a value of exactly 80 was cut: %q", got)
	}
}

// Showing 80 characters of a huge value does not write the whole of it out.
func TestAHugeValueIsNotWrittenOutInFull(t *testing.T) {
	items := make([]Value, 5_000_000)
	for i := range items {
		items[i] = NewString("item")
	}
	start := time.Now()
	got := Shorten(NewList(items...))
	if !strings.HasSuffix(got, "…") || utf8.RuneCountInString(got) > 81 {
		t.Errorf("Shorten = %q", got)
	}
	if took := time.Since(start); took > 200*time.Millisecond {
		t.Errorf("took %v: the value was written out in full", took)
	}
	huge := NewString(strings.Repeat("日本", 20_000_000))
	start = time.Now()
	_ = Shorten(huge)
	if took := time.Since(start); took > 200*time.Millisecond {
		t.Errorf("a huge string took %v", took)
	}
}
