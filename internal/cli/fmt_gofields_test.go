package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/internal/cli"
	"github.com/135yshr/meow/pkg/dialect"
)

// The test binary doubles as the tool: with this variable set it runs the
// command line of the dialect it names instead of the tests.
const asToolEnv = "MEOW_CLI_TEST_AS_TOOL"

func TestMain(m *testing.M) {
	switch os.Getenv(asToolEnv) {
	case "meow":
		cli.Main(dialect.Meow, cli.BuildInfo{})
		return
	case "whisker":
		cli.Main(dialect.Whisker, cli.BuildInfo{})
		return
	}
	os.Exit(m.Run())
}

func tool(t *testing.T, which string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, args...)
	cmd.Env = append(os.Environ(), asToolEnv+"="+which)
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err = cmd.Run()
	return out.String(), errOut.String(), err
}

// [62] End to end: `fmt -w` turns the refused index into a dot, and the
// rewritten file builds and runs.
func TestFmtWriteRewritesGoFieldIndexThenRuns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "host.nyan")
	src := "nab go \"net/url\"\nnyan u = url.parse_request_uri(\"http://example.com:80/a\")?\nnya(u[\"host\"])\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := tool(t, "meow", "run", path); err == nil {
		t.Fatal("the program with the index should not run")
	}
	if _, stderr, err := tool(t, "meow", "fmt", "-w", path); err != nil {
		t.Fatalf("fmt: %v\n%s", err, stderr)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(src, `u["host"]`, "u.host", 1); string(got) != want {
		t.Errorf("file is %q, want %q", got, want)
	}
	stdout, stderr, err := tool(t, "meow", "run", path)
	if err != nil || stdout != "example.com:80\n" {
		t.Errorf("run: %v, stdout %q, stderr %q", err, stdout, stderr)
	}
}

// A file in an older form is migrated and has its Go field indexes rewritten in
// one run, so a second run changes nothing.
func TestFmtMigratesSyntaxAndRewritesGoFieldIndexInOneRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "host.wsk")
	src := "import go \"net/url\"\n\nlet u = url.parseRequestURI(\"/a\")?\nprint(u[\"host\"])\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	read := func() string {
		t.Helper()
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(got)
	}
	if _, stderr, err := tool(t, "whisker", "fmt", "-w", path); err != nil {
		t.Fatalf("fmt: %v\n%s", err, stderr)
	}
	first := read()
	if want := "import go \"net/url\"\n\nu := url.parseRequestURI(\"/a\")?\nprint(u.host)\n"; first != want {
		t.Errorf("first run: got %q, want %q", first, want)
	}
	if _, stderr, err := tool(t, "whisker", "fmt", "-w", path); err != nil {
		t.Fatalf("second fmt: %v\n%s", err, stderr)
	}
	if second := read(); second != first {
		t.Errorf("second run changed the file: %q", second)
	}
}
