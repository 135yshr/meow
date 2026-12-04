package meowtest

import (
	"bytes"
	"strings"
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
)

// A property's failure report quotes the input that failed as it was, and
// the program's own message as it was raised: only the runtime's words around
// them are in the program's voice.
func TestAPropertyReportQuotesTheInputAsItWas(t *testing.T) {
	defer meowrt.UseWords(nil)
	meowrt.UseWords(map[string]string{"Hiss!": "error:", "nya~": ""})
	prevOut, prevResults := output, results
	defer func() { output, results = prevOut, prevResults }()
	var buf bytes.Buffer
	output = &buf

	examples := [][]meowrt.Value{{meowrt.NewString("a, nya~: b")}}
	runProp("prop_s", []string{"s"}, []string{"string"}, examples,
		func(args ...meowrt.Value) meowrt.Value {
			return &meowrt.Furball{Message: "Hiss! bad, nya~", Raised: true}
		}, 1, 1, "")

	got := buf.String()
	for _, want := range []string{`s = "a, nya~: b"`, "error: bad, nya~", "FAIL: prop_s - falsified by an example"} {
		if !strings.Contains(got, want) {
			t.Errorf("the report %q does not say %q", got, want)
		}
	}
}

// A property whose program raised the error keeps the program's own text in
// the report, whether the error was returned or raised as a panic out of a
// typed function.
func TestAPropertyReportKeepsARaisedMessage(t *testing.T) {
	defer meowrt.UseWords(nil)
	meowrt.UseWords(map[string]string{"Hiss!": "error:", "nya~": ""})
	prevOut, prevResults := output, results
	defer func() { output, results = prevOut, prevResults }()
	raised := &meowrt.Furball{Message: "Hiss! hello, nya~", Raised: true}
	for name, fn := range map[string]func(args ...meowrt.Value) meowrt.Value{
		"returned": func(args ...meowrt.Value) meowrt.Value { return raised },
		"panicked": func(args ...meowrt.Value) meowrt.Value { panic(meowrt.Raise(meowrt.NewString("hello, nya~"))) },
	} {
		var buf bytes.Buffer
		output = &buf
		runProp("prop_"+name, []string{"n"}, []string{"int"}, nil, fn, 1, 1, "")
		if got := buf.String(); !strings.Contains(got, "error: hello, nya~") {
			t.Errorf("%s: the report %q drops the program's text", name, got)
		}
	}
}
