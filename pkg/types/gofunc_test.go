package types

import "testing"

func TestGoFuncOutcomeFoldsResults(t *testing.T) {
	s, i := StringType{}, IntType{}
	tests := []struct {
		name  string
		f     GoFunc
		outAt []int
		want  string
		fails bool
	}{
		{"none", GoFunc{}, nil, "unit", false},
		{"one", GoFunc{Results: []Type{i}}, nil, "int", false},
		{"several", GoFunc{Results: []Type{i, s}}, nil, "(int, string)", false},
		{"error alone", GoFunc{Fails: true}, nil, "unit", true},
		{"value and error", GoFunc{Results: []Type{i}, Fails: true}, nil, "int", true},
		{"two values and error", GoFunc{Results: []Type{i, s}, Fails: true}, nil, "(int, string)", true},
	}
	for _, tt := range tests {
		got, fails := tt.f.Outcome(tt.outAt...)
		if got.String() != tt.want || fails != tt.fails {
			t.Errorf("%s: got %s, fails %v; want %s, fails %v", tt.name, got, fails, tt.want, tt.fails)
		}
	}
}

func TestGoFuncOutcomePrependsOutParamsInTheOrderWritten(t *testing.T) {
	s, i, a := StringType{}, IntType{}, AnyType{}
	f := GoFunc{
		Params: []GoParam{
			{Type: s},
			{Type: i, Out: i},
			{Type: a, Out: a},
			{Type: s, Out: s},
		},
		Results: []Type{s},
		Fails:   true,
	}
	tests := []struct {
		outAt []int
		want  string
	}{
		{[]int{1}, "(int, string)"},
		{[]int{3, 1}, "(string, int, string)"},
		{[]int{2}, "(any, string)"},
	}
	for _, tt := range tests {
		got, fails := f.Outcome(tt.outAt...)
		if got.String() != tt.want || !fails {
			t.Errorf("out at %v: got %s, fails %v; want %s, fails", tt.outAt, got, fails, tt.want)
		}
	}
	// One out-value and nothing else is itself, not a tuple of one.
	g := GoFunc{Params: []GoParam{{Type: s, Out: s}}}
	if got, fails := g.Outcome(0); got.String() != "string" || fails {
		t.Errorf("one out-param alone: got %s, fails %v", got, fails)
	}
	h := GoFunc{Params: []GoParam{{Type: a, Out: a}}, Fails: true}
	if got, fails := h.Outcome(0); got.String() != "any" || !fails {
		t.Errorf("one out-param and an error: got %s, fails %v", got, fails)
	}
}

func TestGoFuncVariadicParamsRepeatTheLast(t *testing.T) {
	f := GoFunc{Params: []GoParam{{Type: StringType{}}, {Type: AnyType{}, Out: AnyType{}}}, Variadic: true}
	if p, ok := f.ParamAt(5); !ok || !IsAny(p.Type) || p.Out == nil {
		t.Errorf("position 5 is %v, %v", p, ok)
	}
	if lo, hi := f.Arity(); lo != 1 || hi != -1 {
		t.Errorf("arity %d..%d", lo, hi)
	}
	g := GoFunc{Params: []GoParam{{Type: StringType{}}, {Type: IntType{}}}}
	if _, ok := g.ParamAt(2); ok {
		t.Error("a fixed function has no third parameter")
	}
	if lo, hi := g.Arity(); lo != 2 || hi != 2 {
		t.Errorf("arity %d..%d", lo, hi)
	}
}
