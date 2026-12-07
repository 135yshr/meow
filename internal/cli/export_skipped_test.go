package cli

import (
	"strings"
	"testing"
)

const impureMeow = "pounce meow impure(x int) int {\n  nya(x)\n  x\n}\n"

func TestExportReportsAFunctionThatIsNotPure(t *testing.T) {
	_, errOut, code := exportFile(t, absTrill+impureMeow)
	if code != 0 || errOut != "skipped: impure (has side effects)\n" {
		t.Errorf("code %d, stderr %q", code, errOut)
	}
}

func TestExportReportsSkipsInFileOrder(t *testing.T) {
	src := "pounce meow first(x int) int {\n  x\n}\n" +
		"meow loopy(n int) int {\n  nyan t = voice(n)\n  n\n}\n" +
		absTrill
	_, errOut, code := exportFile(t, src)
	got := strings.Split(strings.TrimSpace(errOut), "\n")
	if code != 0 || len(got) != 2 || got[0] != "skipped: first (has side effects)" ||
		!strings.HasPrefix(got[1], "skipped: loopy (") {
		t.Errorf("code %d, stderr:\n%s", code, errOut)
	}
}

func TestExportOfOnlyAFunctionThatIsNotPureFailsAfterSayingSo(t *testing.T) {
	out, errOut, code := exportFile(t, impureMeow)
	if code != 1 || out != "" || !strings.HasPrefix(errOut, "skipped: impure (has side effects)\n") ||
		!strings.Contains(errOut, "No functions to export") {
		t.Errorf("code %d, stdout %q, stderr:\n%s", code, out, errOut)
	}
}

func TestExportHelpNamesTheNewSkips(t *testing.T) {
	help := strings.Join(strings.Fields(helpText(t, "export")), " ")
	for _, want := range []string{"skipped: f (has side effects)"} {
		if !strings.Contains(help, want) {
			t.Errorf("meow help lacks %q:\n%s", want, help)
		}
	}
	if help := helpText(t, "export"); !strings.Contains(help, "(those not marked pounce)") {
		t.Errorf("meow help should say what is not pure in meow's words:\n%s", help)
	}
}
