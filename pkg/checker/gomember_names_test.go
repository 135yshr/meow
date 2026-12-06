package checker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/types"
	"github.com/135yshr/meow/pkg/whisker"
)

// goCheckIn checks src in either dialect with the Go packages given.
func goCheckIn(t *testing.T, d *dialect.Dialect, src string, gp types.GoPackages) (*checker.TypeInfo, []*checker.TypeError) {
	t.Helper()
	if d != dialect.Whisker {
		return goCheck(t, src, gp)
	}
	prog, perrs := whisker.Parse(src, "t.wsk")
	if len(perrs) > 0 {
		t.Fatalf("parse: %v\n%s", perrs, src)
	}
	return checker.NewWithDialect(d, checker.WithGoPackages(gp)).Check(prog)
}

var reqType = types.GoType{Pkg: "net/http", PkgName: "http", Name: "Request", Members: fakeMembers{
	"RequestURI": field("RequestURI", tString),
	"RawQuery":   field("RawQuery", tString),
	"Method":     field("Method", tString),
}}

var reqGo = fakeGo{
	"net/http.request": goFn("net/http", "Request", types.GoFunc{Results: []types.Type{reqType}}),
}

// [37] Fields are matched by the rule a package's members are: the program's
// spelling, with only its own underscores removed, against Go's name.
func TestGoFieldNamesFollowTheMemberMatchingRule(t *testing.T) {
	tests := []struct {
		name string
		d    *dialect.Dialect
		src  string
	}{
		{"meow snake", dialect.Meow, "nab go \"net/http\"\nnyan r = http.request()\nnyan x = r.request_uri\n"},
		{"meow lowercase", dialect.Meow, "nab go \"net/http\"\nnyan r = http.request()\nnyan x = r.requesturi\n"},
		{"meow Go spelling", dialect.Meow, "nab go \"net/http\"\nnyan r = http.request()\nnyan x = r.RequestURI\n"},
		{"whisker camel", dialect.Whisker, "import go \"net/http\"\n\nr := http.request()\nx := r.rawQuery\n"},
		{"whisker acronym", dialect.Whisker, "import go \"net/http\"\n\nr := http.request()\nx := r.requestURI\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, errs := goCheckIn(t, tt.d, tt.src, reqGo)
			if len(errs) > 0 {
				t.Fatal(messages(errs))
			}
			if got := info.VarTypes["x"]; got == nil || got.String() != "string" && got.String() != "String" {
				t.Errorf("x has type %v, want string", got)
			}
		})
	}
}
