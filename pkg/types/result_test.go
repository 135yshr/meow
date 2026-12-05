package types_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

func TestResultTypeString(t *testing.T) {
	if got := (types.ResultType{Value: types.IntType{}}).String(); got != "int | furball" {
		t.Errorf("String = %q", got)
	}
	if got := (types.ResultType{}).String(); got != "furball" {
		t.Errorf("a result with no value is %q", got)
	}
}

func TestResultTypeEquals(t *testing.T) {
	intRes := types.ResultType{Value: types.IntType{}}
	if !intRes.Equals(types.ResultType{Value: types.IntType{}}) {
		t.Error("two results of int are not equal")
	}
	if intRes.Equals(types.ResultType{Value: types.StringType{}}) {
		t.Error("results of different values are equal")
	}
	if intRes.Equals(types.IntType{}) {
		t.Error("a result equals its value")
	}
	if intRes.Equals(types.ResultType{}) || (types.ResultType{}).Equals(intRes) {
		t.Error("a result with a value equals one with none")
	}
	if !(types.ResultType{}).Equals(types.ResultType{}) {
		t.Error("two results with no value are not equal")
	}
}

func TestSuccessIsWhatAResultHolds(t *testing.T) {
	if got := types.Success(types.ResultType{Value: types.IntType{}}); !got.Equals(types.IntType{}) {
		t.Errorf("Success(int | error) = %v", got)
	}
	if got := types.Success(types.StringType{}); !got.Equals(types.StringType{}) {
		t.Errorf("a type that is not a result is its own success, got %v", got)
	}
	if got := types.Success(types.ResultType{}); !types.IsAny(got) {
		t.Errorf("a result with no value succeeds with %v, want a value of no known type", got)
	}
}

func TestAFuncTypeThatMayFailCallsToAResult(t *testing.T) {
	f := types.FuncType{Return: types.IntType{}, MayFail: true}
	if got, ok := f.Result().(types.ResultType); !ok || !got.Value.Equals(types.IntType{}) {
		t.Errorf("Result = %v", f.Result())
	}
	if got, ok := (types.FuncType{MayFail: true, NoValue: true}).Result().(types.ResultType); !ok || got.Value != nil {
		t.Errorf("a function of error alone gives %v", got)
	}
	if got := (types.FuncType{Return: types.IntType{}}).Result(); !got.Equals(types.IntType{}) {
		t.Errorf("a function that cannot fail gives %v", got)
	}
}

func TestFailFits(t *testing.T) {
	cannot := types.FuncType{Return: types.IntType{}}
	may := types.FuncType{Return: types.IntType{}, MayFail: true}
	written := types.FuncType{Return: types.IntType{}, NoResult: true}
	unknown := types.FuncType{}
	for name, tc := range map[string]struct {
		dst, src types.FuncType
		want     bool
	}{
		"cannot into may":     {may, cannot, true},
		"may into may":        {may, may, true},
		"may into cannot":     {written, may, false},
		"may into unwritten":  {unknown, may, true},
		"cannot into cannot":  {written, cannot, true},
		"may into typed int":  {cannot, may, false},
		"may into NoResult()": {types.FuncType{NoResult: true}, may, false},
	} {
		if got := types.FailFits(tc.dst, tc.src); got != tc.want {
			t.Errorf("%s: FailFits = %v, want %v", name, got, tc.want)
		}
	}
}

func TestSpellWritesAResultInTheDialectsWords(t *testing.T) {
	spell := func(w string) string {
		if w == "furball" {
			return "error"
		}
		return w
	}
	if got := types.Spell(types.ResultType{Value: types.IntType{}}, spell); got != "int | error" {
		t.Errorf("Spell = %q", got)
	}
	if got := types.Spell(types.ResultType{}, spell); got != "error" {
		t.Errorf("Spell = %q", got)
	}
	fn := types.FuncType{Params: []types.Type{types.IntType{}}, Return: types.IntType{}, MayFail: true}
	if got := types.Spell(fn, spell); !strings.HasSuffix(got, "| error") {
		t.Errorf("Spell of a function that may fail = %q", got)
	}
}
