package compiler_test

import (
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/formatter"
)

func fmtWithGo(d *dialect.Dialect, src string) string {
	name := "t.nyan"
	if d == dialect.Whisker {
		name = "t.wsk"
	}
	return formatter.FormatSourceIn(d, compiler.RewriteGoFieldIndexes(src, name, d), name)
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

// A chain with more links than any fixed number of passes is rewritten whole
// in one run, so a second run changes nothing.
func TestFmtRewritesLongChainInOneRun(t *testing.T) {
	src := "nab go \"net/http\"\nnyan r = http.new_request(\"GET\", \"http://h/\", nil)?\nnya(r[\"response\"][\"request\"][\"response\"][\"request\"][\"response\"][\"request\"][\"response\"][\"request\"][\"url\"][\"host\"])\n"
	want := "nab go \"net/http\"\nnyan r = http.new_request(\"GET\", \"http://h/\", nil)?\nnya(r.response.request.response.request.response.request.response.request.url.host)\n"
	if got := compiler.RewriteGoFieldIndexes(src, "t.nyan", dialect.Meow); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A byte order mark in front of the source does not shift the edits, even on
// the first line.
func TestFmtRewritesAfterByteOrderMark(t *testing.T) {
	src := "\xEF\xBB\xBFnab go \"net/url\" nya(url.parse_request_uri(\"/a\")?[\"path\"])\n"
	want := "\xEF\xBB\xBFnab go \"net/url\" nya(url.parse_request_uri(\"/a\")?.path)\n"
	if got := compiler.RewriteGoFieldIndexes(src, "t.nyan", dialect.Meow); got != want {
		t.Errorf("got %q, want %q", got, want)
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
