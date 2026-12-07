package cli_test

import (
	"os"
	"path/filepath"
	"testing"
)

// A Whisker file is not meow's to read: meow refuses it before reading it, and
// says where the whisker command is.
func TestMeowRefusesAWhiskerFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hello.wsk")
	if err := os.WriteFile(path, []byte("print(1)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"run", "build", "transpile"} {
		stdout, stderr, err := tool(t, "meow", cmd, path)
		want := "Hiss! " + path + " is a Whisker file; meow reads .nyan files. Whisker has its own command: go install github.com/135yshr/whisker-site/cmd/whisker@latest, nya~\n"
		if err == nil || stdout != "" || stderr != want {
			t.Errorf("meow %s: err %v, stdout %q, stderr %q, want %q", cmd, err, stdout, stderr, want)
		}
	}
}
