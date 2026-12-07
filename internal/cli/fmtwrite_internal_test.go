package cli

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// [5] When the replacement cannot be made, the original file is as it was and
// no temporary file is left.
func TestWriteFormattedKeepsOriginalWhenRenameFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.nyan")
	if err := os.WriteFile(path, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := renameFile
	renameFile = func(string, string) error { return errors.New("disk on fire") }
	defer func() { renameFile = old }()

	if _, err := writeFormatted(path, "old\n", "new\n"); err == nil {
		t.Fatal("want an error")
	}
	if got, _ := os.ReadFile(path); string(got) != "old\n" {
		t.Errorf("original is %q", got)
	}
	if names := dirNames(t, dir); len(names) != 1 {
		t.Errorf("directory holds %v, want only x.nyan", names)
	}
}

// [5b] A directory that cannot be written to is an error, and the original
// stays. (Skipped for root, which can write anywhere.)
func TestWriteFormattedInUnwritableDirectory(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("directory permissions do not stop this user")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "x.nyan")
	if err := os.WriteFile(path, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Error(err)
		}
	})
	if _, err := writeFormatted(path, "old\n", "new\n"); err == nil {
		t.Fatal("want an error")
	}
	if got, _ := os.ReadFile(path); string(got) != "old\n" {
		t.Errorf("original is %q", got)
	}
	if names := dirNames(t, dir); len(names) != 1 {
		t.Errorf("directory holds %v, want only x.nyan", names)
	}
}

// A result equal to the source writes nothing, not even a temporary file.
func TestWriteFormattedSkipsUnchanged(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.nyan")
	if err := os.WriteFile(path, []byte("same\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := renameFile
	renameFile = func(string, string) error { t.Error("renamed"); return nil }
	defer func() { renameFile = old }()
	wrote, err := writeFormatted(path, "same\n", "same\n")
	if err != nil || wrote {
		t.Errorf("got wrote=%v, err=%v", wrote, err)
	}
}
