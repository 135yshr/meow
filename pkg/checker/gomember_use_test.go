package checker_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

// fakeMembers is the fields and methods of a Go type, by the name Go spells.
type fakeMembers map[string]types.GoSelector

func (f fakeMembers) Lookup(name string) (types.GoSelector, bool) {
	s, ok := f[name]
	return s, ok
}

func (f fakeMembers) Names() []string {
	names := make([]string, 0, len(f))
	for n := range f {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func field(name string, t types.Type) types.GoSelector {
	return types.GoSelector{Kind: types.GoFieldMember, Name: name, Type: t}
}

func method(name string, f types.GoFunc) types.GoSelector {
	return types.GoSelector{Kind: types.GoMethodMember, Name: name, Func: &f}
}

var respType = types.GoType{Pkg: "net/http", PkgName: "http", Name: "Response", Members: fakeMembers{
	"StatusCode": field("StatusCode", tInt),
	"Status":     field("Status", tString),
}}

// memberGo makes values of Go types with fields and methods.
var memberGo = fakeGo{
	"net/http.response": goFn("net/http", "Response", types.GoFunc{Results: []types.Type{respType}}),
}

func memberVar(t *testing.T, expr string) (typ, errs string) {
	t.Helper()
	info, tes := goCheck(t, "nab go \"net/http\"\nnyan r = http.response()\nnyan x = "+expr+"\n", memberGo)
	if info != nil && info.VarTypes["x"] != nil {
		typ = info.VarTypes["x"].String()
	}
	return typ, messages(tes)
}

// [36] A field of a Go struct has the type Go gives it.
func TestGoFieldHasItsType(t *testing.T) {
	for expr, want := range map[string]string{"r.status_code": "int", "r.status": "string"} {
		if got, errs := memberVar(t, expr); errs != "" || got != want {
			t.Errorf("%s: type %q, errors %q; want %q", expr, got, errs, want)
		}
	}
}

// [36] A member the type does not have is an error that names what it does
// have. Written together with the field typing, so it started green.
func TestGoFieldThatDoesNotExistIsAnErrorWithCandidates(t *testing.T) {
	_, errs := memberVar(t, "r.status_cod")
	for _, want := range []string{"Response has no field or method status_cod", "did you mean status, status_code"} {
		if !strings.Contains(errs, want) {
			t.Errorf("errors %q, want %q", errs, want)
		}
	}
	if _, errs := memberVar(t, "r.zzz"); !strings.Contains(errs, "Response has no field or method zzz") || strings.Contains(errs, "did you mean") {
		t.Errorf("errors %q", errs)
	}
}
