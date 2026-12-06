package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

var (
	tString = types.StringType{}
	tInt    = types.IntType{}
	tFloat  = types.FloatType{}
	tAny    = types.AnyType{}
)

func prm(t types.Type) types.GoParam { return types.GoParam{Type: t, Go: t.String()} }

func ptrPrm(target types.Type) types.GoParam { //nolint:unused // the output-argument tests of #278 D use it
	return types.GoParam{Type: target, Go: "*" + target.String(), Out: target, Nilable: true}
}

func anyPrm() types.GoParam {
	return types.GoParam{Type: tAny, Go: "any", Out: tAny, Nilable: true}
}

func goFn(path, name string, f types.GoFunc) types.GoMember {
	return types.GoMember{Kind: types.GoFuncMember, Path: path, Name: name, Func: &f}
}

var urlType = types.GoType{Pkg: "net/url", PkgName: "url", Name: "URL"}

// funcGo is a few Go functions with signatures, by import path and the name as
// written.
var funcGo = fakeGo{
	"strings.to_upper": goFn("strings", "ToUpper", types.GoFunc{Params: []types.GoParam{prm(tString)}, Results: []types.Type{tString}}),
	"strings.count":    goFn("strings", "Count", types.GoFunc{Params: []types.GoParam{prm(tString), prm(tString)}, Results: []types.Type{tInt}}),
	"strconv.atoi":     goFn("strconv", "Atoi", types.GoFunc{Params: []types.GoParam{prm(tString)}, Results: []types.Type{tInt}, Fails: true}),
	"strings.cut": goFn("strings", "Cut", types.GoFunc{Params: []types.GoParam{prm(tString), prm(tString)},
		Results: []types.Type{tString, tString, types.BoolType{}}}),
	"os.remove":  goFn("os", "Remove", types.GoFunc{Params: []types.GoParam{prm(tString)}, Fails: true}),
	"os.getpid":  goFn("os", "Getpid", types.GoFunc{Results: []types.Type{tInt}}),
	"time.sleep": goFn("time", "Sleep", types.GoFunc{Params: []types.GoParam{prm(tInt)}}),
	"fmt.sprintf": goFn("fmt", "Sprintf", types.GoFunc{Params: []types.GoParam{prm(tString), anyPrm()},
		Variadic: true, Results: []types.Type{tString}}),
	"encoding/json.unmarshal": goFn("encoding/json", "Unmarshal", types.GoFunc{Params: []types.GoParam{prm(tString), anyPrm()}, Fails: true}),
	"strconv.parse_int": goFn("strconv", "ParseInt", types.GoFunc{Params: []types.GoParam{prm(tString), prm(tInt), prm(tInt)},
		Results: []types.Type{tInt}, Fails: true}),
	"net/url.parse": goFn("net/url", "Parse", types.GoFunc{Params: []types.GoParam{prm(tString)}, Results: []types.Type{urlType}, Fails: true}),
	"math.sqrt":     goFn("math", "Sqrt", types.GoFunc{Params: []types.GoParam{prm(tFloat)}, Results: []types.Type{tFloat}}),
	"os.write_file": goFn("os", "WriteFile", types.GoFunc{Params: []types.GoParam{prm(tString), prm(tString), prm(tInt)}, Fails: true}),
	"bytes.sum":     goFn("bytes", "Sum", types.GoFunc{Params: []types.GoParam{{Type: types.ListType{Elem: tInt}, Go: "[]int", Nilable: true}}, Results: []types.Type{tInt}}),
	"gen.map":       {Kind: types.GoFuncMember, Path: "gen", Name: "Map"},
}

func varOf(t *testing.T, imports, expr string) (typ, errs string) {
	t.Helper()
	info, tes := goCheck(t, imports+"nyan x = "+expr+"\n", funcGo)
	if info != nil && info.VarTypes["x"] != nil {
		typ = info.VarTypes["x"].String()
	}
	return typ, messages(tes)
}

func TestGoCallResultsAreTyped(t *testing.T) {
	tests := []struct{ imports, expr, want string }{
		{"nab go \"strings\"\n", "strings.count(\"a\", \"b\")", "int"},
		{"nab go \"strings\"\n", "strings.to_upper(\"a\")", "string"},
		{"nab go \"strings\"\n", "strings.cut(\"a\", \"b\")", "(string, string, bool)"},
		{"nab go \"strconv\"\n", "strconv.atoi(\"5\")", "Result[int, string]"},
		{"nab go \"os\"\n", "os.remove(\"f\")", "Result[unit, string]"},
		{"nab go \"os\"\n", "os.getpid()", "int"},
		{"nab go \"time\"\n", "time.sleep(5)", "unit"},
		{"nab go \"strconv\"\n", "strconv.parse_int(\"1\", 10, 64)", "Result[int, string]"},
		{"nab go \"net/url\"\n", "url.parse(\"x\")", "Result[url.URL, string]"},
		{"nab go \"encoding/json\"\n", "json.unmarshal(\"{}\", _)", "Result[any, string]"},
	}
	for _, tt := range tests {
		got, errs := varOf(t, tt.imports, tt.expr)
		if errs != "" || got != tt.want {
			t.Errorf("%s: type %q, errors %q; want %q", tt.expr, got, errs, tt.want)
		}
	}
}

func TestGoCallWithTheWrongNumberOfArguments(t *testing.T) {
	tests := []struct{ imports, expr, want string }{
		{"nab go \"strings\"\n", "strings.count(\"a\")", "strings.count expects 2 arguments but got 1"},
		{"nab go \"strings\"\n", "strings.to_upper(\"a\", \"b\")", "strings.to_upper expects 1 argument but got 2"},
		{"nab go \"os\"\n", "os.getpid(1)", "os.getpid expects 0 arguments but got 1"},
		// The value on the pipe's left is an argument too.
		{"nab go \"strings\"\n", "\"a\" |=| strings.count()", "strings.count expects 2 arguments but got 1"},
		{"nab go \"strings\"\n", "\"a\" |=| strings.to_upper(\"b\")", "strings.to_upper expects 1 argument but got 2"},
	}
	for _, tt := range tests {
		_, errs := varOf(t, tt.imports, tt.expr)
		if !strings.Contains(errs, tt.want) {
			t.Errorf("%s: errors %q, want %q", tt.expr, errs, tt.want)
		}
	}
	if _, errs := varOf(t, "nab go \"strings\"\n", "\"a\" |=| strings.count(\"b\")"); errs != "" {
		t.Errorf("a piped argument counts: %s", errs)
	}
}

func TestGoVariadicCallNeedsTheFixedArgumentsOnly(t *testing.T) {
	imp := "nab go \"fmt\"\n"
	for _, expr := range []string{"fmt.sprintf(\"a\")", "fmt.sprintf(\"a\", 1)", "fmt.sprintf(\"a\", 1, \"b\", 2.5, [1])"} {
		if _, errs := varOf(t, imp, expr); errs != "" {
			t.Errorf("%s: %s", expr, errs)
		}
	}
	_, errs := varOf(t, imp, "fmt.sprintf()")
	if !strings.Contains(errs, "fmt.sprintf expects at least 1 argument but got 0") {
		t.Errorf("errors %q", errs)
	}
}
