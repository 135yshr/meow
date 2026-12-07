package compiler

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// captureStderr runs f and returns what it wrote to os.Stderr.
func captureStderr(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	func() {
		defer func() {
			os.Stderr = old
			w.Close()
		}()
		f()
	}()
	return <-done
}

// [1b] Every Go command `meow fmt` starts (go get, go mod tidy, go list) is
// given the offline environment, and what they write to stderr stays off the
// screen. A fake go on the PATH records what it was started with.
func TestFmtStartsGoCommandsOfflineAndQuietly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake go is a shell script")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	script := "#!/bin/sh\necho \"$1 $2|$GOPROXY|$GOTOOLCHAIN|$GOFLAGS\" >> " + log + "\necho 'noise from go' >&2\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GOFLAGS", "-modcacherw")
	t.Setenv("GOPROXY", "https://proxy.example")

	src := "nab go \"example.invalid/x@v1.0.0\" tag x\nnyan u = x.make()\nnya(u[\"a\"])\n"
	stderr := captureStderr(t, func() {
		if got := RewriteGoFieldIndexes(src, "t.nyan", dialect.Meow); got != src {
			t.Errorf("source changed: %q", got)
		}
	})
	if stderr != "" {
		t.Errorf("go's output reached the screen: %q", stderr)
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	for l := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		seen = append(seen, strings.Fields(l)[0])
		if want := "|off|local|-modcacherw -mod=mod"; !strings.HasSuffix(l, want) {
			t.Errorf("%q was not run offline: want it to end %q", l, want)
		}
	}
	for _, sub := range []string{"get", "mod", "list"} {
		if !slices.Contains(seen, sub) {
			t.Errorf("go %s was not run; saw %v", sub, seen)
		}
	}
}

// The build keeps the environment it always had: only fmt goes offline.
func TestBuildGoCommandsKeepTheirEnvironment(t *testing.T) {
	if env := New(nil).goCommandEnv(); env != nil {
		t.Errorf("a build's go commands were given an environment: %q", env)
	}
}
