package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

var varGo = fakeGo{
	"math.pi":          {Kind: types.GoConstMember, Path: "math", Name: "Pi", Type: tFloat},
	"time.utc":         {Kind: types.GoVarMember, Path: "time", Name: "UTC", Type: types.GoType{Pkg: "time", Name: "Location"}},
	"os.args":          {Kind: types.GoVarMember, Path: "os", Name: "Args", Type: types.ListType{Elem: tString}},
	"strings.to_upper": funcGo["strings.to_upper"],
}

func TestGoPackageVariablesAndConstantsAreTyped(t *testing.T) {
	tests := []struct{ imports, expr, want string }{
		{"nab go \"math\"\n", "math.pi", "float"},
		{"nab go \"time\"\n", "time.utc", "time.Location"},
		{"nab go \"os\"\n", "os.args", "list[string]"},
		{"nab go \"math\"\n", "math.pi * 2.0", "float"},
	}
	for _, tt := range tests {
		info, errs := goCheck(t, tt.imports+"nyan x = "+tt.expr+"\n", varGo)
		if len(errs) > 0 || info.VarTypes["x"].String() != tt.want {
			t.Errorf("%s: type %v, errors %q; want %s", tt.expr, info.VarTypes["x"], messages(errs), tt.want)
		}
	}
	_, errs := goCheck(t, "nab go \"math\"\nnyan x = math.pi + \"a\"\n", varGo)
	if !strings.Contains(messages(errs), "Cannot add float and string") {
		t.Errorf("errors %q", messages(errs))
	}
}

func TestAGoFunctionReadAsAValueStaysOpen(t *testing.T) {
	info, errs := goCheck(t, "nab go \"strings\"\nnyan f = strings.to_upper\n", varGo)
	if len(errs) > 0 || !types.IsAny(info.VarTypes["f"]) {
		t.Errorf("type %v, errors %q", info.VarTypes["f"], messages(errs))
	}
}
