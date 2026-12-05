package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/whisker"
)

func recoverErrors(t *testing.T, src string) string {
	t.Helper()
	prog, perrs := whisker.Parse(src, "t.wsk")
	if len(perrs) > 0 {
		t.Fatal(perrs)
	}
	_, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error() + "\n")
	}
	return b.String()
}

// A leftover recover whose fallback is a function must not send the user to
// `x catch fallback`, which would return the function instead of calling it.
func TestLeftoverRecoverWithAFunctionSuggestsTheHandlerForm(t *testing.T) {
	prelude := "fn report(err error) int { return 9 }\nfn parse(s string) int | error {\n  return err(\"e\")\n}\n"
	for name, src := range map[string]string{
		"call":  prelude + "a := recover(parse(\"\"), report)\n",
		"piped": prelude + "a := parse(\"\") |> recover(report)\n",
	} {
		got := recoverErrors(t, src)
		if !strings.Contains(got, "x catch err { report(err) }") {
			t.Errorf("%s: errors:\n%s\nwant x catch err { report(err) }", name, got)
		}
		if strings.Contains(got, "x catch fallback") {
			t.Errorf("%s: still suggests x catch fallback:\n%s", name, got)
		}
	}
	got := recoverErrors(t, "fn parse(s string) int | error {\n  return err(\"e\")\n}\na := recover(parse(\"\"), 0)\n")
	if !strings.Contains(got, "x catch fallback") {
		t.Errorf("value fallback: errors:\n%s", got)
	}
}
