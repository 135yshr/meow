package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// failingWriter refuses every write, as a full disk or a closed pipe does.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("no space left on device") }

func TestExportFailsWhenTheOutputCannotBeWritten(t *testing.T) {
	prev := d
	d = dialect.Meow
	defer func() { d = prev }()
	path := filepath.Join(t.TempDir(), "f.nyan")
	if err := os.WriteFile(path, []byte(absTrill), 0o644); err != nil {
		t.Fatal(err)
	}
	var errOut bytes.Buffer
	code := runExport([]string{"lean", path}, failingWriter{}, &errOut)
	if code == 0 || !strings.Contains(errOut.String(), "Cannot write the Lean file") {
		t.Errorf("code %d:\n%s", code, errOut.String())
	}
}
