package meowrt_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
)

// A pointer to a plain number or text is held as the pointer, not read: it is
// not a number, and a nil one is ().
func TestANilPointerToANumberIsUnit(t *testing.T) {
	var none *int
	got := meowrt.CallGo("none", func() *int { return none })
	if _, isUnit := got.(*meowrt.UnitValue); !isUnit {
		t.Fatalf("got %s %q", got.Type(), got.String())
	}
	msg := defectOf(t, func() meowrt.Value { return meowrt.CallMember(got, "deref") }).String()
	if !strings.Contains(msg, "deref") {
		t.Errorf("deref of nil should be a defect naming deref, got %q", msg)
	}
}

func TestAPointerToANumberIsHeldAndNotEqualToUnit(t *testing.T) {
	n := 3
	made := meowrt.CallGo("count", func() *int { return &n })
	if _, held := meowrt.AsOpaque(made); !held {
		t.Fatalf("not held: got %s %q", made.Type(), made.String())
	}
	if eq := meowrt.Equal(made, meowrt.NewUnit()); meowrt.Cond(eq) {
		t.Error("a pointer that is there equals ()")
	}
}

func TestDerefReadsThePointeeAgainEachTime(t *testing.T) {
	n := 3
	made := meowrt.CallGo("count", func() *int { return &n })
	if got := meowrt.CallMember(made, "deref"); got.Type() != "Int" || got.String() != "3" {
		t.Fatalf("first: got %s %q", got.Type(), got.String())
	}
	n = 9
	if got := meowrt.CallMember(made, "deref"); got.String() != "9" {
		t.Errorf("after the pointee changed: got %q", got.String())
	}
}

func TestDerefOfAPointerToEachPlainKind(t *testing.T) {
	u, f, s, b := uint64(5), 1.5, "nyan", true
	rows := []struct {
		name, typ, want string
		fn              any
	}{
		{"uint", "UInt", "5", func() *uint64 { return &u }},
		{"float", "Float", "1.5", func() *float64 { return &f }},
		{"string", "String", "nyan", func() *string { return &s }},
		{"bool", "Bool", "true", func() *bool { return &b }},
	}
	for _, r := range rows {
		made := meowrt.CallGo(r.name, r.fn)
		got := meowrt.CallMember(made, "deref")
		if got.Type() != r.typ || got.String() != r.want {
			t.Errorf("%s: got %s %q", r.name, got.Type(), got.String())
		}
	}
}

func TestAPointerToANumberShowsAsItsType(t *testing.T) {
	n := 3
	made := meowrt.CallGo("count", func() *int { return &n })
	if made.String() != "<*int>" {
		t.Errorf("String: got %q", made.String())
	}
}

func TestAPointerToANumberGoesIntoJSONAsItsValue(t *testing.T) {
	n := 3
	made := meowrt.CallGo("count", func() *int { return &n })
	got := meowrt.CallGo("marshal", func(v any) (string, error) {
		b, err := json.Marshal(v)
		return string(b), err
	}, made)
	if s := got.String(); !strings.Contains(s, "3") || strings.Contains(s, "<") {
		t.Errorf("got %q", s)
	}
}

// What a call is asked to take as a pointer is a pointer, a (), or the value
// itself, which is given a pointer of its own.
func TestAPointerParameterTakesAPointerNilOrTheValue(t *testing.T) {
	read := func(p *int) int {
		if p == nil {
			return -1
		}
		return *p
	}
	n := 7
	held := meowrt.CallGo("count", func() *int { return &n })
	for name, arg := range map[string]meowrt.Value{
		"pointer": held, "unit": meowrt.NewUnit(), "value": meowrt.NewInt(7),
	} {
		want := "7"
		if name == "unit" {
			want = "-1"
		}
		if got := meowrt.CallGo("read", read, arg); got.String() != want {
			t.Errorf("%s: got %q, want %q", name, got.String(), want)
		}
	}
}

type optional struct {
	Name *string
	Age  *int64
}

// A field that is a pointer is () when nil and a pointer when it is there,
// the same as a result.
func TestAPointerFieldIsUnitWhenNilAndAPointerWhenThere(t *testing.T) {
	name := "tama"
	made := meowrt.CallGo("make", func() optional { return optional{Name: &name} })
	got := meowrt.GetMember(made, "name")
	if got.String() != "<*string>" {
		t.Errorf("name: got %s %q", got.Type(), got.String())
	}
	if deref := meowrt.CallMember(got, "deref"); deref.String() != "tama" {
		t.Errorf("deref: got %q", deref.String())
	}
	age := meowrt.GetMember(made, "age")
	if _, isUnit := age.(*meowrt.UnitValue); !isUnit {
		t.Errorf("age: got %s %q", age.Type(), age.String())
	}
}
