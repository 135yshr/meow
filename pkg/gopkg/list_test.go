package gopkg_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/gopkg"
)

// go list -json prints one object per package, one after another, not an array.
func TestLoadDecodesConcatenatedJSON(t *testing.T) {
	var asked []string
	lister := func(paths ...string) ([]byte, error) {
		asked = paths
		return []byte(`{"ImportPath":"time","Name":"time","Dir":"/go/time","GoFiles":["a.go","b.go"],"CgoFiles":["c.go"]}
{
	"ImportPath": "net/url",
	"Name": "url",
	"Dir": "/go/url",
	"GoFiles": ["url.go"]
}
`), nil
	}
	infos, err := gopkg.Load(lister, "time", "net/url")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(asked, []string{"time", "net/url"}) {
		t.Errorf("lister asked for %v", asked)
	}
	if len(infos) != 2 {
		t.Fatalf("got %d packages, want 2: %+v", len(infos), infos)
	}
	tm := infos["time"]
	if tm.Name != "time" || tm.Dir != "/go/time" || !slices.Equal(tm.GoFiles, []string{"a.go", "b.go", "c.go"}) {
		t.Errorf("time = %+v", tm)
	}
	if u := infos["net/url"]; u.Name != "url" || !slices.Equal(u.GoFiles, []string{"url.go"}) {
		t.Errorf("net/url = %+v", u)
	}
}

// go list -export names the file holding a package's compiled export data.
func TestLoadKeepsTheExportFile(t *testing.T) {
	out := `{"ImportPath":"strings","Name":"strings","Export":"/cache/ab/strings.a"}`
	infos, err := gopkg.Load(func(...string) ([]byte, error) { return []byte(out), nil }, "strings")
	if err != nil {
		t.Fatal(err)
	}
	if got := infos["strings"].Export; got != "/cache/ab/strings.a" {
		t.Errorf("Export = %q, want the file go list named", got)
	}
}

func TestLoadSaysWhichPathsFailed(t *testing.T) {
	t.Run("lister fails", func(t *testing.T) {
		boom := errors.New("boom")
		_, err := gopkg.Load(func(...string) ([]byte, error) { return nil, boom }, "time", "net/url")
		if err == nil || !errors.Is(err, boom) || !strings.Contains(err.Error(), "time") {
			t.Errorf("got %v, want an error naming the paths and wrapping the cause", err)
		}
	})
	t.Run("package has an error", func(t *testing.T) {
		out := `{"ImportPath":"example.invalid/x","Error":{"Err":"cannot find package"}}`
		infos, err := gopkg.Load(func(...string) ([]byte, error) { return []byte(out), nil }, "example.invalid/x")
		if err != nil {
			t.Fatal(err)
		}
		if infos["example.invalid/x"].Err == "" {
			t.Errorf("the package's own error was dropped: %+v", infos)
		}
	})
}
