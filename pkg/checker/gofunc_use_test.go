package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

var useGo = fakeGo{
	"strconv.atoi":     funcGo["strconv.atoi"],
	"strings.cut":      funcGo["strings.cut"],
	"net/url.parse":    funcGo["net/url.parse"],
	"os.args":          varGo["os.args"],
	"os.environ":       goFn("os", "Environ", types.GoFunc{Results: []types.Type{types.ListType{Elem: tString}}}),
	"url.values":       {},
	"gen.map":          {Kind: types.GoFuncMember, Path: "gen", Name: "Map"},
	"time.tick":        goFn("time", "Tick", types.GoFunc{Params: []types.GoParam{prm(tInt)}, Results: []types.Type{tAny}}),
	"net/url.user_dir": goFn("net/url", "UserDir", types.GoFunc{Results: []types.Type{urlType}}),
}

func useErrs(t *testing.T, src string) string {
	t.Helper()
	_, errs := goCheck(t, src, useGo)
	return messages(errs)
}

func TestAnUnhandledGoResultIsNotANumber(t *testing.T) {
	imp := "nab go \"strconv\"\n"
	if got := useErrs(t, imp+"nyan x = strconv.atoi(\"x\") + 1\n"); !strings.Contains(got, "Cannot add") {
		t.Errorf("errors %q", got)
	}
	ok := []string{
		"pounce meow f(s string) landing[int, string] { nyan n = strconv.atoi(s)?\n bring landed(n + 1) }\n",
		"nyan x = settle(strconv.atoi(\"5\"), 0) + 1\n",
		"nyan x = peek(strconv.atoi(\"5\")) { landed(n) => n, tumbled(e) => 0 } + 1\n",
	}
	for _, src := range ok {
		if got := useErrs(t, imp+src); got != "" {
			t.Errorf("%s: unexpected errors %q", src, got)
		}
	}
}

func TestMultipleGoResultsDestructureAsATuple(t *testing.T) {
	imp := "nab go \"strings\"\n"
	if got := useErrs(t, imp+"nyan (before, after, found) = strings.cut(\"a=b\", \"=\")\nnyan y = before + after\nnyan z = !found\n"); got != "" {
		t.Errorf("unexpected errors %q", got)
	}
	got := useErrs(t, imp+"nyan (before, after, found) = strings.cut(\"a=b\", \"=\")\nnyan y = found + 1\n")
	if !strings.Contains(got, "Cannot add bool and int") {
		t.Errorf("errors %q", got)
	}
}

func TestSettleDefaultMustFitWhatTheGoResultHolds(t *testing.T) {
	imp := "nab go \"net/url\"\n"
	got := useErrs(t, imp+"nyan u = settle(url.parse(\"://nope\"), \"not a url\")\n")
	if !strings.Contains(got, "the default is string, but the landing holds url.URL") {
		t.Errorf("errors %q", got)
	}
}

func TestAGoCallWithNoSignatureOrAnOpenResultIsLeftAlone(t *testing.T) {
	// A generic function has no signature the checker reads: nothing is
	// counted or typed, so any arguments pass and the result is open.
	info, errs := goCheck(t, "nab go \"gen\"\nnyan x = gen.map(1, 2, 3)\n", useGo)
	if len(errs) > 0 || !types.IsAny(info.VarTypes["x"]) {
		t.Errorf("type %v, errors %q", info.VarTypes["x"], messages(errs))
	}
	// A result the runtime has no shape for is open too.
	info, errs = goCheck(t, "nab go \"time\"\nnyan x = time.tick(1)\n", useGo)
	if len(errs) > 0 || !types.IsAny(info.VarTypes["x"]) {
		t.Errorf("type %v, errors %q", info.VarTypes["x"], messages(errs))
	}
}

func TestANilFromGoMayBeComparedWithUnit(t *testing.T) {
	for _, src := range []string{
		"nab go \"os\"\nnyan a = os.args == ()\n",
		"nab go \"os\"\nnyan a = os.environ() != ()\n",
		"nab go \"os\"\nnyan a = () == os.args\n",
		"nab go \"net/url\"\nnyan a = url.user_dir() == ()\n",
	} {
		if got := useErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors %q", src, got)
		}
	}
	// Elsewhere a list and a unit are still different things.
	got := useErrs(t, "nyan a = [1] == 5\n")
	if !strings.Contains(got, "Cannot compare") {
		t.Errorf("errors %q", got)
	}
}
