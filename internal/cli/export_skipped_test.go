package cli

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

const impureMeow = "pounce meow impure(x int) int {\n  nya(x)\n  bring x\n}\n"

func TestExportReportsAFunctionThatIsNotPure(t *testing.T) {
	_, errOut, code := exportFile(t, dialect.Meow, absTrill+impureMeow)
	if code != 0 || errOut != "skipped: impure (has side effects)\n" {
		t.Errorf("code %d, stderr %q", code, errOut)
	}
}

func TestExportReportsAMethodAndKeepsFileOrder(t *testing.T) {
	src := "pounce meow first(x int) int {\n  bring x\n}\n" +
		"kitty Cat { name: string }\ngroom Cat {\n  meow show() string { bring self.name }\n}\n" +
		"meow loopy(n int) int {\n  nyan t = to_string(n)\n  bring n\n}\n" +
		absTrill
	_, errOut, code := exportFile(t, dialect.Meow, src)
	got := strings.Split(strings.TrimSpace(errOut), "\n")
	if code != 0 || len(got) != 3 || got[0] != "skipped: first (has side effects)" ||
		got[1] != "skipped: Cat.show (a method)" || !strings.HasPrefix(got[2], "skipped: loopy (") {
		t.Errorf("code %d, stderr:\n%s", code, errOut)
	}
}

func TestExportOfOnlyAFunctionThatIsNotPureFailsAfterSayingSo(t *testing.T) {
	out, errOut, code := exportFile(t, dialect.Meow, impureMeow)
	if code != 1 || out != "" || !strings.HasPrefix(errOut, "skipped: impure (has side effects)\n") ||
		!strings.Contains(errOut, "No functions to export") {
		t.Errorf("code %d, stdout %q, stderr:\n%s", code, out, errOut)
	}
}

func TestWhiskerReportsWhatMeowDoes(t *testing.T) {
	src := "type Cat struct { name string }\nfn (c Cat) show() string { return c.name }\n" +
		"effect fn impure(x int) int {\n  print(x)\n  return x\n}\n" +
		"fn id(x int) int { return x }\n"
	out, errOut, code := exportFile(t, dialect.Whisker, src)
	if code != 0 || out == "" || errOut != "skipped: Cat.show (a method)\nskipped: impure (has side effects)\n" {
		t.Errorf("code %d, stderr %q", code, errOut)
	}
	_, errOut, code = exportFile(t, dialect.Whisker, "effect fn impure(x int) int {\n  print(x)\n  return x\n}\n")
	if code != 1 || !strings.HasPrefix(errOut, "skipped: impure (has side effects)\n") {
		t.Errorf("code %d, stderr %q", code, errOut)
	}
}

func TestExportHelpNamesTheNewSkips(t *testing.T) {
	for _, dl := range []*dialect.Dialect{dialect.Meow, dialect.Whisker} {
		help := strings.Join(strings.Fields(helpText(t, dl, "export")), " ")
		for _, want := range []string{"skipped: f (has side effects)", "skipped: T.m (a method)"} {
			if !strings.Contains(help, want) {
				t.Errorf("%s help lacks %q:\n%s", dl.Name, want, help)
			}
		}
	}
	if help := helpText(t, dialect.Meow, "export"); !strings.Contains(help, "(those not marked pounce)") {
		t.Errorf("meow help should say what is not pure in meow's words:\n%s", help)
	}
	if help := helpText(t, dialect.Whisker, "export"); !strings.Contains(help, "(those not marked effect)") {
		t.Errorf("whisker help should say what is not pure in its own words:\n%s", help)
	}
}
