package compiler_test

import (
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

func fmtWithGo(d *dialect.Dialect, src string) string {
	name := "t.nyan"
	if d == dialect.Whisker {
		name = "t.wsk"
	}
	return compiler.FormatWithGoFields(src, name, d)
}

// [54] A field read with an index on a Go struct is rewritten to a dot, in the
// dialect's own spelling, and a chain of them is rewritten whole.
func TestFmtRewritesGoFieldIndexes(t *testing.T) {
	tests := []struct {
		name string
		d    *dialect.Dialect
		src  string
		want string
	}{
		{"meow", dialect.Meow,
			"nab go \"net/url\"\nnyan u = url.parse_request_uri(\"/a?b=1\")?\nnya(u[\"raw_query\"])\nnya(u[\"host\"])\n",
			"nab go \"net/url\"\nnyan u = url.parse_request_uri(\"/a?b=1\")?\nnya(u.raw_query)\nnya(u.host)\n"},
		{"whisker", dialect.Whisker,
			"import go \"net/url\"\n\nu := url.parseRequestURI(\"/a?b=1\")?\nprint(u[\"raw_query\"])\n",
			"import go \"net/url\"\n\nu := url.parseRequestURI(\"/a?b=1\")?\nprint(u.rawQuery)\n"},
		{"chain", dialect.Meow,
			"nab go \"net/http\"\nnyan r = http.new_request(\"GET\", \"http://h/\", nil)?\nnya(r[\"url\"][\"host\"])\n",
			"nab go \"net/http\"\nnyan r = http.new_request(\"GET\", \"http://h/\", nil)?\nnya(r.url.host)\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fmtWithGo(tt.d, tt.src); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// [55] Started green: what is not a Go struct keeps its brackets, the result
// is the same when formatted again, and comments and blank lines stay.
func TestFmtLeavesOtherIndexesAndIsIdempotent(t *testing.T) {
	src := "nab go \"net/url\"\n\n# a comment\nnyan q = url.parse_query(\"b=1\")?\nnyan m = {\"name\": 1}\nnya(q[\"b\"])\nnya(m[\"name\"])\n\n\nnyan u = url.parse_request_uri(\"/a\")?\nnya(u[\"path\"]) # tail\n"
	want := "nab go \"net/url\"\n\n# a comment\nnyan q = url.parse_query(\"b=1\")?\nnyan m = {\"name\": 1}\nnya(q[\"b\"])\nnya(m[\"name\"])\n\nnyan u = url.parse_request_uri(\"/a\")?\nnya(u.path) # tail\n"
	got := fmtWithGo(dialect.Meow, src)
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if again := fmtWithGo(dialect.Meow, got); again != got {
		t.Errorf("not idempotent: %q", again)
	}
}

// [56] A refused index is still rewritten when the program has other type
// errors; when the package cannot be loaded nothing is rewritten.
func TestFmtRewritesDespiteOtherErrorsAndSkipsWhenGoCannotBeRead(t *testing.T) {
	bad := "nab go \"net/url\"\nnyan u = url.parse_request_uri(\"/a\")?\nnyan n = 1 + \"x\"\nnya(u[\"path\"])\n"
	if got, want := fmtWithGo(dialect.Meow, bad), "nab go \"net/url\"\nnyan u = url.parse_request_uri(\"/a\")?\nnyan n = 1 + \"x\"\nnya(u.path)\n"; got != want {
		t.Errorf("other errors: got %q, want %q", got, want)
	}
	missing := "nab go \"example.invalid/nope\"\nnyan u = nope.make()\nnya(u[\"path\"])\n"
	if got := fmtWithGo(dialect.Meow, missing); got != missing {
		t.Errorf("unloadable package: got %q", got)
	}
}

// With no toolchain on the path, nothing is rewritten and nothing breaks.
func TestFmtWithoutToolchainRewritesNothing(t *testing.T) {
	t.Setenv("PATH", "")
	src := "nab go \"net/url\"\nnyan u = url.parse_request_uri(\"/a\")?\nnya(u[\"path\"])\n"
	if got := fmtWithGo(dialect.Meow, src); got != src {
		t.Errorf("got %q", got)
	}
}

// A chain of indexes longer than any fixed number of passes is rewritten whole
// in one run, and a second run changes nothing.
func TestFmtRewritesLongIndexChainInOneRun(t *testing.T) {
	const links = `["response"]["request"]["response"]["request"]["response"]["request"]["response"]["request"]["response"]["request"]["url"]["host"]`
	const dots = `.response.request.response.request.response.request.response.request.response.request.url.host`
	head := "nab go \"net/http\"\nnyan r = http.new_request(\"GET\", \"http://h/\", nil)?\n"
	src := head + "nya(r" + links + ")\n"
	want := head + "nya(r" + dots + ")\n"
	got := compiler.RewriteGoFieldIndexes(src, "t.nyan", dialect.Meow)
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if again := compiler.RewriteGoFieldIndexes(got, "t.nyan", dialect.Meow); again != got {
		t.Errorf("second run changed it: %q", again)
	}
}

// The lexer drops a leading byte order mark before it counts columns, so an
// index on the first line is still replaced where it is, not a byte early.
func TestFmtRewritesFirstLineOfBOMFile(t *testing.T) {
	src := "\uFEFFnab go \"net/url\"\nnyan u = url.parse_request_uri(\"/a\")?\nnya(u[\"path\"])\n"
	if got, want := compiler.RewriteGoFieldIndexes(src, "t.nyan", dialect.Meow), "\uFEFFnab go \"net/url\"\nnyan u = url.parse_request_uri(\"/a\")?\nnya(u.path)\n"; got != want {
		t.Errorf("index on a later line: got %q, want %q", got, want)
	}
	// The first line holds the index, the import comes after it.
	first := "\uFEFFmeow f() { nya(ast.new_scope(())[\"outer\"]) }\nnab go \"go/ast\"\n"
	want := "\uFEFFmeow f() { nya(ast.new_scope(()).outer) }\nnab go \"go/ast\"\n"
	if got := compiler.RewriteGoFieldIndexes(first, "t.nyan", dialect.Meow); got != want {
		t.Errorf("index on the first line: got %q, want %q", got, want)
	}
}

// A source in a form the formatter migrates is migrated before the indexes are
// read, so one run reaches the final form and a second run changes nothing.
func TestFmtMigratesBeforeRewritingGoFieldIndexes(t *testing.T) {
	src := "import go \"net/url\"\n\nlet u = url.parseRequestURI(\"/a\")?\nprint(u[\"host\"])\n"
	want := "import go \"net/url\"\n\nu := url.parseRequestURI(\"/a\")?\nprint(u.host)\n"
	got := fmtWithGo(dialect.Whisker, src)
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if again := fmtWithGo(dialect.Whisker, got); again != got {
		t.Errorf("second run changed it: %q", again)
	}
}

// A program with no Go import does not start the Go toolchain.
func TestFmtWithoutGoImportsDoesNotNeedGo(t *testing.T) {
	t.Setenv("PATH", "")
	src := "nyan m = {\"a\": 1}\nnya(m[\"a\"])\n"
	if got := compiler.RewriteGoFieldIndexes(src, "t.nyan", dialect.Meow); got != src {
		t.Errorf("got %q", got)
	}
}
