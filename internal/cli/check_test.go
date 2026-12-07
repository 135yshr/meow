package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// checkIn runs check on args, answering the output and the exit status.
func checkIn(t *testing.T, args ...string) (out, errs string, code int) {
	t.Helper()
	prev := d
	d = dialect.Meow
	defer func() { d = prev }()
	var o, e bytes.Buffer
	code = runCheck(args, &o, &e)
	return o.String(), e.String(), code
}

func TestCheckPassesAProvableContract(t *testing.T) {
	needZ3(t)
	path := filepath.Join(t.TempDir(), "f.nyan")
	writeGuardFile(t, filepath.Dir(path), "f.nyan", absMeow)
	out, errs, code := checkIn(t, path)
	if code != 0 || !strings.Contains(out, "proved: abs") || !strings.Contains(out, "All checks passed") || errs != "" {
		t.Errorf("code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

func TestCheckRefusesAStrictFailureMeow(t *testing.T) {
	needZ3(t)
	path := filepath.Join(t.TempDir(), "f.nyan")
	writeGuardFile(t, filepath.Dir(path), "f.nyan", skipMeow)
	out, errs, code := checkIn(t, path)
	if code != 1 || !strings.Contains(out, "skipped: f (") || !strings.Contains(errs, "check refused") {
		t.Errorf("code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

func TestCheckSinceAcceptsTheEqualsForm(t *testing.T) {
	needZ3(t)
	dir := guardRepo(t, map[string]string{"a.nyan": absMeow})
	out, errs, code := checkIn(t, "-since=HEAD", filepath.Join(dir, "a.nyan"))
	if code != 0 || !strings.Contains(out, "No declarations loosened since HEAD") || !strings.Contains(out, "All checks passed") || errs != "" {
		t.Errorf("code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

func TestCheckUnknownFlagIsAnError(t *testing.T) {
	out, errs, code := checkIn(t, "-bogus")
	if code != 1 || !strings.Contains(errs, "Hiss!") || !strings.Contains(errs, "-bogus") || out != "" {
		t.Errorf("code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

func TestCheckBadTimeoutRunsNothing(t *testing.T) {
	_, errs, code := checkIn(t, "-timeout", "soon")
	if code != 1 || !strings.Contains(errs, "-timeout") {
		t.Errorf("code %d\nstderr:\n%s", code, errs)
	}
}
