package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// checkIn runs check on args with the dialect set, answering the output and the
// exit status.
func checkIn(t *testing.T, dl *dialect.Dialect, args ...string) (out, errs string, code int) {
	t.Helper()
	prev := d
	d = dl
	defer func() { d = prev }()
	var o, e bytes.Buffer
	code = runCheck(args, &o, &e)
	return o.String(), e.String(), code
}

// A contract that holds: it needs the first requires to rule out the overflow
// of negating the smallest integer.
const checkCleanWhisker = "fn abs(x Int) Int\n  requires x > 0 - 9223372036854775807\n  ensures result >= 0\n{\n  if x < 0 { 0 - x } else { x }\n}\n"

// A pure function that calls a value of no known type: refused under -strict.
const checkUnknownWhisker = "fn f(g Dynamic, x Int) Int\n  ensures result >= 0\n{\n  _ := g(x)\n  if x < 0 { 0 } else { x }\n}\n"

func TestCheckPassesAProvableContract(t *testing.T) {
	needZ3(t)
	path := filepath.Join(t.TempDir(), "f.nyan")
	writeGuardFile(t, filepath.Dir(path), "f.nyan", absMeow)
	out, errs, code := checkIn(t, dialect.Meow, path)
	if code != 0 || !strings.Contains(out, "proved: abs") || !strings.Contains(out, "All checks passed") || errs != "" {
		t.Errorf("code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

func TestCheckPassesAProvableContractWhisker(t *testing.T) {
	needZ3(t)
	path := filepath.Join(t.TempDir(), "f.wsk")
	writeGuardFile(t, filepath.Dir(path), "f.wsk", checkCleanWhisker)
	out, errs, code := checkIn(t, dialect.Whisker, path)
	if code != 0 || !strings.Contains(out, "proved: abs") || !strings.Contains(out, "All checks passed") || errs != "" {
		t.Errorf("code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

func TestCheckRefusesAStrictFailure(t *testing.T) {
	needZ3(t)
	path := filepath.Join(t.TempDir(), "f.wsk")
	writeGuardFile(t, filepath.Dir(path), "f.wsk", checkUnknownWhisker)
	out, errs, code := checkIn(t, dialect.Whisker, path)
	if code != 1 || !strings.Contains(errs, "cannot call g, whose type is not known") || !strings.Contains(errs, "check refused") {
		t.Errorf("code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

func TestCheckRefusesAStrictFailureMeow(t *testing.T) {
	needZ3(t)
	path := filepath.Join(t.TempDir(), "f.nyan")
	writeGuardFile(t, filepath.Dir(path), "f.nyan", skipMeow)
	out, errs, code := checkIn(t, dialect.Meow, path)
	if code != 1 || !strings.Contains(out, "skipped: f (") || !strings.Contains(errs, "check refused") {
		t.Errorf("code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

// Without -since, guard does not run: the clause removed here is not seen.
func TestCheckWithoutSinceDoesNotGuard(t *testing.T) {
	needZ3(t)
	old := "fn abs(x Int) Int\n  requires x > 0 - 9223372036854775807\n  requires x < 100\n  ensures result >= 0\n{\n  if x < 0 { 0 - x } else { x }\n}\n"
	dir := guardRepo(t, map[string]string{"a.wsk": old})
	writeGuardFile(t, dir, "a.wsk", checkCleanWhisker)
	out, errs, code := checkIn(t, dialect.Whisker, filepath.Join(dir, "a.wsk"))
	if code != 0 || strings.Contains(out, "removed or changed") || errs != "" {
		t.Errorf("without -since the change is only verified; code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

func TestCheckSinceRefusesADeletedClause(t *testing.T) {
	needZ3(t)
	// The old version has a second, redundant requires; the new one drops it and
	// still verifies, so only guard can refuse it.
	old := "fn abs(x Int) Int\n  requires x > 0 - 9223372036854775807\n  requires x < 100\n  ensures result >= 0\n{\n  if x < 0 { 0 - x } else { x }\n}\n"
	dir := guardRepo(t, map[string]string{"a.wsk": old})
	writeGuardFile(t, dir, "a.wsk", checkCleanWhisker)
	out, errs, code := checkIn(t, dialect.Whisker, "-since", "HEAD", filepath.Join(dir, "a.wsk"))
	if code != 1 || !strings.Contains(out, "proved: abs") || !strings.Contains(out, "requires removed or changed: x < 100") || !strings.Contains(errs, "check refused") {
		t.Errorf("verify passes and guard refuses; code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

func TestCheckSinceAcceptsTheEqualsForm(t *testing.T) {
	needZ3(t)
	dir := guardRepo(t, map[string]string{"a.nyan": absMeow})
	out, errs, code := checkIn(t, dialect.Meow, "-since=HEAD", filepath.Join(dir, "a.nyan"))
	if code != 0 || !strings.Contains(out, "No declarations loosened since HEAD") || !strings.Contains(out, "All checks passed") || errs != "" {
		t.Errorf("code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

func TestCheckUnknownFlagIsAnError(t *testing.T) {
	out, errs, code := checkIn(t, dialect.Meow, "-bogus")
	if code != 1 || !strings.Contains(errs, "Hiss!") || !strings.Contains(errs, "-bogus") || out != "" {
		t.Errorf("code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

func TestCheckBadTimeoutRunsNothing(t *testing.T) {
	_, errs, code := checkIn(t, dialect.Meow, "-timeout", "soon")
	if code != 1 || !strings.Contains(errs, "-timeout") {
		t.Errorf("code %d\nstderr:\n%s", code, errs)
	}
}

func TestCheckHelpIsWhiskersOwn(t *testing.T) {
	got := helpText(t, dialect.Whisker, "check")
	for _, word := range []string{"beg", "vow", "pounce", "meow", "Meow", "nab"} {
		if strings.Contains(got, word) {
			t.Errorf("whisker help check mentions %q:\n%s", word, got)
		}
	}
	if !strings.Contains(got, "whisker check -since") || !strings.Contains(got, "z3") {
		t.Errorf("whisker help check:\n%s", got)
	}
}
