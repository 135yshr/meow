package verify

import "testing"

// The reader takes z3's answer to get-value apart without a solver: numbers,
// bools, lists (with or without the sort on their constructors) and the
// elements of a tuple parameter, put back together.
func TestFormatModel(t *testing.T) {
	i64 := Param{Sort: "(_ BitVec 64)", Bits: 64, Signed: true}
	list := Param{Name: "xs", Sym: "xs", Sort: "List_bv64", Elem: &i64}
	x := i64
	x.Name, x.Sym = "x", "x"
	p0 := i64
	p0.Name, p0.Sym, p0.Path = "p", "p.0", []int{0}
	p10 := Param{Name: "p", Sym: "p.1.0", Sort: "Bool", Path: []int{1, 0}}
	p11 := i64
	p11.Name, p11.Sym, p11.Path = "p", "p.1.1", []int{1, 1}
	params := []Param{x, list, p0, p10, p11}

	cases := map[string]string{
		"((x #xffffffffffffffff)\n (xs (cons_List_bv64 #x0000000000000003 (cons_List_bv64 #x0000000000000000 nil_List_bv64)))\n (p.0 #x0000000000000001)\n (p.1.0 true)\n (p.1.1 #x0000000000000002))": "x = -1, xs = [3, 0], p = (1, (true, 2))",
		"((x #x0000000000000000) (xs (as nil_List_bv64 List_bv64)) (p.0 #x0000000000000000) (|p.1.0| false) (p.1.1 #x0000000000000000))":                                                               "x = 0, xs = [], p = (0, (false, 0))",
		"((x #x0000000000000005) (xs (cons_List_bv64 #x8000000000000000 (as nil_List_bv64 List_bv64))) (p.0 #x0000000000000000) (p.1.0 false) (p.1.1 #x0000000000000000))":                             "x = 5, xs = [-9223372036854775808], p = (0, (false, 0))",
	}
	for text, want := range cases {
		m := parseModel(text)
		for _, p := range params {
			if _, ok := m[p.Sym]; !ok {
				t.Errorf("%s is not in the model read from %q", p.Sym, text)
			}
		}
		if got := formatModel(params, m); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
