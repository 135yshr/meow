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

// End to end: the spelling the issue is about builds and runs, in both
// dialects, and meow's capitalised spelling still does.
func TestAcronymMembersBuildAndRun(t *testing.T) {
	tests := []struct {
		name string
		d    *dialect.Dialect
		src  string
	}{
		{"whisker", dialect.Whisker, "import go \"time\"\n\nprint(time.date(2026, 1, 2, 3, 4, 5, 0, time.utc).format(time.rfc3339))\n"},
		{"meow", dialect.Meow, "nab go \"time\"\nnya(time.date(2026, 1, 2, 3, 4, 5, 0, time.utc).format(time.rfc3339))\n"},
		{"meow capitalised", dialect.Meow, "nab go \"time\"\nnya(time.date(2026, 1, 2, 3, 4, 5, 0, time.UTC).format(time.RFC3339))\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runBinary(t, tt.d, tt.src)
			if got.status != 0 || got.stdout != "2026-01-02T03:04:05Z\n" {
				t.Errorf("status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
			}
		})
	}
}

// Whisker still refuses the capitalised spelling, now pointing at one that builds.
func TestWhiskerCapitalisedMemberIsRefusedAndTheFixBuilds(t *testing.T) {
	_, err := compileToGo(t, dialect.Whisker, "import go \"time\"\n\nprint(time.date(2026, 1, 2, 3, 4, 5, 0, time.utc).format(time.RFC3339))\n")
	if err == nil || !strings.Contains(err.Error(), "so write rfc3339") {
		t.Fatalf("got %v, want a refusal saying so write rfc3339", err)
	}
	got := runBinary(t, dialect.Whisker, "import go \"time\"\n\nprint(time.date(2026, 1, 2, 3, 4, 5, 0, time.utc).format(time.rfc3339))\n")
	if got.status != 0 || got.stdout != "2026-01-02T03:04:05Z\n" {
		t.Errorf("the suggested spelling: status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
}

// Starts Green: a member the package does not have is a compile error of its
// own, said before any go build.
func TestCompileToGoRefusesAMemberThePackageLacks(t *testing.T) {
	tests := []struct {
		d    *dialect.Dialect
		src  string
		want []string
	}{
		{dialect.Meow, "nab go \"time\"\nnyan x = time.nope\n", []string{"Hiss!", "time.nope", `"time"`, "nya~"}},
		{dialect.Whisker, "import go \"time\"\n\nx := time.nope\n", []string{"error:", "time.nope", `"time"`}},
	}
	for _, tt := range tests {
		t.Run(tt.d.Name, func(t *testing.T) {
			_, err := compileToGo(t, tt.d, tt.src)
			if err == nil {
				t.Fatal("want an error")
			}
			for _, w := range tt.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q lacks %q", err, w)
				}
			}
		})
	}
}

// Starts Green: the test and fuzz entry points read the package as well.
func TestCompileTestAndFuzzReadTheStandardLibrary(t *testing.T) {
	c := compiler.New(nil)
	c.SetDialect(dialect.Whisker)
	out, err := c.CompileTestToGo("import go \"time\"\n\nfn testLayout() {\n  assertEq(time.rfc3339, \"2006-01-02T15:04:05Z07:00\")\n}\n", "t_test.wsk")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "go_time.RFC3339") {
		t.Errorf("CompileTestToGo: want go_time.RFC3339:\n%s", out)
	}

	m := compiler.New(nil)
	helpers, tests, _, err := m.CompileFuzzToGo("nab go \"time\"\nmeow fuzz_a(x int) {\n  expect(time.rfc3339, x)\n}\n", "t.nyan")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(helpers+tests, "go_time.RFC3339") {
		t.Errorf("CompileFuzzToGo: want go_time.RFC3339:\n%s\n%s", helpers, tests)
	}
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
		src := "nab go \"encoding/json\" tag j\nnab go \"net/url\"\nnya(j.html_escape(_, \"x\"))\nnyan u = url.parse_request_uri(\"/a\")\n"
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
