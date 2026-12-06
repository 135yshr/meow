package compiler_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

// _ on a function field of a record the program declares is refused where it
// is written, as a compile error, rather than left to fail when the program
// runs (#281). Where the receiver's type is not known, the run-time check is
// still what answers.

// buildFile writes src in the dialect and builds it, giving the build's error.
func buildFile(t *testing.T, d *dialect.Dialect, src string) error {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, fileFor(d))
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	c := compiler.New(nil)
	c.SetDialect(d)
	return c.Build(path, filepath.Join(dir, "prog"))
}

func TestOutParamOnARecordFieldIsACompileErrorWithItsPosition(t *testing.T) {
	const refused = "_ marks a Go out-parameter, so it only goes in a call to a Go function: run is a field of Handler, not a Go function"
	tests := []struct {
		name string
		d    *dialect.Dialect
		src  string
	}{
		{"meow", dialect.Meow, "kitty Handler { run: paw(int) int }\nmeow twice(x int) int { x * 2 }\nnyan h = Handler(twice)\nnyan v = h.run(_)\nnya(v)\n"},
		{"whisker", dialect.Whisker, "type Handler struct { run fn(Int) Int }\nfn twice(x Int) Int { x * 2 }\nh := Handler(twice)\nv := h.run(_)\nprint(v)\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := buildFile(t, tt.d, tt.src)
			if err == nil {
				t.Fatal("want a compile error, the program built")
			}
			msg := err.Error()
			if !strings.Contains(msg, refused) {
				t.Errorf("want the refusal %q, got:\n%s", refused, msg)
			}
			// The _ is on line 4 of the source, and the error names that place.
			if want := fileFor(tt.d) + ":4:"; !strings.Contains(msg, want) {
				t.Errorf("want the error at %s, got:\n%s", want, msg)
			}
		})
	}
}

// A receiver whose type is a type variable is not known to be a record, so the
// call is not refused here; when the record arrives at run time, the defect is
// the same one as before.
func TestOutParamOnAnUnknownReceiverIsADefectAtRunTime(t *testing.T) {
	const defect = "_ marks a Go out-parameter, so it only goes in a call to a Go function"
	tests := []struct {
		name string
		d    *dialect.Dialect
		src  string
	}{
		{"meow", dialect.Meow, "kitty Handler { run: paw(int) int }\nmeow twice(x int) int { x * 2 }\npounce meow f[T](c T) int {\n  nyan v = c.run(_)\n  v\n}\nnyan h = Handler(twice)\nnya(f(h))\n"},
		{"whisker", dialect.Whisker, "type Handler struct { run fn(Int) Int }\nfn twice(x Int) Int { x * 2 }\neffect fn f[T](c T) Int {\n  v := c.run(_)\n  v\n}\nh := Handler(twice)\nprint(f(h))\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := buildFile(t, tt.d, tt.src); err != nil {
				t.Fatalf("build failed: %v", err)
			}
			// The binary is the backend with Go out-parameters. The playground's
			// interpreter does not implement _ in a call, so it is not checked here.
			out := runBinary(t, tt.d, tt.src)
			if !strings.Contains(out.stderr, defect) {
				t.Errorf("want the run-time defect %q, got stderr %q", defect, out.stderr)
			}
		})
	}
}
