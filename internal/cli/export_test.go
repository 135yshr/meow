package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// exportFile writes src to a file of the dialect's extension and runs export on
// it.
func exportFile(t *testing.T, dl *dialect.Dialect, src string, extra ...string) (stdout, stderr string, code int) {
	t.Helper()
	prev := d
	d = dl
	defer func() { d = prev }()
	path := filepath.Join(t.TempDir(), "f"+dl.Ext)
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	args := append([]string{"lean", path}, extra...)
	code = runExport(args, &out, &errOut)
	return out.String(), errOut.String(), code
}

const absTrill = "trill meow abs(x int) int\n  beg x > 0 - 9223372036854775807\n  vow prey >= 0\n{\n  sniff (x < 0) { bring 0 - x }\n  bring x\n}\n"

func TestExportLeanWritesToStandardOutput(t *testing.T) {
	out, _, code := exportFile(t, dialect.Meow, absTrill)
	if code != 0 || !strings.Contains(out, "def abs (x : Int64) : Int64 :=") || !strings.Contains(out, "theorem abs_ensures_1") {
		t.Errorf("code %d:\n%s", code, out)
	}
}

func TestExportLeanToAFile(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "abs.lean")
	out, _, code := exportFile(t, dialect.Meow, absTrill, "-o", dest)
	if code != 0 || out != "" {
		t.Errorf("code %d, stdout %q", code, out)
	}
	data, err := os.ReadFile(dest)
	if err != nil || !strings.Contains(string(data), "def abs") {
		t.Errorf("file: %v\n%s", err, data)
	}
}

func TestExportSaysWhatItSkipped(t *testing.T) {
	_, errOut, code := exportFile(t, dialect.Meow, absTrill+"trill meow loopy(n int) int {\n  purr i (n) {\n    nyan t = i\n  }\n  bring n\n}\n")
	if code != 0 || !strings.Contains(errOut, "skipped: loopy (") || !strings.Contains(errOut, "loop") {
		t.Errorf("a skip is on stderr and is not a failure; code %d:\n%s", code, errOut)
	}
}

func TestExportWithNothingToWriteFails(t *testing.T) {
	_, errOut, code := exportFile(t, dialect.Meow, "meow f(x int) int {\n  bring x\n}\n")
	if code == 0 || !strings.Contains(errOut, "No functions to export") {
		t.Errorf("code %d:\n%s", code, errOut)
	}
}

func TestExportOfAnotherFormatListsTheFormats(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := runExport([]string{"coq", "x.nyan"}, &out, &errOut); code == 0 ||
		!strings.Contains(errOut.String(), "Hiss!") || !strings.Contains(errOut.String(), "lean") {
		t.Errorf("code %d:\n%s", code, errOut.String())
	}
}

func TestWhiskerExportsWhatMeowDoes(t *testing.T) {
	wsk := "pure fn abs(x int) int\n  requires x > -9223372036854775807\n  ensures result >= 0\n{\n  if x < 0 { return -x }\n  return x\n}\n"
	meow := "trill meow abs(x int) int\n  beg x > -9223372036854775807\n  vow prey >= 0\n{\n  sniff (x < 0) { bring -x }\n  bring x\n}\n"
	w, _, wcode := exportFile(t, dialect.Whisker, wsk)
	m, _, mcode := exportFile(t, dialect.Meow, meow)
	if w != m || wcode != 0 || mcode != 0 {
		t.Errorf("whisker (%d):\n%s\nmeow (%d):\n%s", wcode, w, mcode, m)
	}
}
