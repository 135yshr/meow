package gopkg_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/gopkg"
)

// fakeLister answers for one package whose files are in dir, counting calls.
func fakeLister(dir string, calls *int) gopkg.Lister {
	return func(paths ...string) ([]byte, error) {
		*calls++
		var b strings.Builder
		for _, p := range paths {
			fmt.Fprintf(&b, `{"ImportPath":%q,"Name":"fake","Dir":%q,"GoFiles":["a.go"]}`+"\n", p, dir)
		}
		return []byte(b.String()), nil
	}
}

func TestSourceReadsEachPackageOnce(t *testing.T) {
	dir := writeFiles(t, map[string]string{"a.go": "package fake\n\nfunc Hello() {}\n"})
	calls := 0
	src := gopkg.NewSource(fakeLister(dir, &calls), "fake/one", "fake/two")
	for range 3 {
		pkg, err := src.Package("fake/one")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(pkg.Exports, []string{"Hello"}) {
			t.Errorf("Exports = %v", pkg.Exports)
		}
	}
	if _, err := src.Package("fake/two"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("go list ran %d times, want once for all the imports", calls)
	}
}

func TestSourceSaysWhyAPackageCannotBeRead(t *testing.T) {
	t.Run("not found", func(t *testing.T) {
		lister := func(...string) ([]byte, error) {
			return []byte(`{"ImportPath":"example.invalid/x","Error":{"Err":"no required module provides package"}}`), nil
		}
		_, err := gopkg.NewSource(lister).Package("example.invalid/x")
		if err == nil || !strings.Contains(err.Error(), "example.invalid/x") || !strings.Contains(err.Error(), "no required module") {
			t.Errorf("got %v", err)
		}
	})
	t.Run("lister fails", func(t *testing.T) {
		lister := func(...string) ([]byte, error) { return nil, fmt.Errorf("boom") }
		_, err := gopkg.NewSource(lister).Package("time")
		if err == nil || !strings.Contains(err.Error(), "time") || !strings.Contains(err.Error(), "boom") {
			t.Errorf("got %v", err)
		}
	})
}

// A Source that is lenient reports what it could not read as unavailable, which
// a caller can tell from a package that was read and lacks a name.
func TestLenientMarksFailuresAsUnavailable(t *testing.T) {
	lister := func(...string) ([]byte, error) { return nil, fmt.Errorf("boom") }
	_, err := gopkg.Lenient(gopkg.NewSource(lister)).Package("time")
	if !errors.Is(err, gopkg.ErrUnavailable) || !strings.Contains(err.Error(), "boom") {
		t.Errorf("got %v, want ErrUnavailable wrapping the cause", err)
	}
	dir := writeFiles(t, map[string]string{"a.go": "package fake\n\nfunc Hello() {}\n"})
	calls := 0
	pkg, err := gopkg.Lenient(gopkg.NewSource(fakeLister(dir, &calls))).Package("fake/one")
	if err != nil || !slices.Equal(pkg.Exports, []string{"Hello"}) {
		t.Errorf("a package that reads is passed through: %v, %v", pkg.Exports, err)
	}
}

// A real go list, against the standard library: the names the issue is about.
func TestSourceReadsTheStandardLibrary(t *testing.T) {
	src := gopkg.NewSource(gopkg.GoList(""), "time", "encoding/json", "net/url")
	want := map[string]string{
		"time":          "RFC3339",
		"encoding/json": "HTMLEscape",
		"net/url":       "ParseRequestURI",
	}
	for path, name := range want {
		pkg, err := src.Package(path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if !slices.Contains(pkg.Exports, name) {
			t.Errorf("%s does not export %s", path, name)
		}
	}
}
