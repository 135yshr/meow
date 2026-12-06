package compiler

import (
	"errors"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	gotypes "go/types"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/gopkg"
	"github.com/135yshr/meow/pkg/types"
)

// memPackage type-checks src as the package at path, with no files on disk.
func memPackage(t *testing.T, path, src string) *gotypes.Package {
	t.Helper()
	fset := token.NewFileSet()
	var f *ast.File
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	cfg := gotypes.Config{Importer: importer.Default()}
	pkg, err := cfg.Check(path, fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

// memSource answers with the exported names of in-memory packages.
type memSource map[string]*gotypes.Package

func (m memSource) Package(path string) (gopkg.Package, error) {
	p, ok := m[path]
	if !ok {
		return gopkg.Package{}, errors.New("no such package " + path)
	}
	var names []string
	for _, n := range p.Scope().Names() {
		if token.IsExported(n) {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	return gopkg.Package{Info: gopkg.Info{ImportPath: path}, Exports: names}, nil
}

func (m memSource) load(path string) (*gotypes.Package, error) {
	if p, ok := m[path]; ok {
		return p, nil
	}
	return nil, errors.New("no such package " + path)
}

const memGo = `package p

func ParseURL(s string) string { return s }
var Pi = 3.14
const MaxSize = 10
type Client struct{ Name string }
func FOO() {}
func FoO() {}
`

func memGoPackages(t *testing.T) types.GoPackages {
	t.Helper()
	m := memSource{"example.com/p": memPackage(t, "example.com/p", memGo)}
	return newGoPackages(m, m.load)
}

func TestGoPackagesMemberMatchesByKindAndSpelling(t *testing.T) {
	gp := memGoPackages(t)
	for _, tc := range []struct {
		written string
		name    string
		kind    types.GoMemberKind
	}{
		{"parse_url", "ParseURL", types.GoFuncMember}, // underscores dropped, case differs
		{"parseurl", "ParseURL", types.GoFuncMember},
		{"ParseURL", "ParseURL", types.GoFuncMember}, // Go's own spelling
		{"pi", "Pi", types.GoVarMember},
		{"max_size", "MaxSize", types.GoConstMember},
		{"client", "Client", types.GoTypeMember},
	} {
		m, err := gp.Member("example.com/p", tc.written)
		if err != nil {
			t.Errorf("%s: %v", tc.written, err)
			continue
		}
		if m.Name != tc.name || m.Kind != tc.kind || m.Path != "example.com/p" {
			t.Errorf("%s: got %+v, want %s of kind %d", tc.written, m, tc.name, tc.kind)
		}
	}
}

func TestGoPackagesMemberPrefersTheExactName(t *testing.T) {
	// FOO and FoO differ in case alone, but written as FOO it is the exact one.
	m, err := memGoPackages(t).Member("example.com/p", "FOO")
	if err != nil || m.Name != "FOO" {
		t.Errorf("got %+v, %v; want FOO", m, err)
	}
}

func TestGoPackagesMemberSeveralCandidates(t *testing.T) {
	_, err := memGoPackages(t).Member("example.com/p", "foo")
	var me *types.GoMemberError
	if !errors.As(err, &me) {
		t.Fatalf("got %v, want a *GoMemberError", err)
	}
	if !slices.Equal(me.Candidates, []string{"FOO", "FoO"}) {
		t.Errorf("candidates %v, want FOO and FoO", me.Candidates)
	}
}

func TestTypesLoaderReadsStandardLibraryTypes(t *testing.T) {
	load := newTypesLoader("", nil)

	strs, err := load("strings")
	if err != nil {
		t.Fatal(err)
	}
	fn, ok := strs.Scope().Lookup("ToUpper").(*gotypes.Func)
	if !ok {
		t.Fatalf("strings.ToUpper is %T, want a func", strs.Scope().Lookup("ToUpper"))
	}
	if got := fn.Type().String(); got != "func(s string) string" {
		t.Errorf("strings.ToUpper has type %s", got)
	}

	u, err := load("net/url")
	if err != nil {
		t.Fatal(err)
	}
	tn, ok := u.Scope().Lookup("URL").(*gotypes.TypeName)
	if !ok {
		t.Fatalf("url.URL is %T, want a type name", u.Scope().Lookup("URL"))
	}
	if _, ok := tn.Type().Underlying().(*gotypes.Struct); !ok {
		t.Errorf("url.URL is %s, want a struct", tn.Type().Underlying())
	}
	obj, _, _ := gotypes.LookupFieldOrMethod(gotypes.NewPointer(tn.Type()), true, u, "Hostname")
	m, ok := obj.(*gotypes.Func)
	if !ok {
		t.Fatalf("(*url.URL).Hostname is %v, want a method", obj)
	}
	if got := m.Type().(*gotypes.Signature).Results().At(0).Type().String(); got != "string" {
		t.Errorf("Hostname returns %s, want string", got)
	}
}

// countingImporter counts the packages asked of the importer under it.
type countingImporter struct {
	gotypes.ImporterFrom
	calls map[string]int
}

func (c *countingImporter) ImportFrom(path, dir string, mode gotypes.ImportMode) (*gotypes.Package, error) {
	c.calls[path]++
	return c.ImporterFrom.ImportFrom(path, dir, mode)
}

// started Green: the cache was built with GoPackages itself.
func TestGoPackagesReadsAPackageOnce(t *testing.T) {
	imp := &countingImporter{
		ImporterFrom: importer.ForCompiler(token.NewFileSet(), "source", nil).(gotypes.ImporterFrom),
		calls:        map[string]int{},
	}
	src := gopkg.NewSource(gopkg.GoList(""), "strings")
	gp := newGoPackages(src, newTypesLoader("", imp))
	for _, member := range []string{"to_upper", "to_lower", "ToUpper", "contains"} {
		if _, err := gp.Member("strings", member); err != nil {
			t.Fatal(err)
		}
	}
	if imp.calls["strings"] != 1 {
		t.Errorf("strings was loaded %d times, want once", imp.calls["strings"])
	}
}

// started Green: a package that cannot be read is Dynamic from the start.
func TestGoPackagesUnreadablePackageIsUnavailable(t *testing.T) {
	// Nothing to list: the names cannot be read.
	gp := newGoPackages(gopkg.NewSource(gopkg.GoList(""), "example.invalid/nope"), newTypesLoader("", nil))
	if _, err := gp.Member("example.invalid/nope", "thing"); !errors.Is(err, types.ErrGoUnavailable) {
		t.Errorf("unlisted package: got %v, want ErrGoUnavailable", err)
	}
	// Names are there, types are not.
	m := memSource{"example.com/p": memPackage(t, "example.com/p", memGo)}
	failing := func(string) (*gotypes.Package, error) { return nil, errors.New("offline") }
	if _, err := newGoPackages(m, failing).Member("example.com/p", "pi"); !errors.Is(err, types.ErrGoUnavailable) {
		t.Errorf("types failing to load: got %v, want ErrGoUnavailable", err)
	}
}

// started Green: the standard library needs no go.mod, so it reads from where
// no module is.
func TestGoPackagesStandardLibraryNeedsNoModule(t *testing.T) {
	t.Chdir(t.TempDir())
	gp := newGoPackages(gopkg.NewSource(gopkg.GoList(""), "net/url"), newTypesLoader("", nil))
	m, err := gp.Member("net/url", "parse")
	if err != nil || m.Name != "Parse" || m.Kind != types.GoFuncMember {
		t.Errorf("got %+v, %v; want func Parse", m, err)
	}
}

// started Green: with the checker given the packages, a program importing one
// that cannot be fetched still ends in the build's own error.
func TestUnfetchablePackageEndsInTheBuildError(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOFLAGS", "-mod=mod")
	c := New(nil)
	path := writeProgram(t, "p.nyan", "nab go \"example.invalid/nope\"\n\nnya(nope.thing())\n")
	err := c.Build(path, filepath.Join(t.TempDir(), "p"))
	if err == nil || !strings.Contains(err.Error(), "go mod tidy failed") {
		t.Errorf("got %v, want the go mod tidy error", err)
	}
}

func TestGoPackagesMemberNone(t *testing.T) {
	_, err := memGoPackages(t).Member("example.com/p", "nope")
	var me *types.GoMemberError
	if !errors.As(err, &me) {
		t.Fatalf("got %v, want a *GoMemberError", err)
	}
	if len(me.Candidates) != 0 || me.Written != "nope" || me.Path != "example.com/p" {
		t.Errorf("got %+v, want no candidates for nope", me)
	}
}
