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
