package interpreter_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/interpreter"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

// failureOf runs a program the way the playground does and describes how it
// ended.
func failureOf(t *testing.T, d *dialect.Dialect, src string) interpreter.Failure {
	t.Helper()
	prog, perrs := parser.New(lexer.New(src, "playground.nyan").Tokens()).Parse()
	if d == dialect.Whisker {
		prog, perrs = whisker.Parse(src, "playground.wsk")
	}
	if len(perrs) > 0 {
		t.Fatalf("parse: %v", perrs)
	}
	ti, errs := checker.NewWithDialect(d).Check(prog)
	if len(errs) > 0 {
		t.Fatalf("check: %v", errs)
	}
	var out bytes.Buffer
	in := interpreter.New(&out)
	in.SetTypeInfo(ti)
	in.SetDialect(d)
	err := in.RunSafe(prog)
	if err == nil {
		t.Fatal("the program ran to the end")
	}
	return interpreter.Describe(err, d)
}

// The framing of a report is in the dialect's voice and its values are the
// program's own: a string that holds Hiss! or nya~ is shown as it is.
func TestADefectsValuesAreNotPutInTheDialectsVoice(t *testing.T) {
	const wsk = "fn f(s String) String\n  requires s == \"\"\n{\n  s\n}\n_ := f(\"Hiss! mine, nya~\")\n"
	f := failureOf(t, dialect.Whisker, wsk)
	if !f.Defect {
		t.Fatal("not a defect")
	}
	if want := `playground.wsk:6:6: contract violated: f requires s == ""` + "\n" + `  s = "Hiss! mine, nya~"`; f.Message != want {
		t.Errorf("message = %q, want %q", f.Message, want)
	}
	const nyan = "meow f(s string) string\n  beg s == \"\"\n{\n  s\n}\nnyan _ = f(\"Hiss! mine, nya~\")\n"
	f = failureOf(t, dialect.Meow, nyan)
	if !strings.Contains(f.Message, `s = "Hiss! mine, nya~"`) || !strings.Contains(f.Message, "Yowl! f's beg was ignored") {
		t.Errorf("message = %q", f.Message)
	}
}

// Whatever came before it, a defect has a heading, in the dialect's voice.
func TestADefectHasAHeadingInTheDialectsVoice(t *testing.T) {
	meow := failureOf(t, dialect.Meow, "meow f(n int) int\n  beg n > 0\n{\n  n\n}\nnyan _ = f(0)\n")
	if want := "--- Yowl! A contract was broken and the program stopped (status 3), nya~ ---"; meow.Heading != want {
		t.Errorf("meow heading = %q, want %q", meow.Heading, want)
	}
	wsk := failureOf(t, dialect.Whisker, "fn f(n Int) Int\n  requires n > 0\n{\n  n\n}\n_ := f(0)\n")
	if want := "--- contract violated: the program stopped (status 3) ---"; wsk.Heading != want {
		t.Errorf("whisker heading = %q, want %q", wsk.Heading, want)
	}
	// An operation that cannot be done is a defect too, voiced the same way.
	oops := failureOf(t, dialect.Whisker, "print(1 / 0)\n")
	if !oops.Defect || oops.Heading != wsk.Heading || !strings.Contains(oops.Message, "Division by zero") {
		t.Errorf("a division by zero is described as %+v", oops)
	}
}

// An overflow names the type in the dialect's spelling: Int and UInt in
// Whisker, int and uint in meow.
func TestAnOverflowNamesTheTypeInTheDialectsSpelling(t *testing.T) {
	tests := []struct {
		d    *dialect.Dialect
		src  string
		want string
	}{
		{dialect.Whisker, "x := 9223372036854775806\nprint(x + 2)\n", "playground.wsk:2:1: error: Integer overflow: 9223372036854775806 + 2 does not fit in an Int"},
		{dialect.Whisker, "u := 1u\nprint(u - 2u)\n", "playground.wsk:2:1: error: Integer overflow: 1 - 2 does not fit in a UInt"},
		{dialect.Meow, "nyan x = 9223372036854775806\nnya(x + 2)\n", "does not fit in an int, nya~"},
	}
	for _, tt := range tests {
		f := failureOf(t, tt.d, tt.src)
		if !f.Defect || !strings.Contains(f.Message, tt.want) {
			t.Errorf("message = %q (defect %v), want it to contain %q", f.Message, f.Defect, tt.want)
		}
	}
}
