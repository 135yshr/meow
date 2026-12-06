package gopkg_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/gopkg"
)

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestExportsReadsTheTopLevelNames(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"a.go": `package fake

func ToUpper(s string) string { return s }
func helper() {}

type Reader struct{}

func (Reader) Read() {}
func (*Reader) Close() {}

const Pi = 3
const hidden = 1
`,
		"b.go": `package fake

const (
	RFC3339 = "x"
	rfc     = "y"
	O_RDONLY, O_WRONLY = 0, 1
)

var (
	Default = 1
	local   = 2
)

var Err1, Err2 = 1, 2
`,
	})
	got, err := gopkg.Exports(gopkg.Info{ImportPath: "fake", Name: "fake", Dir: dir, GoFiles: []string{"a.go", "b.go"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Default", "Err1", "Err2", "O_RDONLY", "O_WRONLY", "Pi", "RFC3339", "Reader", "ToUpper"}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("Exports = %v, want %v", got, want)
	}
}

// Only the files go list names are read: a file for another platform or behind
// a build constraint is not part of the package.
func TestExportsReadsOnlyTheNamedFiles(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"a.go":       "package fake\n\nfunc InList() {}\n",
		"b_other.go": "package fake\n\nfunc NotInList() {}\n",
	})
	got, err := gopkg.Exports(gopkg.Info{Dir: dir, GoFiles: []string{"a.go"}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"InList"}) {
		t.Errorf("Exports = %v, want [InList]", got)
	}
}

func TestExportsNamesTheFileItCouldNotRead(t *testing.T) {
	dir := writeFiles(t, map[string]string{"bad.go": "package fake\n\nfunc (\n"})
	tests := map[string]string{"syntax error": "bad.go", "missing file": "gone.go"}
	for name, file := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := gopkg.Exports(gopkg.Info{ImportPath: "fake", Dir: dir, GoFiles: []string{file}})
			if err == nil || !strings.Contains(err.Error(), file) {
				t.Errorf("got %v, want an error naming %s", err, file)
			}
		})
	}
}
