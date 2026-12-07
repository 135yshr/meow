package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

var addrType = types.GoType{Pkg: "net/url", PkgName: "url", Name: "URL", Members: fakeMembers{
	"Host":     field("Host", tString),
	"RawQuery": field("RawQuery", tString),
	"Port":     method("Port", types.GoFunc{Results: []types.Type{tString}}),
}}

// valuesType is read as a dict, whose keys are the program's own.
var valuesType = types.GoType{Pkg: "net/url", PkgName: "url", Name: "Values", Repr: types.MapType{Val: types.ListType{Elem: tString}},
	Members: fakeMembers{"Get": method("Get", types.GoFunc{Params: []types.GoParam{prm(tString)}, Results: []types.Type{tString}})}}

var indexGo = fakeGo{
	"net/url.address": goFn("net/url", "Address", types.GoFunc{Results: []types.Type{addrType}}),
	"net/url.values":  goFn("net/url", "Values", types.GoFunc{Results: []types.Type{valuesType}}),
}

const meowIndexHead = "nab go \"net/url\"\nnyan u = url.address()\nnyan v = url.values()\nnyan k = \"host\"\n"

func indexErrs(t *testing.T, expr string) string {
	t.Helper()
	_, errs := goCheck(t, meowIndexHead+"nyan x = "+expr+"\n", indexGo)
	return messages(errs)
}

// [42] The spelling the checker recommends is recorded for the formatter, next
// to the index it refused.
func TestIndexingAGoStructRecordsTheRecommendedSpelling(t *testing.T) {
	info, _ := goCheck(t, meowIndexHead+"nyan x = u[\"raw_query\"]\n", indexGo)
	if len(info.GoFieldIndexes) != 1 {
		t.Fatalf("GoFieldIndexes has %d entries, want 1", len(info.GoFieldIndexes))
	}
	for _, spelled := range info.GoFieldIndexes {
		if spelled != "raw_query" {
			t.Errorf("recorded %q, want %q", spelled, "raw_query")
		}
	}
}

// [43] An index that is not a literal, or names no field, is refused without
// recommending anything, and records nothing.
func TestIndexingAGoStructByAnythingElseIsRefusedWithoutAFix(t *testing.T) {
	for _, expr := range []string{"u[k]", "u[\"nope\"]", "u[\"port\"]"} {
		got := indexErrs(t, expr)
		if !strings.Contains(got, "Go struct") || strings.Contains(got, "write") {
			t.Errorf("%s: errors %q, want a refusal without a recommendation", expr, got)
		}
	}
	info, _ := goCheck(t, meowIndexHead+"nyan x = u[k]\n", indexGo)
	if len(info.GoFieldIndexes) != 0 {
		t.Errorf("recorded %v for an index with no rewrite", info.GoFieldIndexes)
	}
}

// [44] Started green: a dict, a Go type read as a dict, and a value of no known
// type go on being indexed.
func TestIndexingWhatIsNotAGoStructStillWorks(t *testing.T) {
	for _, expr := range []string{"v[\"name\"]", "v[k]", "{\"a\": 1}[\"a\"]"} {
		if got := indexErrs(t, expr); got != "" {
			t.Errorf("%s: %s", expr, got)
		}
	}
	// Nothing is known of what a list holds, or a call of a Go function with no
	// signature gives back.
	_, errs := goCheck(t, "nab go \"net/url\"\nnyan d = [url.address()]\nnyan y = [1][0]\nnyan x = {\"a\": 1}[\"a\"]\n", nil)
	if len(errs) > 0 {
		t.Errorf("without Go packages: %s", messages(errs))
	}
}

// [41] Indexing a struct with a string literal is refused, and the error says
// the field is read with a dot, spelled as meow spells it.
func TestIndexingAGoStructByLiteralRecommendsTheDot(t *testing.T) {
	got := indexErrs(t, "u[\"raw_query\"]")
	for _, want := range []string{"url.URL is a Go struct", "write u.raw_query"} {
		if !strings.Contains(got, want) {
			t.Errorf("errors %q, want %q", got, want)
		}
	}
	if got := indexErrs(t, "u[\"host\"]"); !strings.Contains(got, "write u.host") {
		t.Errorf("errors %q", got)
	}
}
