package compiler

import (
	gotypes "go/types"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

// signature converts the function F declared by decl in a package of its own,
// with the outcome of a call that writes `_` at outAt.
func signature(t *testing.T, imports, decl string, outAt ...int) (f *types.GoFunc, value string, fails bool) {
	t.Helper()
	src := "package p\n" + imports + "\n" + decl + "\n"
	pkg := memPackage(t, "example.com/p", src)
	sig := pkg.Scope().Lookup("F").Type().(*gotypes.Signature)
	f = convertSignature(sig)
	if f == nil {
		return nil, "", false
	}
	v, fails := f.Outcome(outAt...)
	return f, v.String(), fails
}

func TestSignatureFoldsResults(t *testing.T) {
	tests := []struct {
		decl, want string
		fails      bool
	}{
		{"func F() {}", "unit", false},
		{"func F() int { return 0 }", "int", false},
		{"func F() (int, string) { return 0, \"\" }", "(int, string)", false},
		{"func F() error { return nil }", "unit", true},
		{"func F() (int, error) { return 0, nil }", "int", true},
		{"func F() (int, string, error) { return 0, \"\", nil }", "(int, string)", true},
		{"func F() []byte { return nil }", "string", false},
	}
	for _, tt := range tests {
		_, got, fails := signature(t, "", tt.decl)
		if got != tt.want || fails != tt.fails {
			t.Errorf("%s: got %s fails %v, want %s fails %v", tt.decl, got, fails, tt.want, tt.fails)
		}
	}
}

func TestSignatureDropsTheContextAndNotesVariadic(t *testing.T) {
	f, _, _ := signature(t, "import \"context\"\n", "func F(ctx context.Context, s string, rest ...int) {}")
	if len(f.Params) != 2 || !f.Variadic {
		t.Fatalf("got %+v", f)
	}
	if f.Params[0].Type.String() != "string" || f.Params[1].Type.String() != "int" {
		t.Errorf("params %v", f.Params)
	}
}

func TestSignatureOutParamsAreThePointerAndAnyParameters(t *testing.T) {
	f, got, fails := signature(t, "", "func F(s string, p *int, v any) (string, error) { return \"\", nil }", 1)
	if got != "(int, string)" || !fails {
		t.Errorf("got %s fails %v", got, fails)
	}
	if f.Params[0].Out != nil || f.Params[1].Out == nil || f.Params[2].Out == nil {
		t.Errorf("out targets: %+v", f.Params)
	}
	_, got, _ = signature(t, "", "func F(v any, p *string) {}", 1, 0)
	if got != "(string, any)" {
		t.Errorf("written order: got %s", got)
	}
}

func TestSignatureOfAGenericFunctionIsUnchecked(t *testing.T) {
	if f, _, _ := signature(t, "", "func F[T any](x T) T { return x }"); f != nil {
		t.Errorf("a generic function has no checked signature, got %+v", f)
	}
}

func TestGoPackagesMemberCarriesTheSignatureOfAFunction(t *testing.T) {
	m, err := memGoPackages(t).Member("example.com/p", "parse_url")
	if err != nil {
		t.Fatal(err)
	}
	if m.Kind != types.GoFuncMember || m.Func == nil {
		t.Fatalf("got %+v", m)
	}
}

// A uint, uint64 or uintptr is a UInt, as a parameter, a result, and an
// element of a collection; the narrower unsigned kinds stay Int.
func TestSignatureReadsAWideUnsignedAsUInt(t *testing.T) {
	for decl, want := range map[string]string{"uint64": "uint", "uint": "uint", "uintptr": "uint", "[]uint64": "list[uint]", "map[string]uint": "basket[uint]"} {
		f, got, _ := signature(t, "", "func F(n uint64) "+decl+" { return "+zero(decl)+" }")
		if got != want {
			t.Errorf("a result of %s is %s, want %s", decl, got, want)
		}
		if f.Params[0].Type.String() != "uint" {
			t.Errorf("a parameter of uint64 is %s, want uint", f.Params[0].Type)
		}
	}
	for _, decl := range []string{"uint8", "uint16", "uint32"} {
		if _, got, _ := signature(t, "", "func F() "+decl+" { return 0 }"); got != "int" {
			t.Errorf("a result of %s is %s, want int", decl, got)
		}
	}
	if _, got, _ := signature(t, "", "func F() uint8 { return 0 }"); got != "int" {
		t.Errorf("a uint8 always fits, got %s", got)
	}
}

func zero(decl string) string {
	if decl[0] == '[' || decl[0] == 'm' {
		return "nil"
	}
	return "0"
}
