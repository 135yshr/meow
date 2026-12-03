package verify_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Every script in the golden files has to be one z3 reads without a complaint.
// A golden file holds one script per obligation, a blank line apart.
func TestZ3ReadsEveryGoldenScript(t *testing.T) {
	z3, err := exec.LookPath("z3")
	if err != nil {
		t.Skip("z3 is not installed")
	}
	files, _ := filepath.Glob(filepath.Join("testdata", "*.smt2"))
	if len(files) == 0 {
		t.Fatal("no golden scripts")
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, script := range strings.Split(strings.TrimSpace(string(data)), "\n\n") {
				cmd := exec.Command(z3, "-in")
				cmd.Stdin = strings.NewReader(script)
				out, err := cmd.CombinedOutput()
				// z3 must finish, and answer with a verdict: a script it cannot
				// read, or a run cut short, is not an accepted script.
				if verdict := strings.TrimSpace(string(out)); err != nil || (verdict != "sat" && verdict != "unsat") {
					t.Errorf("z3 did not accept the script (%v):\n%s\n%s", err, script, out)
				}
			}
		})
	}
}
