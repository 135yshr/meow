package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/types"
)

// builderType is a handle with methods: the receiver is left out of each
// signature.
var builderType = types.GoType{Pkg: "strings", Name: "Builder", Members: fakeMembers{
	"Len":         method("Len", types.GoFunc{Results: []types.Type{tInt}}),
	"WriteString": method("WriteString", types.GoFunc{Params: []types.GoParam{prm(tString)}, Results: []types.Type{tInt}, Fails: true}),
	"Grow":        method("Grow", types.GoFunc{Params: []types.GoParam{prm(tInt)}}),
	"Close":       method("Close", types.GoFunc{Fails: true}),
	"Scan":        method("Scan", types.GoFunc{Params: []types.GoParam{prm(tString), ptrPrm(tInt)}, Fails: true}),
	"Fill":        method("Fill", types.GoFunc{Params: []types.GoParam{ptrPrm(tInt)}}),
	"Replace":     method("Replace", types.GoFunc{Params: []types.GoParam{prm(tString)}, Results: []types.Type{tString}}),
	"Generic":     {Kind: types.GoMethodMember, Name: "Generic"},
}}

var holderType = types.GoType{Pkg: "p", Name: "Holder", Members: fakeMembers{
	"Body": field("Body", builderType),
}}

var callGo = fakeGo{
	"strings.Builder": {Kind: types.GoTypeMember, Path: "strings", Name: "Builder", Type: builderType},
	"strings.builder": goFn("strings", "Builder", types.GoFunc{Results: []types.Type{builderType}}),
	"p.holder":        goFn("p", "Holder", types.GoFunc{Results: []types.Type{holderType}}),
}

func callVar(t *testing.T, expr string) (typ, errs string) {
	t.Helper()
	info, tes := goCheck(t, "nab go \"strings\"\nnab go \"p\"\nnyan b = strings.builder()\nnyan h = p.holder()\nnyan x = "+expr+"\n", callGo)
	if info != nil && info.VarTypes["x"] != nil {
		typ = info.VarTypes["x"].String()
	}
	return typ, messages(tes)
}

// [38] A method call is checked against the signature Go gives it, and takes
// the type its results give.
func TestGoMethodCallResultsAreTyped(t *testing.T) {
	tests := []struct{ expr, want string }{
		{"b.len()", "int"},
		{"b.write_string(\"a\")", "Result[int, string]"},
		{"b.replace(\"a\")", "string"},
		{"b.scan(\"a\", _)", "Result[int, string]"},
		{"b.generic(1, 2)", "any"},
	}
	for _, tt := range tests {
		got, errs := callVar(t, tt.expr)
		if errs != "" || got != tt.want {
			t.Errorf("%s: type %q, errors %q; want %q", tt.expr, got, errs, tt.want)
		}
	}
}

// [38] A method with nothing of its own to answer returns its receiver when the
// program runs (whatItWasCalledOn), and a Result of it when it can fail; with
// a `_` it answers what was written there instead. So the checker types the
// call the same way, and a call can follow it.
func TestGoMethodWithNoResultAnswersItsReceiver(t *testing.T) {
	tests := []struct{ expr, want string }{
		{"b.grow(1)", "strings.Builder"},
		{"b.close()", "Result[strings.Builder, string]"},
		{"b.fill(_)", "int"},
		{"b.grow(1).len()", "int"},
		{"h.body.len()", "int"},
		{"h.body.grow(2)", "strings.Builder"},
		{"h.body.close()", "Result[strings.Builder, string]"},
	}
	for _, tt := range tests {
		got, errs := callVar(t, tt.expr)
		if errs != "" || got != tt.want {
			t.Errorf("%s: type %q, errors %q; want %q", tt.expr, got, errs, tt.want)
		}
	}
}

// [40] `_` in a method call is held to the parameter, by the rule a function's
// is; a call on a value of no known type still takes it.
func TestOutParameterInAGoMethodCall(t *testing.T) {
	_, errs := callVar(t, "b.write_string(_)")
	want := "b.write_string argument 1: _ marks where a Go function writes its result, so the parameter has to be a pointer or any; this one is string"
	if !strings.Contains(errs, want) {
		t.Errorf("errors %q, want %q", errs, want)
	}
	if _, errs := callVar(t, "b.scan(\"a\", _)"); errs != "" {
		t.Errorf("a pointer parameter takes _: %s", errs)
	}
	// Started green: nothing is known of a value that came out of a dict.
	if _, errs := goCheck(t, "nab go \"strings\"\nnyan d = {\"k\": 1}\nnyan x = d[\"k\"].load(_)\n", callGo); errs != nil && len(errs) > 0 {
		t.Errorf("a call on an unknown value takes _: %s", messages(errs))
	}
}

// [39] A method named without being called is a function of the arguments
// Go gives it, so a pipe into it and a call of it are checked.
func TestBoundGoMethodIsAFunction(t *testing.T) {
	info, errs := goCheck(t, "nab go \"strings\"\nnab go \"p\"\nnyan b = strings.builder()\nnyan m = b.replace\nnyan g = b.grow\n", callGo)
	if len(errs) > 0 {
		t.Fatal(messages(errs))
	}
	m, ok := info.VarTypes["m"].(types.FuncType)
	if !ok || len(m.Params) != 1 || m.Params[0].String() != "string" || m.Return.String() != "string" {
		t.Errorf("b.replace has type %v, want a function from string to string", info.VarTypes["m"])
	}
	g, ok := info.VarTypes["g"].(types.FuncType)
	if !ok || g.Return.String() != "strings.Builder" {
		t.Errorf("b.grow has type %v, want a function that returns the receiver", info.VarTypes["g"])
	}
}

func TestBoundGoMethodIsCheckedWherePiped(t *testing.T) {
	if got, errs := callVar(t, "\"x\" |=| b.replace"); errs != "" || got != "string" {
		t.Errorf("pipe: type %q, errors %q", got, errs)
	}
	if _, errs := callVar(t, "5 |=| b.replace"); !strings.Contains(errs, "Argument 1: expected string but got int") {
		t.Errorf("a piped int: errors %q", errs)
	}
	if _, errs := goCheck(t, "nab go \"strings\"\nnab go \"p\"\nnyan b = strings.builder()\nnyan m = b.replace\nnyan x = m(5)\n", callGo); !strings.Contains(messages(errs), "Argument 1: expected string but got int") {
		t.Errorf("a call of the bound method: errors %q", messages(errs))
	}
}

// Whisker spells the pipe |>, and its types capitalised.
func TestBoundGoMethodIsCheckedWherePipedInWhisker(t *testing.T) {
	src := "import go \"strings\"\nimport go \"p\"\n\nb := strings.builder()\n"
	if _, errs := goCheckIn(t, dialect.Whisker, src+"x := \"a\" |> b.replace\n", callGo); len(errs) > 0 {
		t.Errorf("a piped string: %s", messages(errs))
	}
	_, errs := goCheckIn(t, dialect.Whisker, src+"x := 5 |> b.replace\n", callGo)
	if !strings.Contains(messages(errs), "Argument 1: expected String but got Int") {
		t.Errorf("a piped Int: errors %q", messages(errs))
	}
}

func TestBoundGoMethodAsAnArgument(t *testing.T) {
	if _, errs := callVar(t, "lick([\"a\"], b.replace)"); errs != "" {
		t.Errorf("lick over strings: %s", errs)
	}
	// lick does not check its list's elements against any function (a user
	// function included), so nothing more is asked of a bound method. The
	// first version of this test expected an error here, and was wrong.
}

func TestGoMethodCallChecksItsArguments(t *testing.T) {
	tests := []struct{ expr, want string }{
		{"b.len(1)", "b.len expects 0 arguments but got 1"},
		{"b.write_string()", "b.write_string expects 1 argument but got 0"},
		{"b.write_string(5)", "Argument 1: expected string but got int"},
		{"h.body.len(1)", "h.body.len expects 0 arguments but got 1"},
	}
	for _, tt := range tests {
		if _, errs := callVar(t, tt.expr); !strings.Contains(errs, tt.want) {
			t.Errorf("%s: errors %q, want %q", tt.expr, errs, tt.want)
		}
	}
}

// [47] Started green: what a call of a member of a Go value is allowed to do
// is the rule it always had. A call on a value has no effect of its own (the
// receiver was got by a call that had), and a function of a package does.
func TestGoMemberCallEffectsAreAsTheyWere(t *testing.T) {
	_, errs := goCheck(t, "nab go \"strings\"\nmeow f(b strings.Builder) int {\n  nyan _ = b.write_string(\"a\")\n  b.len()\n}\n", callGo)
	if len(errs) > 0 {
		t.Errorf("a method call in a pure function: %s", messages(errs))
	}
	_, errs = goCheck(t, "nab go \"strings\"\nmeow g() int {\n  nyan b = strings.builder()\n  b.len()\n}\n", callGo)
	if !strings.Contains(messages(errs), "function g is pure, so it cannot call strings.builder, which has side effects") {
		t.Errorf("a package function in a pure function: %q", messages(errs))
	}
}

// [46] Started green: with no Go packages (the playground, verify, export) a
// member, a method and an index are left to the running program as they were.
func TestWithoutGoPackagesMembersAreUndetermined(t *testing.T) {
	src := "nab go \"strings\"\nnyan b = strings.builder()\nnyan a = b.nope\nnyan c = b.nope(1, _)\nnyan d = b[\"nope\"]\nnyan e = b[\"x\"]\nnyan f = b.replace\n"
	info, errs := goCheck(t, src, nil)
	if len(errs) > 0 {
		t.Fatal(messages(errs))
	}
	for _, v := range []string{"a", "c", "d", "e", "f"} {
		if !types.IsAny(info.VarTypes[v]) {
			t.Errorf("%s has type %v, want any", v, info.VarTypes[v])
		}
	}
	if len(info.GoFieldIndexes) != 0 {
		t.Errorf("recorded %v", info.GoFieldIndexes)
	}
}
