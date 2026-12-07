package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
)

// guardSources are the same program in each dialect, with its pieces to vary.
type guardSyntax struct {
	dl  *dialect.Dialect
	fn  func(name, contract string, effect bool) string
	imp func(path string) string
	req string
	ens string
	eff string
}

var guardSyntaxes = []guardSyntax{
	{
		dl: dialect.Meow,
		fn: func(name, contract string, effect bool) string {
			kw := "meow"
			if effect {
				kw = "pounce meow"
			}
			return kw + " " + name + "(a int, b int) int\n" + contract + "{\n  a\n}\n"
		},
		imp: func(p string) string { return "nab go \"" + p + "\"\n" },
		req: "beg", ens: "vow", eff: "pounce",
	},
	{
		dl: dialect.Whisker,
		fn: func(name, contract string, effect bool) string {
			kw := "fn"
			if effect {
				kw = "effect fn"
			}
			return kw + " " + name + "(a Int, b Int) Int\n" + contract + "{\n  a\n}\n"
		},
		imp: func(p string) string { return "import go \"" + p + "\"\n" },
		req: "requires", ens: "ensures", eff: "effect",
	},
}

func (s guardSyntax) clauses(req, ens []string) string {
	var b strings.Builder
	for _, r := range req {
		b.WriteString("  " + s.req + " " + r + "\n")
	}
	for _, e := range ens {
		b.WriteString("  " + s.ens + " " + e + "\n")
	}
	return b.String()
}

func parseGuard(t *testing.T, dl *dialect.Dialect, src string) *ast.Program {
	t.Helper()
	prev := d
	d = dl
	defer func() { d = prev }()
	prog, errs := parseFile(src, "x"+dl.Ext)
	if len(errs) > 0 {
		t.Fatalf("%s does not parse: %v\n%s", dl.Name, errs, src)
	}
	return prog
}

func guardDiff(t *testing.T, s guardSyntax, oldSrc, newSrc string) []string {
	t.Helper()
	return guardCompare(s.dl, "f"+s.dl.Ext, parseGuard(t, s.dl, oldSrc), parseGuard(t, s.dl, newSrc))
}

func TestGuardCompare(t *testing.T) {
	for _, s := range guardSyntaxes {
		t.Run(s.dl.Name, func(t *testing.T) {
			f := "f" + s.dl.Ext
			withBoth := s.clauses([]string{"b != 0", "a > 0"}, []string{"result >= 0"})
			if s.dl == dialect.Meow {
				withBoth = strings.ReplaceAll(withBoth, "result", "prey")
			}
			ensOnly := strings.ReplaceAll(s.clauses(nil, []string{"result >= 0"}), "result", map[bool]string{true: "prey", false: "result"}[s.dl == dialect.Meow])
			base := s.fn("divide", withBoth, false)

			cases := []struct {
				name     string
				old, new string
				want     []string // substrings of the lines, in order; nil means clean
			}{
				{"unchanged", base, base, nil},
				{"clause added", base, s.fn("divide", withBoth+s.clauses([]string{"a < 100"}, nil), false), nil},
				{"clauses reordered", base, s.fn("divide", s.clauses([]string{"a > 0", "b != 0"}, nil)+strings.Join(strings.Split(strings.TrimSpace(ensOnly), "\n"), "\n")+"\n", false), nil},
				{"requires removed", base, s.fn("divide", s.clauses([]string{"a > 0"}, nil)+ensOnly, false),
					[]string{f + ": divide: " + s.req + " removed or changed: b != 0"}},
				{"requires changed", base, s.fn("divide", s.clauses([]string{"b != 1", "a > 0"}, nil)+ensOnly, false),
					[]string{s.req + " removed or changed: b != 0"}},
				{"ensures removed", base, s.fn("divide", s.clauses([]string{"b != 0", "a > 0"}, nil), false),
					[]string{s.ens + " removed or changed"}},
				{"made effectful", base, s.fn("divide", withBoth, true),
					[]string{f + ": divide: was pure, now " + s.eff}},
				{"effect made pure is fine", s.fn("divide", withBoth, true), base, nil},
				{"contracted function removed", base, s.fn("other", withBoth, false),
					[]string{f + ": divide: removed, it had a contract"}},
				{"function without contract removed", s.fn("plain", "", false), s.fn("other", "", false), nil},
				{"go import added", s.fn("f", "", false), s.imp("os") + s.fn("f", "", false),
					[]string{f + `: go import added: "os"`}},
				{"go import removed", s.imp("os") + s.fn("f", "", false), s.fn("f", "", false), nil},
				{"go import kept", s.imp("os") + s.fn("f", "", false), s.imp("os") + s.fn("f", "", false), nil},
			}
			for _, c := range cases {
				t.Run(c.name, func(t *testing.T) {
					got := guardDiff(t, s, c.old, c.new)
					if len(got) != len(c.want) {
						t.Fatalf("got %q, want lines containing %q", got, c.want)
					}
					for i, w := range c.want {
						if !strings.Contains(got[i], w) {
							t.Errorf("line %d: %q does not contain %q", i, got[i], w)
						}
					}
				})
			}
		})
	}
}

func TestGuardRepeatedClauseCounts(t *testing.T) {
	s := guardSyntaxes[0]
	two := s.fn("f", s.clauses([]string{"a > 0", "a > 0"}, nil), false)
	one := s.fn("f", s.clauses([]string{"a > 0"}, nil), false)
	if got := guardDiff(t, s, two, one); len(got) != 1 {
		t.Errorf("dropping a repeated clause is a loosening: %q", got)
	}
}

// --- through git ---

func needGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// guardRepo makes a repository whose first commit holds the files.
func guardRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	needGit(t)
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q")
	gitRun(t, dir, "config", "user.email", "guard@example.com")
	gitRun(t, dir, "config", "user.name", "guard")
	gitRun(t, dir, "config", "commit.gpgsign", "false")
	for name, src := range files {
		writeGuardFile(t, dir, name, src)
	}
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-q", "-m", "first")
	return dir
}

func writeGuardFile(t *testing.T, dir, name, src string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

// guardIn runs guard with dir as the working directory.
func guardIn(t *testing.T, dl *dialect.Dialect, dir string, args ...string) (out, errs string, code int) {
	t.Helper()
	prev := d
	d = dl
	defer func() { d = prev }()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	var o, e bytes.Buffer
	code = runGuard(args, &o, &e)
	return o.String(), e.String(), code
}

func TestGuardGitLoosened(t *testing.T) {
	for _, s := range guardSyntaxes {
		t.Run(s.dl.Name, func(t *testing.T) {
			name := "a" + s.dl.Ext
			dir := guardRepo(t, map[string]string{name: s.fn("divide", s.clauses([]string{"b != 0"}, nil), false)})
			writeGuardFile(t, dir, name, s.fn("divide", "", false))
			for _, args := range [][]string{{"-since", "HEAD"}, {"-since=HEAD"}, {"-since", "HEAD", name}} {
				out, errs, code := guardIn(t, s.dl, dir, args...)
				if code != 1 || !strings.Contains(out, name+": divide: "+s.req+" removed or changed: b != 0") || !strings.Contains(errs, "loosened since HEAD") {
					t.Errorf("%v: code %d\nstdout:\n%s\nstderr:\n%s", args, code, out, errs)
				}
			}
		})
	}
}

func TestGuardGitClean(t *testing.T) {
	s := guardSyntaxes[0]
	name := "a" + s.dl.Ext
	src := s.fn("divide", s.clauses([]string{"b != 0"}, nil), false)
	dir := guardRepo(t, map[string]string{name: src})
	// Tightening is fine.
	writeGuardFile(t, dir, name, s.fn("divide", s.clauses([]string{"b != 0", "a > 0"}, nil), false))
	out, errs, code := guardIn(t, s.dl, dir, "-since", "HEAD")
	if code != 0 || !strings.Contains(out, "No declarations loosened since HEAD") || errs != "" {
		t.Errorf("code %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}

func TestGuardGitDeletedFile(t *testing.T) {
	s := guardSyntaxes[1]
	dir := guardRepo(t, map[string]string{
		"sub/a" + s.dl.Ext:     s.fn("divide", s.clauses([]string{"b != 0"}, nil), false),
		"sub/plain" + s.dl.Ext: s.fn("plain", "", false),
	})
	if err := os.Remove(filepath.Join(dir, "sub", "a"+s.dl.Ext)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "sub", "plain"+s.dl.Ext)); err != nil {
		t.Fatal(err)
	}
	out, _, code := guardIn(t, s.dl, filepath.Join(dir, "sub"), "-since", "HEAD")
	if code != 1 || !strings.Contains(out, "divide: removed, it had a contract") || strings.Contains(out, "plain") {
		t.Errorf("code %d:\n%s", code, out)
	}
}

func TestGuardGitNewUntrackedFileWithGoImport(t *testing.T) {
	s := guardSyntaxes[0]
	dir := guardRepo(t, map[string]string{"keep.txt": "x"})
	writeGuardFile(t, dir, "new"+s.dl.Ext, s.imp("os")+s.fn("f", "", false))
	out, _, code := guardIn(t, s.dl, dir, "-since", "HEAD")
	if code != 1 || !strings.Contains(out, `go import added: "os"`) {
		t.Errorf("code %d:\n%s", code, out)
	}
}

func TestGuardGitOtherDialectFilesAreLeftAlone(t *testing.T) {
	m, w := guardSyntaxes[0], guardSyntaxes[1]
	dir := guardRepo(t, map[string]string{"a" + w.dl.Ext: w.fn("f", w.clauses([]string{"a > 0"}, nil), false)})
	writeGuardFile(t, dir, "a"+w.dl.Ext, w.fn("f", "", false))
	out, _, code := guardIn(t, m.dl, dir, "-since", "HEAD")
	if code != 0 {
		t.Errorf("a .wsk file is not meow's to guard; code %d:\n%s", code, out)
	}
}

func TestGuardNeedsSince(t *testing.T) {
	prev := d
	d = dialect.Meow
	defer func() { d = prev }()
	for _, args := range [][]string{nil, {"a.nyan"}, {"-since"}} {
		var out, errs bytes.Buffer
		if code := runGuard(args, &out, &errs); code != 1 || !strings.Contains(errs.String(), "Hiss!") || !strings.Contains(errs.String(), "-since") {
			t.Errorf("%v: code %d:\n%s", args, code, errs.String())
		}
	}
}

func TestGuardBadRevision(t *testing.T) {
	dir := guardRepo(t, map[string]string{"a.nyan": "meow f(a int) int {\n  a\n}\n"})
	_, errs, code := guardIn(t, dialect.Meow, dir, "-since", "no-such-rev")
	if code != 1 || !strings.Contains(errs, "Hiss!") {
		t.Errorf("code %d:\n%s", code, errs)
	}
}

func TestGuardParseErrorIsAFailure(t *testing.T) {
	dir := guardRepo(t, map[string]string{"a.nyan": "meow f(a int) int {\n  a\n}\n"})
	writeGuardFile(t, dir, "a.nyan", "meow f(a int int {\n")
	_, errs, code := guardIn(t, dialect.Meow, dir, "-since", "HEAD")
	if code != 1 || errs == "" {
		t.Errorf("code %d:\n%s", code, errs)
	}
}

func TestGuardHelpAndUsageMentionIt(t *testing.T) {
	got := helpText(t, dialect.Whisker, "guard")
	for _, word := range []string{"beg", "vow", "pounce", "meow", "nab"} {
		if strings.Contains(got, word) {
			t.Errorf("whisker help guard mentions %q:\n%s", word, got)
		}
	}
	if !strings.Contains(got, "whisker guard -since") {
		t.Errorf("whisker help guard:\n%s", got)
	}
}
