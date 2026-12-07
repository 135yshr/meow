package meowtest_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
	meowtest "github.com/135yshr/meow/runtime/testing"
)

// A test that fails by panicking reports the panic in the program's voice,
// as one that returns an error does: a typed function's failing builtin
// panics with the raw message, and a report in other words must not show meow's.
func TestAPanickingTestReportsInTheProgramsVoice(t *testing.T) {
	defer meowrt.UseWords(nil)
	meowrt.UseWords(map[string]string{"Hiss!": "error:", "nya~": ""})
	panicking := meowrt.NewFunc("test", func(args ...meowrt.Value) meowrt.Value {
		panic("Hiss! Division by zero, nya~")
	})

	buf, _ := setup(t)
	meowtest.Run(meowrt.NewString("test_divide"), panicking)
	if got := buf.String(); !strings.Contains(got, "FAIL: test_divide - error: Division by zero") || strings.Contains(got, "Hiss!") {
		t.Errorf("Run reported %q", got)
	}

	buf, _ = setup(t)
	meowtest.Catwalk(meowrt.NewString("catwalk_divide"), panicking, meowrt.NewString(""))
	if got := buf.String(); !strings.Contains(got, "FAIL: catwalk_divide - panic: error: Division by zero") || strings.Contains(got, "nya~") {
		t.Errorf("Catwalk reported %q", got)
	}
}

// A value the program set is quoted in an error as it was set, even holding
// what looks like one of meow's markers.
func TestAPropertyConfigErrorQuotesTheValueAsSet(t *testing.T) {
	defer meowrt.UseWords(nil)
	meowrt.UseWords(map[string]string{"Hiss!": "error:", "nya~": ""})
	t.Setenv("MEOW_PROP_COUNT", "a nya~: b")
	_, _, err := meowtest.PropConfig()
	if err == nil || err.Error() != `error: the number of cases must be 1 or more, got "a nya~: b"` {
		t.Errorf("PropConfig: %v", err)
	}
}
