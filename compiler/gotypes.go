package compiler

import (
	"fmt"
	"go/constant"
	"go/importer"
	"go/token"
	gotypes "go/types"
	"io"
	"os"
	"sync"

	"github.com/135yshr/meow/pkg/gopkg"
	"github.com/135yshr/meow/pkg/types"
)

// goPackages is the types.GoPackages the compiler hands the checker. The names
// a package exports, and the matching of a written name against them, come
// from a gopkg.Source, the same one the generator reads, so a package is listed
// once for both. The types come from load, and are read once per package.
type goPackages struct {
	src  gopkg.Source
	load func(importPath string) (*gotypes.Package, error)

	mu    sync.Mutex
	cache map[string]typesResult
}

type typesResult struct {
	pkg *gotypes.Package
	err error
}

// newGoPackages makes the GoPackages that reads names from src and types from
// load. Nothing is read until a member is asked for.
func newGoPackages(src gopkg.Source, load func(importPath string) (*gotypes.Package, error)) types.GoPackages {
	return &goPackages{src: src, load: load, cache: make(map[string]typesResult)}
}

// Member implements types.GoPackages.
func (g *goPackages) Member(path, written string) (types.GoMember, error) {
	pkg, err := g.src.Package(path)
	if err != nil {
		return types.GoMember{}, unavailable(err)
	}
	pick, candidates := gopkg.Match(written, pkg.Exports)
	if pick == "" {
		return types.GoMember{}, &types.GoMemberError{Path: path, Written: written, Candidates: candidates}
	}
	tp, err := g.types(path)
	if err != nil {
		return types.GoMember{}, unavailable(err)
	}
	obj := tp.Scope().Lookup(pick)
	if obj == nil {
		return types.GoMember{}, unavailable(fmt.Errorf("package %s has no %s in its types", path, pick))
	}
	m := types.GoMember{Path: path, Name: pick}
	switch obj := obj.(type) {
	case *gotypes.Func:
		m.Kind = types.GoFuncMember
		m.Func = convertSignature(obj.Type().(*gotypes.Signature))
	case *gotypes.Const:
		m.Kind = types.GoConstMember
		m.Type = convertGoType(obj.Type())
		if untypedUIntConst(obj) {
			m.Type = types.UIntType{}
		}
	case *gotypes.TypeName:
		m.Kind = types.GoTypeMember
		m.Type = convertGoType(obj.Type())
	default:
		m.Kind = types.GoVarMember
		m.Type = convertGoType(obj.Type())
	}
	return m, nil
}

// untypedUIntConst says whether c is an untyped integer constant too big for
// an Int but still a UInt: past the largest int64, up to the largest uint64.
// A typed constant keeps the type Go gave it, and one past uint64 is left an
// Int, which the build then refuses in meow's words.
func untypedUIntConst(c *gotypes.Const) bool {
	b, ok := c.Type().(*gotypes.Basic)
	if !ok || b.Kind() != gotypes.UntypedInt {
		return false
	}
	v := constant.ToInt(c.Val())
	if _, exact := constant.Int64Val(v); exact {
		return false
	}
	_, exact := constant.Uint64Val(v)
	return exact
}

// types reads the package's types once, failures included.
func (g *goPackages) types(path string) (*gotypes.Package, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if r, ok := g.cache[path]; ok {
		return r.pkg, r.err
	}
	pkg, err := g.load(path)
	g.cache[path] = typesResult{pkg, err}
	return pkg, err
}

// newTypesLoader returns a function that reads the types of a package from
// the export data go list builds for it, the way a program that imports it
// from the lister's directory would see it. That directory is the prepared
// build module, so a package that had to be fetched is reachable; an empty one
// reads the standard library from wherever the process is.
//
// Export data is read rather than source because go/build, which the source
// importer uses, runs go list in the process's own directory: with a package to
// fetch that would write the compiler's own go.mod.
//
// One go list names the package and everything it needs; the importer keeps
// what it read, so a loader reads each package once.
func newTypesLoader(lister gopkg.Lister) func(importPath string) (*gotypes.Package, error) {
	l := &exportLoader{lister: lister, files: make(map[string]string)}
	l.imp = importer.ForCompiler(token.NewFileSet(), "gc", l.open)
	return l.load
}

type exportLoader struct {
	lister gopkg.Lister
	imp    gotypes.Importer

	mu sync.Mutex
	// files are the export files go list has named, by import path.
	files map[string]string
}

func (l *exportLoader) load(path string) (*gotypes.Package, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, listed := l.files[path]; !listed {
		infos, err := gopkg.Load(l.lister, "-deps", "-export", path)
		if err != nil {
			return nil, err
		}
		for p, info := range infos {
			if info.Export != "" {
				l.files[p] = info.Export
			}
		}
		info, ok := infos[path]
		// unsafe has no export file: the importer knows it without one.
		if !ok || info.Err != "" || (info.Export == "" && path != "unsafe") {
			return nil, fmt.Errorf("cannot read the types of %s: %s", path, info.Err)
		}
	}
	pkg, err := l.imp.Import(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read the types of %s: %w", path, err)
	}
	return pkg, nil
}

// open is the importer's lookup: the export file of a package go list named.
func (l *exportLoader) open(path string) (io.ReadCloser, error) {
	file, ok := l.files[path]
	if !ok {
		return nil, fmt.Errorf("no export data for %s", path)
	}
	return os.Open(file)
}

// unavailable marks err as a package that could not be read, keeping the cause.
func unavailable(err error) error {
	return fmt.Errorf("%w: %w", types.ErrGoUnavailable, err)
}
