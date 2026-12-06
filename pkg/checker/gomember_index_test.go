package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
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

const (
	meowIndexHead    = "nab go \"net/url\"\nnyan u = url.address()\nnyan v = url.values()\nnyan k = \"host\"\n"
	whiskerIndexHead = "import go \"net/url\"\n\nu := url.address()\nv := url.values()\nk := \"host\"\n"
)

func indexErrs(t *testing.T, d *dialect.Dialect, expr string) string {
	t.Helper()
	head, bind := meowIndexHead, "nyan x = "
	if d == dialect.Whisker {
		head, bind = whiskerIndexHead, "x := "
	}
	_, errs := goCheckIn(t, d, head+bind+expr+"\n", indexGo)
	return messages(errs)
}

// [42] Whisker's recommendation is camelCase, and it is the spelling that is
// recorded for the formatter, next to the index it refused.
func TestIndexingAGoStructInWhiskerRecommendsCamelCaseAndRecordsIt(t *testing.T) {
	got := indexErrs(t, dialect.Whisker, "u[\"raw_query\"]")
	if !strings.Contains(got, "write u.rawQuery") {
		t.Errorf("errors %q, want write u.rawQuery", got)
	}
	for _, tt := range []struct {
		d    *dialect.Dialect
		head string
		bind string
		want string
	}{
		{dialect.Meow, meowIndexHead, "nyan x = ", "raw_query"},
		{dialect.Whisker, whiskerIndexHead, "x := ", "rawQuery"},
	} {
		info, _ := goCheckIn(t, tt.d, tt.head+tt.bind+"u[\"raw_query\"]\n", indexGo)
		if len(info.GoFieldIndexes) != 1 {
			t.Fatalf("%v: GoFieldIndexes has %d entries, want 1", tt.d == dialect.Whisker, len(info.GoFieldIndexes))
		}
		for _, spelled := range info.GoFieldIndexes {
			if spelled != tt.want {
				t.Errorf("recorded %q, want %q", spelled, tt.want)
			}
		}
	}
}

// [43] An index that is not a literal, or names no field, is refused without
// recommending anything, and records nothing.
func TestIndexingAGoStructByAnythingElseIsRefusedWithoutAFix(t *testing.T) {
	for _, d := range []*dialect.Dialect{dialect.Meow, dialect.Whisker} {
		for _, expr := range []string{"u[k]", "u[\"nope\"]", "u[\"port\"]"} {
			got := indexErrs(t, d, expr)
			if !strings.Contains(got, "Go struct") || strings.Contains(got, "write") {
				t.Errorf("%s: errors %q, want a refusal without a recommendation", expr, got)
			}
		}
	}
	info, _ := goCheckIn(t, dialect.Meow, meowIndexHead+"nyan x = u[k]\n", indexGo)
	if len(info.GoFieldIndexes) != 0 {
		t.Errorf("recorded %v for an index with no rewrite", info.GoFieldIndexes)
	}
}

// [44] Started green: a dict, a Go type read as a dict, and a value of no known
// type go on being indexed.
func TestIndexingWhatIsNotAGoStructStillWorks(t *testing.T) {
	for _, expr := range []string{"v[\"name\"]", "v[k]", "{\"a\": 1}[\"a\"]"} {
		if got := indexErrs(t, dialect.Meow, expr); got != "" {
			t.Errorf("%s: %s", expr, got)
		}
	}
	// Nothing is known of what a list holds, or a call of a Go function with no
	// signature gives back.
	_, errs := goCheck(t, "nab go \"net/url\"\nnyan d = [url.address()]\nnyan y = [1][0]\nnyan x = {\"a\": 1}[\"a\"]\n", nil)
	if len(errs) > 0 {
		t.Errorf("without Go packages: %s", messages(errs))
	}
	if got := indexErrs(t, dialect.Whisker, "v[\"name\"]"); got != "" {
		t.Errorf("Whisker: %s", got)
	}
}

// [41] Indexing a struct with a string literal is refused, and the error says
// the field is read with a dot, spelled as the dialect spells it.
func TestIndexingAGoStructByLiteralRecommendsTheDot(t *testing.T) {
	got := indexErrs(t, dialect.Meow, "u[\"raw_query\"]")
	for _, want := range []string{"url.URL is a Go struct", "write u.raw_query"} {
		if !strings.Contains(got, want) {
			t.Errorf("errors %q, want %q", got, want)
		}
	}
	if got := indexErrs(t, dialect.Meow, "u[\"host\"]"); !strings.Contains(got, "write u.host") {
		t.Errorf("errors %q", got)
	}
}
