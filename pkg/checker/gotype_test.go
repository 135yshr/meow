package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/types"
	"github.com/135yshr/meow/pkg/whisker"
)

// fakeGo knows a few members, by import path and the name as written.
type fakeGo map[string]types.GoMember

func (f fakeGo) Member(path, written string) (types.GoMember, error) {
	if m, ok := f[path+"."+written]; ok {
		return m, nil
	}
	return types.GoMember{}, &types.GoMemberError{Path: path, Written: written}
}

var urlGo = fakeGo{
	"net/url.URL": {Kind: types.GoTypeMember, Path: "net/url", Name: "URL",
		Type: types.GoType{Pkg: "net/url", PkgName: "url", Name: "URL"}},
	"net/url.parse": {Kind: types.GoFuncMember, Path: "net/url", Name: "Parse"},
	"time.Duration": {Kind: types.GoTypeMember, Path: "time", Name: "Duration",
		Type: types.GoType{Pkg: "time", Name: "Duration", Repr: types.IntType{}}},
}

func goCheck(t *testing.T, src string, gp types.GoPackages) (*checker.TypeInfo, []*checker.TypeError) {
	t.Helper()
	prog, perrs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
	if len(perrs) > 0 {
		t.Fatal(perrs)
	}
	var opts []checker.Option
	if gp != nil {
		opts = append(opts, checker.WithGoPackages(gp))
	}
	return checker.NewWithDialect(dialect.Meow, opts...).Check(prog)
}

func TestGoTypeWrittenAsATypeResolvesThroughTheGoPackages(t *testing.T) {
	info, errs := goCheck(t, "nab go \"net/url\"\nmeow f(u url.URL) url.URL { u }\n", urlGo)
	if len(errs) > 0 {
		t.Fatal(messages(errs))
	}
	ft := info.FuncTypes["f"]
	if len(ft.Params) != 1 || ft.Params[0].String() != "url.URL" || ft.Return.String() != "url.URL" {
		t.Errorf("f has type %v", ft)
	}
	if _, ok := ft.Params[0].(types.GoType); !ok {
		t.Errorf("the parameter is %T, want a GoType", ft.Params[0])
	}
}

func TestGoTypeWithoutGoPackagesIsUndetermined(t *testing.T) {
	info, errs := goCheck(t, "nab go \"net/url\"\nmeow f(u url.URL) { u }\n", nil)
	if len(errs) > 0 {
		t.Fatal(messages(errs))
	}
	if got := info.FuncTypes["f"].Params[0]; !types.IsAny(got) {
		t.Errorf("parameter is %v, want any", got)
	}
}

func TestGoTypeFromAnUnreadablePackageIsUndetermined(t *testing.T) {
	_, errs := goCheck(t, "nab go \"net/url\"\nmeow f(u url.URL) { u }\n", &noGoPackages{})
	if len(errs) > 0 {
		t.Fatal(messages(errs))
	}
}

func TestGoTypeErrors(t *testing.T) {
	for name, tc := range map[string]struct{ src, want string }{
		"unknown member": {"nab go \"net/url\"\nmeow f(u url.Nope) { u }\n", "package url has no type Nope"},
		"not imported":   {"meow f(u url.URL) { u }\n", "url is not a Go package imported with nab go"},
		"imported other": {"nab go \"time\"\nmeow f(u url.URL) { u }\n", "url is not a Go package imported with nab go"},
		"too many dots":  {"nab go \"net/url\"\nmeow f(u a.url.URL) { u }\n", "a.url.URL is not a type: write package.Type"},
		"not a type":     {"nab go \"net/url\"\nmeow f(u url.parse) { u }\n", "url.parse is not a type"},
	} {
		_, errs := goCheck(t, tc.src, urlGo)
		if len(errs) != 1 || !strings.Contains(errs[0].Message, tc.want) {
			t.Errorf("%s: got %q, want one containing %q", name, messages(errs), tc.want)
			continue
		}
		if errs[0].Pos.Line != 2 && name != "not imported" {
			t.Errorf("%s: error at line %d, want the type's line", name, errs[0].Pos.Line)
		}
	}
}

func TestGoTypeErrorsWithoutGoPackagesStillSayNotImported(t *testing.T) {
	_, errs := goCheck(t, "meow f(u url.URL) { u }\n", nil)
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "not a Go package imported") {
		t.Errorf("got %q", messages(errs))
	}
}

func TestWhiskerSaysImportGo(t *testing.T) {
	prog, perrs := whisker.Parse("fn f(u url.URL) Int { 1 }\n", "t.wsk")
	if len(perrs) > 0 {
		t.Fatal(perrs)
	}
	_, errs := checker.NewWithDialect(dialect.Whisker, checker.WithGoPackages(urlGo)).Check(prog)
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "import go") {
		t.Errorf("got %q", messages(errs))
	}
}

func TestNamedBasicGoTypeTakesAndGivesItsRepr(t *testing.T) {
	src := "nab go \"time\"\nmeow wait(d time.Duration) int { d }\nmeow secs(n int) time.Duration { n }\nnya(wait(5))\nnya(secs(3) + 1)\n"
	if _, errs := goCheck(t, src, urlGo); len(errs) > 0 {
		t.Errorf("an int and a Duration agree: %s", messages(errs))
	}
	bad := "nab go \"time\"\nmeow wait(d time.Duration) { d }\nnya(wait(\"soon\"))\n"
	if _, errs := goCheck(t, bad, urlGo); !strings.Contains(messages(errs), "Argument 1: expected time.Duration but got string") {
		t.Errorf("a string is not a Duration: %q", messages(errs))
	}
}
