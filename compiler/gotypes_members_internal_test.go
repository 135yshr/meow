package compiler

import (
	"slices"
	"testing"

	"github.com/135yshr/meow/pkg/gopkg"
	"github.com/135yshr/meow/pkg/types"
)

// stdType converts the type pkg.name declares, read from the real toolchain.
func stdType(t *testing.T, pkg, name string) types.GoType {
	t.Helper()
	p, err := newTypesLoader(gopkg.GoList(""))(pkg)
	if err != nil {
		t.Fatal(err)
	}
	obj := p.Scope().Lookup(name)
	if obj == nil {
		t.Fatalf("%s has no %s", pkg, name)
	}
	g, ok := convertGoType(obj.Type()).(types.GoType)
	if !ok {
		t.Fatalf("%s.%s maps to %T, want a GoType", pkg, name, convertGoType(obj.Type()))
	}
	return g
}

func TestGoTypesThatRefereToEachOtherAreResolvedOnDemand(t *testing.T) {
	resp := stdType(t, "net/http", "Response")
	f, ok := resp.Members.Lookup("Request")
	if !ok || f.Kind != types.GoFieldMember {
		t.Fatalf("Response.Request: %+v, %v", f, ok)
	}
	req, ok := f.Type.(types.GoType)
	if !ok || req.Name != "Request" {
		t.Fatalf("Response.Request has type %v", f.Type)
	}
	back, ok := req.Members.Lookup("Response")
	if !ok || back.Type.String() != "http.Response" {
		t.Errorf("Request.Response: %+v, %v", back, ok)
	}
	if sc, ok := resp.Members.Lookup("StatusCode"); !ok || !sc.Type.Equals(types.IntType{}) {
		t.Errorf("Response.StatusCode: %+v, %v", sc, ok)
	}
}

const memPromoted = `package p

type Base struct {
	ID     int
	hidden int
}

func (Base) Hello()  {}
func (Base) secret() {}

type Wrapper struct {
	Base
	Extra string
}

type Handle struct{ N int }

func (h *Handle) Close() {}
func (h Handle) Read()   {}

var W Wrapper
var H Handle
`

func memGoType(t *testing.T, src, name string) types.GoType {
	t.Helper()
	pkg := memPackage(t, "example.com/p", src)
	g, ok := convertGoType(pkg.Scope().Lookup(name).Type()).(types.GoType)
	if !ok {
		t.Fatalf("%s is not a GoType", name)
	}
	return g
}

func TestGoTypeMembersIncludeThePromotedAndNotTheUnexported(t *testing.T) {
	w := memGoType(t, memPromoted, "W")
	for _, name := range []string{"Extra", "Base", "ID", "Hello"} {
		if _, ok := w.Members.Lookup(name); !ok {
			t.Errorf("%s must be found on Wrapper", name)
		}
	}
	for _, name := range []string{"hidden", "secret", "Nope"} {
		if _, ok := w.Members.Lookup(name); ok {
			t.Errorf("%s must not be found on Wrapper", name)
		}
	}
	if id, _ := w.Members.Lookup("ID"); id.Kind != types.GoFieldMember || !id.Type.Equals(types.IntType{}) {
		t.Errorf("ID: %+v", id)
	}
	if h, _ := w.Members.Lookup("Hello"); h.Kind != types.GoMethodMember {
		t.Errorf("Hello: %+v", h)
	}
	want := []string{"Base", "Extra", "Hello", "ID"}
	if got := w.Members.Names(); !slices.Equal(got, want) {
		t.Errorf("Names = %v, want %v", got, want)
	}
}

func TestGoTypeValueSeesPointerReceiverMethods(t *testing.T) {
	// The runtime calls a method of the pointer on a value, so a value's type
	// has it too.
	h := memGoType(t, memPromoted, "H")
	for _, name := range []string{"Close", "Read", "N"} {
		if _, ok := h.Members.Lookup(name); !ok {
			t.Errorf("%s must be found", name)
		}
	}
}

func TestNamedBasicTypesAreIntCompatibleAndKeepTheirMethods(t *testing.T) {
	for _, tc := range []struct{ pkg, name, method string }{
		{"time", "Duration", "Minutes"},
		{"time", "Month", "String"},
		{"io/fs", "FileMode", "IsDir"},
	} {
		g := stdType(t, tc.pkg, tc.name)
		if !g.Equals(types.IntType{}) || !(types.IntType{}).Equals(g) {
			t.Errorf("%s must be int-compatible both ways", g)
		}
		if g.Repr == nil || !g.Repr.Equals(types.IntType{}) {
			t.Errorf("%s: Repr = %v", g, g.Repr)
		}
		if m, ok := g.Members.Lookup(tc.method); !ok || m.Kind != types.GoMethodMember {
			t.Errorf("%s.%s: %+v, %v", g, tc.method, m, ok)
		}
	}
	// os.FileMode is an alias of the same type.
	p, err := newTypesLoader(gopkg.GoList(""))("os")
	if err != nil {
		t.Fatal(err)
	}
	if got := convertGoType(p.Scope().Lookup("FileMode").Type()); got.String() != "fs.FileMode" {
		t.Errorf("os.FileMode maps to %s", got)
	}
}

func TestTimeIsStringCompatibleAndKeepsItsMethodsAndUint64IsUInt(t *testing.T) {
	tm := stdType(t, "time", "Time")
	if !tm.Equals(types.StringType{}) || !(types.StringType{}).Equals(tm) {
		t.Error("time.Time must be string-compatible both ways")
	}
	if _, ok := tm.Members.Lookup("Year"); !ok {
		t.Error("time.Time must have Year")
	}
	if got := mapped(t, "", "uint64"); !got.Equals(types.UIntType{}) {
		t.Errorf("uint64 maps to %s", got)
	}
	vals := stdType(t, "net/url", "Values")
	if !vals.Equals(types.MapType{Val: types.ListType{Elem: types.StringType{}}}) {
		t.Errorf("url.Values reads as %v", vals.Repr)
	}
	if _, ok := vals.Members.Lookup("Get"); !ok {
		t.Error("url.Values must have Get")
	}
}

// A uint64 field is typed as the runtime holds it: a value past MaxInt64 is an
// opaque value, so it cannot be called an Int (the rule a uint64 result has).
// A uint64 field is a UInt, as a uint64 result is (#278's UInt).
func TestAWideUnsignedFieldIsAUInt(t *testing.T) {
	stats := stdType(t, "runtime", "MemStats")
	alloc, ok := stats.Members.Lookup("Alloc")
	if !ok || !alloc.Type.Equals(types.UIntType{}) {
		t.Errorf("MemStats.Alloc (uint64): %+v, %v; want uint", alloc, ok)
	}
	numGC, ok := stats.Members.Lookup("NumGC")
	if !ok || !numGC.Type.Equals(types.IntType{}) {
		t.Errorf("MemStats.NumGC (uint32): %+v, %v; want int", numGC, ok)
	}
}
