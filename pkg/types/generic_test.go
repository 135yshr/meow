package types

import "testing"

func TestBindFromFunctionAndListTypes(t *testing.T) {
	a := TypeVar{Name: "A", ID: 1}
	b := TypeVar{Name: "B", ID: 2}
	vars := map[int]bool{1: true, 2: true}
	m := map[int]Type{}
	param := FuncType{Params: []Type{ListType{Elem: a}, FuncType{Params: []Type{a}, Return: b}}, Return: ListType{Elem: b}}
	Bind(param.Params[0], ListType{Elem: IntType{}}, vars, m)
	Bind(param.Params[1], FuncType{Params: []Type{IntType{}}, Return: StringType{}}, vars, m)
	if got := Instantiate(param.Return, []TypeVar{a, b}, m).String(); got != "list[string]" {
		t.Errorf("result = %s", got)
	}
}

func TestUnboundVariablesBecomeAny(t *testing.T) {
	a := TypeVar{Name: "A", ID: 1}
	got := Instantiate(SumType{Name: "__Option", Args: []Type{a}}, []TypeVar{a}, map[int]Type{})
	if got.String() != "Option[any]" {
		t.Errorf("got %s", got)
	}
}

func TestAnyArgumentBindsAny(t *testing.T) {
	a := TypeVar{Name: "A", ID: 1}
	m := map[int]Type{}
	Bind(ListType{Elem: a}, AnyType{}, map[int]bool{1: true}, m)
	if !IsAny(m[1]) {
		t.Errorf("A = %v, want any", m[1])
	}
}

func TestInstantiationsAreGradualOnArguments(t *testing.T) {
	opt := func(args ...Type) SumType { return SumType{Name: "__Option", Args: args} }
	if !opt(IntType{}).Equals(opt(AnyType{})) || !opt(IntType{}).Equals(opt()) {
		t.Error("Option[int] should fit Option[any] and the bare Option")
	}
	if opt(IntType{}).Equals(opt(StringType{})) {
		t.Error("Option[int] should not fit Option[string]")
	}
}

func TestEraseRemovesEveryVariable(t *testing.T) {
	a := TypeVar{Name: "A", ID: 1}
	ty := FuncType{Params: []Type{ListType{Elem: a}}, Return: SumType{Name: "__Option", Args: []Type{a}}}
	if HasVar(Erase(ty)) || !HasVar(ty) {
		t.Error("Erase should remove variables, and only from the copy")
	}
}

func TestTypeVarIsOpaque(t *testing.T) {
	a := TypeVar{Name: "A", ID: 1}
	b := TypeVar{Name: "A", ID: 2}
	same := TypeVar{Name: "A", ID: 1}
	if !a.Equals(same) || a.Equals(b) || a.Equals(IntType{}) || (IntType{}).Equals(a) {
		t.Error("a type variable equals only itself")
	}
}
