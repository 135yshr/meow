package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

func compileToGo(t *testing.T, d *dialect.Dialect, src string) (string, error) {
	t.Helper()
	c := compiler.New(nil)
	c.SetDialect(d)
	name := "t.nyan"
	if d == dialect.Whisker {
		name = "t.wsk"
	}
	return c.CompileToGo(src, name)
}

// A member is matched against what the real package exports, read with go
// list, so the spelling the checker suggests is the one that builds.
func TestCompileToGoReadsTheRealStandardLibrary(t *testing.T) {
	t.Run("whisker acronym value", func(t *testing.T) {
		out, err := compileToGo(t, dialect.Whisker, "import go \"time\"\n\nlayout := time.rfc3339\n")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, "go_time.RFC3339") {
			t.Errorf("want go_time.RFC3339:\n%s", out)
		}
	})
	t.Run("meow acronyms with underscores", func(t *testing.T) {
		src := "nab go \"encoding/json\" tag j\nnab go \"net/url\"\nnya(j.html_escape(\"x\"))\nnyan u = url.parse_request_uri(\"/a\")\n"
		out, err := compileToGo(t, dialect.Meow, src)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"go_j.HTMLEscape", "go_url.ParseRequestURI"} {
			if !strings.Contains(out, want) {
				t.Errorf("want %s:\n%s", want, out)
			}
		}
	})
}
