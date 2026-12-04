package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// verifyFile writes src to a file of the dialect's extension and runs verify on
// it, answering the output and the exit status.
func verifyFile(t *testing.T, dl *dialect.Dialect, src string, flags ...string) (output string, code int) {
	t.Helper()
	prev := d
	d = dl
	defer func() { d = prev }()
	path := filepath.Join(t.TempDir(), "f"+dl.Ext)
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code = runVerify(append(flags, path), &out, &errOut)
	return out.String() + errOut.String(), code
}

func needZ3(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("z3"); err != nil {
		t.Skip("z3 is not installed")
	}
}

const absMeow = `trill meow abs(x int) int
  beg x > 0 - 9223372036854775807
  vow prey >= 0
{
  sniff (x < 0) { bring 0 - x }
  bring x
}
`

const absOverflowMeow = `trill meow abs(x int) int
  vow prey >= 0
{
  sniff (x < 0) { bring 0 - x }
  bring x
}
`

func TestVerifyProvesAContractThatHolds(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Meow, absMeow)
	if code != 0 || !strings.Contains(out, "proved: abs") {
		t.Errorf("code %d:\n%s", code, out)
	}
}

func TestVerifyFindsTheOverflow(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Meow, absOverflowMeow)
	if code == 0 || !strings.Contains(out, "counterexample: abs (x = -9223372036854775808)") {
		t.Errorf("code %d:\n%s", code, out)
	}
}

func TestVerifySkipsWhatItCannotTranslate(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Meow, "trill meow f(n int) int\n  vow prey >= 0\n{\n  purr i (n) {\n    nyan t = i\n  }\n  bring n\n}\n")
	if code != 0 || !strings.Contains(out, "skipped: f (") || !strings.Contains(out, "loop") {
		t.Errorf("a skip has a reason and no effect on the status; code %d:\n%s", code, out)
	}
}

func TestVerifyHasNothingToDoWithoutContracts(t *testing.T) {
	needZ3(t)
	out, code := verifyFile(t, dialect.Meow, "meow f(x int) int {\n  bring x\n}\ntrill meow g(x int) int {\n  bring x\n}\n")
	if code != 0 || !strings.Contains(out, "No functions to verify") {
		t.Errorf("code %d:\n%s", code, out)
	}
}

func TestVerifyWhiskerSaysWhatMeowSays(t *testing.T) {
	needZ3(t)
	wsk := "pure fn abs(x int) int\n  ensures result >= 0\n{\n  if x < 0 { return -x }\n  return x\n}\n"
	w, wcode := verifyFile(t, dialect.Whisker, wsk)
	m, mcode := verifyFile(t, dialect.Meow, absOverflowMeow)
	if w != m || wcode != mcode {
		t.Errorf("whisker (%d):\n%s\nmeow (%d):\n%s", wcode, w, mcode, m)
	}
}

func TestVerifyTimeoutFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := runVerify([]string{"-timeout", "soon"}, &out, &errOut); code == 0 || !strings.Contains(errOut.String(), "-timeout") {
		t.Errorf("a bad -timeout is an error:\n%s", errOut.String())
	}
	if _, err := parseTimeout("30"); err != nil {
		t.Errorf("a bare number is seconds: %v", err)
	}
	if got, _ := parseTimeout("500ms"); got.Milliseconds() != 500 {
		t.Errorf("500ms parsed as %v", got)
	}
}

func TestVerifyWithoutZ3TellsHowToInstallIt(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	var out, errOut bytes.Buffer
	code := runVerify([]string{"anything.nyan"}, &out, &errOut)
	if code == 0 || !strings.Contains(errOut.String(), "Hiss!") || !strings.Contains(errOut.String(), "z3") ||
		!strings.Contains(errOut.String(), "pip install z3-solver") {
		t.Errorf("code %d:\n%s", code, errOut.String())
	}
}

func TestHelpVerify(t *testing.T) {
	prev := d
	d = dialect.Meow
	defer func() { d = prev }()
	out, _ := os.CreateTemp(t.TempDir(), "help")
	defer out.Close()
	oldOut, oldErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = out, out
	defer func() { os.Stdout, os.Stderr = oldOut, oldErr }()
	printSubcommandHelp("verify")
	os.Stdout, os.Stderr = oldOut, oldErr
	data, _ := os.ReadFile(out.Name())
	if !strings.Contains(string(data), "Usage: ") || !strings.Contains(string(data), "verify") {
		t.Errorf("help:\n%s", data)
	}
}
