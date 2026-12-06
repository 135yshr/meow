package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

// readerMembers is what a strings.Reader knows about itself: it can stand where
// an io.Reader is wanted.
type readerMembers struct{}

func (readerMembers) Lookup(string) (types.GoSelector, bool) { return types.GoSelector{}, false }
func (readerMembers) Names() []string                        { return nil }
func (readerMembers) AssignableTo(dst types.GoType) bool {
	return dst.Pkg == "io" && dst.Name == "Reader"
}

var (
	ioReader  = types.GoType{Pkg: "io", Name: "Reader"}
	strReader = types.GoType{Pkg: "strings", Name: "Reader", Members: readerMembers{}}
	timeType  = types.GoType{Pkg: "time", Name: "Time"}
	durType   = types.GoType{Pkg: "time", Name: "Duration", Repr: tInt}
	clientT   = types.GoType{Pkg: "aws", Name: "Client"}
	inputT    = types.GoType{Pkg: "aws", Name: "Input"}
)

func gp(t types.Type, nilable bool) types.GoParam {
	return types.GoParam{Type: t, Go: t.String(), Nilable: nilable}
}

var argGo = fakeGo{
	"strings.to_upper":   funcGo["strings.to_upper"],
	"math.sqrt":          funcGo["math.sqrt"],
	"os.write_file":      goFn("os", "WriteFile", types.GoFunc{Params: []types.GoParam{prm(tString), {Type: tString, Go: "[]byte", Nilable: true}, prm(tInt)}, Fails: true}),
	"bytes.sum":          funcGo["bytes.sum"],
	"net/url.parse":      funcGo["net/url.parse"],
	"net/url.must":       goFn("net/url", "Must", types.GoFunc{Params: []types.GoParam{prm(tString)}, Results: []types.Type{urlType}}),
	"net/url.host":       goFn("net/url", "Host", types.GoFunc{Params: []types.GoParam{gp(urlType, true)}, Results: []types.Type{tString}}),
	"strings.new_reader": goFn("strings", "NewReader", types.GoFunc{Params: []types.GoParam{prm(tString)}, Results: []types.Type{strReader}}),
	"io.read_all":        goFn("io", "ReadAll", types.GoFunc{Params: []types.GoParam{gp(ioReader, true)}, Results: []types.Type{tString}, Fails: true}),
	"aws.run":            goFn("aws", "Run", types.GoFunc{Params: []types.GoParam{gp(clientT, true), gp(inputT, true)}, Results: []types.Type{tString}}),
	"time.after":         goFn("time", "After", types.GoFunc{Params: []types.GoParam{prm(durType)}, Results: []types.Type{tInt}}),
	"time.since":         goFn("time", "Since", types.GoFunc{Params: []types.GoParam{prm(timeType)}, Results: []types.Type{tInt}}),
	"net/url.names":      goFn("net/url", "Names", types.GoFunc{Params: []types.GoParam{gp(types.ListType{Elem: tString}, true)}, Results: []types.Type{tInt}}),
}

func argErrs(t *testing.T, imports, expr string) string {
	t.Helper()
	_, errs := goCheck(t, imports+"nyan x = "+expr+"\n", argGo)
	return messages(errs)
}

func TestGoArgumentsAreCheckedAgainstTheParameters(t *testing.T) {
	str, mth := "nab go \"strings\"\n", "nab go \"math\"\n"
	tests := []struct{ imports, expr, want string }{
		{str, "strings.to_upper(5)", "Argument 1: expected string but got int"},
		{mth, "math.sqrt(\"4\")", "Argument 1: expected float but got string"},
		{mth, "math.sqrt(4)", ""},
		{mth, "math.sqrt(4.5)", ""},
		{"nab go \"os\"\n", "os.write_file(\"f\", \"data\", 420)", ""},
		{"nab go \"os\"\n", "os.write_file(\"f\", 5, 420)", "Argument 2: expected string but got int"},
		{"nab go \"os\"\n", "os.write_file(\"f\", \"d\", 4.5)", "Argument 3: expected int but got float"},
		{"nab go \"bytes\"\n", "bytes.sum([1, 2])", ""},
		{"nab go \"bytes\"\n", "bytes.sum([\"a\"])", "Argument 1: expected list[int] but got list[string]"},
		{"nab go \"bytes\"\n", "bytes.sum([])", ""},
		{"nab go \"bytes\"\n", "bytes.sum(())", ""},
		// A tuple goes where Go wants a slice or an array, as it does when
		// the program runs (#273).
		{"nab go \"bytes\"\n", "bytes.sum((1, 2))", ""},
		{"nab go \"bytes\"\n", "bytes.sum((1, \"a\"))", "Argument 1: expected list[int] but got (int, string)"},
		{str, "strings.to_upper(())", "Argument 1: expected string but got unit"},
	}
	for _, tt := range tests {
		got := argErrs(t, tt.imports, tt.expr)
		if tt.want == "" && got != "" {
			t.Errorf("%s: unexpected errors %q", tt.expr, got)
		}
		if tt.want != "" && !strings.Contains(got, tt.want) {
			t.Errorf("%s: errors %q, want %q", tt.expr, got, tt.want)
		}
	}
}

func TestGoArgumentOfUnknownTypePassesEverywhere(t *testing.T) {
	if got := argErrs(t, "nab go \"strings\"\nnab go \"os\"\n", "strings.to_upper(os.nothing())"); got != "" {
		t.Errorf("%s", got)
	}
}

func TestGoValuesFitTheirOwnTypeAndNoOther(t *testing.T) {
	url := "nab go \"net/url\"\nnab go \"time\"\n"
	tests := []struct{ expr, want string }{
		{"url.host(url.must(\"x\"))", ""},
		{"time.since(url.must(\"x\"))", "Argument 1: expected time.Time but got"},
		{"time.after(5)", ""},
		{"time.after(\"5\")", "Argument 1: expected time.Duration but got string"},
		{"url.names([\"a\"])", ""},
		{"url.host({})", ""},
		{"url.host({\"a\": 1})", ""},
		{"url.host(5)", "Argument 1: expected url.URL but got int"},
	}
	for _, tt := range tests {
		got := argErrs(t, url, tt.expr)
		if tt.want == "" && got != "" {
			t.Errorf("%s: unexpected errors %q", tt.expr, got)
		}
		if tt.want != "" && !strings.Contains(got, tt.want) {
			t.Errorf("%s: errors %q, want %q", tt.expr, got, tt.want)
		}
	}
}

func TestGoInterfaceParameterTakesWhatGoSaysIsAssignable(t *testing.T) {
	imp := "nab go \"io\"\nnab go \"strings\"\nnab go \"net/url\"\n"
	if got := argErrs(t, imp, "io.read_all(strings.new_reader(\"hi\"))"); got != "" {
		t.Errorf("a strings.Reader is an io.Reader: %s", got)
	}
	got := argErrs(t, imp, "io.read_all(url.must(\"x\"))")
	if !strings.Contains(got, "Argument 1: expected io.Reader but got url.URL") {
		t.Errorf("a url.URL is not an io.Reader: %q", got)
	}
}

func TestGoStructParameterTakesABasketLiteral(t *testing.T) {
	imp := "nab go \"aws\"\n"
	if got := argErrs(t, imp, "aws.run({}, {\"limit\": 1})"); got != "" {
		t.Errorf("a basket stands for a struct, as it does when the program runs: %s", got)
	}
}
