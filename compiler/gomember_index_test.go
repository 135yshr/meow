package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// End to end, against the real net/url: a field of a struct is typed, a method
// is checked, and an index by field name is refused with the dot to write.
func TestGoStructMembersAreCheckedAgainstTheRealPackage(t *testing.T) {
	const meowHead = "nab go \"net/url\"\nnyan u = url.parse_request_uri(\"/a?b=1\")?\n"
	const wskHead = "import go \"net/url\"\n\nu := url.parseRequestURI(\"/a?b=1\")?\n"
	tests := []struct {
		name string
		d    *dialect.Dialect
		src  string
		want string
	}{
		{"index meow", dialect.Meow, meowHead + "nya(u[\"raw_query\"])\n", "url.URL is a Go struct, so a field is read with a dot: write u.raw_query"},
		{"index whisker", dialect.Whisker, wskHead + "print(u[\"raw_query\"])\n", "url.URL is a Go struct, so a field is read with a dot: write u.rawQuery"},
		{"index by variable", dialect.Meow, meowHead + "nyan k = \"path\"\nnya(u[k])\n", "url.URL is a Go struct, which is read with a dot"},
		{"field type", dialect.Meow, meowHead + "nya(u.path + 1)\n", "Cannot add string and int"},
		{"field matched by acronym", dialect.Whisker, wskHead + "print(u.rawQuery + 1)\n", "Cannot add String and Int"},
		{"no such field", dialect.Meow, meowHead + "nya(u.pathh)\n", "url.URL has no field or method pathh; did you mean path"},
		{"method arguments", dialect.Meow, meowHead + "nya(u.hostname(1))\n", "u.hostname expects 0 arguments but got 1"},
		{"method result", dialect.Meow, meowHead + "nya(u.hostname() + 1)\n", "Cannot add string and int"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compileToGo(t, tt.d, tt.src)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want an error containing %q", err, tt.want)
			}
		})
	}
}

// Started green: a method with no result of its own answers its receiver, so
// the call has the receiver's type and can be followed by another.
func TestGoMethodWithNoResultAnswersItsReceiverWhenRun(t *testing.T) {
	src := "nab go \"bytes\"\nnyan b = bytes.new_buffer_string(\"abc\")\nnya(b.len())\nnya(b.reset().len())\nnya(b.write_string(\"xy\")?)\n"
	got := runBinary(t, dialect.Meow, src)
	if got.status != 0 || got.stdout != "3\n0\n2\n" {
		t.Errorf("status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
}

// Started green: what is not a struct is indexed as before, and the dot form
// the error recommends builds and runs.
func TestGoStructDotFormBuildsAndDictsAreStillIndexed(t *testing.T) {
	src := "nab go \"net/url\"\nnyan u = url.parse_request_uri(\"/a?b=1\")?\nnyan q = url.parse_query(u.raw_query)?\nnya(u.path)\nnya(q[\"b\"])\nnya(u.hostname() == \"\")\n"
	got := runBinary(t, dialect.Meow, src)
	if got.status != 0 || got.stdout != "/a\n[1]\ntrue\n" {
		t.Errorf("status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
}
