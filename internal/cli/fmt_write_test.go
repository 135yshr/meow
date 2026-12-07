package cli_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	untidy = "nyan   x = 1\nnya(x)\n"
	tidy   = "nyan x = 1\nnya(x)\n"
)

// [3] `fmt -w` on a file that is already formatted does not write it, so its
// modification time stays as it was.
func TestFmtWriteLeavesFormattedFileAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ok.nyan")
	if err := os.WriteFile(path, []byte(tidy), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-48 * time.Hour).Truncate(time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := tool(t, "meow", "fmt", "-w", path); err != nil {
		t.Fatalf("fmt: %v\n%s", err, stderr)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(old) {
		t.Errorf("modification time moved from %v to %v", old, info.ModTime())
	}
}

// [3b] The same file, formatted differently, is written.
func TestFmtWriteWritesWhenResultDiffers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.nyan")
	if err := os.WriteFile(path, []byte(untidy), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := tool(t, "meow", "fmt", "-w", path); err != nil {
		t.Fatalf("fmt: %v\n%s", err, stderr)
	}
	if got, _ := os.ReadFile(path); string(got) != tidy {
		t.Errorf("file is %q, want %q", got, tidy)
	}
}

// [4] The file keeps its permissions, and no temporary file is left beside it.
// Started green: the in-place write kept them too.
func TestFmtWriteKeepsPermissionsAndLeavesNoTempFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits are not the same on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "x.nyan")
	if err := os.WriteFile(path, []byte(untidy), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []os.FileMode{0o640, 0o755, 0o400} {
		if err := os.WriteFile(path, []byte(untidy), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		if _, stderr, err := tool(t, "meow", "fmt", "-w", path); err != nil {
			t.Fatalf("mode %v: fmt: %v\n%s", mode, err, stderr)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != mode {
			t.Errorf("mode %v became %v", mode, info.Mode().Perm())
		}
		if got, _ := os.ReadFile(path); string(got) != tidy {
			t.Errorf("mode %v: file is %q", mode, got)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("directory holds %d entries, want only the file", len(entries))
	}
}

// [6] Given a symbolic link, `fmt -w` formats the file the link points to and
// leaves the link a link.
func TestFmtWriteThroughSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "real", "x.nyan")
	if err := os.Mkdir(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(untidy), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.nyan")
	if err := os.Symlink(filepath.Join("real", "x.nyan"), link); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := tool(t, "meow", "fmt", "-w", link); err != nil {
		t.Fatalf("fmt: %v\n%s", err, stderr)
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link was replaced by a %v", info.Mode())
	}
	if got, _ := os.ReadFile(target); string(got) != tidy {
		t.Errorf("target is %q, want %q", got, tidy)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Errorf("directory holds %d entries, want the link and real/", len(entries))
	}
}

// The help of fmt says that it calls the Go toolchain, that it stays off the
// network, and what that costs, in either dialect.
func TestFmtHelpSaysItCallsTheGoToolchain(t *testing.T) {
	for _, which := range []string{"meow", "whisker"} {
		_, help, err := tool(t, which, "help", "fmt") // help is written to stderr
		if err != nil {
			t.Fatalf("%s help fmt: %v\n%s", which, err, help)
		}
		for _, want := range []string{"Go toolchain", "network", "module cache"} {
			if !strings.Contains(help, want) {
				t.Errorf("%s help fmt does not mention %q:\n%s", which, want, help)
			}
		}
	}
}

// `whisker fmt -w` writes the same way.
func TestWhiskerFmtWriteLeavesFormattedFileAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ok.wsk")
	src := "x := 1\nprint(x)\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-48 * time.Hour).Truncate(time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := tool(t, "whisker", "fmt", "-w", path); err != nil {
		t.Fatalf("fmt: %v\n%s", err, stderr)
	}
	info, _ := os.Stat(path)
	if !info.ModTime().Equal(old) {
		t.Errorf("modification time moved from %v to %v", old, info.ModTime())
	}
}
