package checker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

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
		src  string
	}{
		{"meow snake", "nab go \"net/http\"\nnyan r = http.request()\nnyan x = r.request_uri\n"},
		{"meow lowercase", "nab go \"net/http\"\nnyan r = http.request()\nnyan x = r.requesturi\n"},
		{"meow Go spelling", "nab go \"net/http\"\nnyan r = http.request()\nnyan x = r.RequestURI\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, errs := goCheck(t, tt.src, reqGo)
			if len(errs) > 0 {
				t.Fatal(messages(errs))
			}
			if got := info.VarTypes["x"]; got == nil || got.String() != "string" {
				t.Errorf("x has type %v, want string", got)
			}
		})
	}
}
