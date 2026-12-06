package compiler

import (
	"fmt"
	"go/importer"
	"go/token"
	gotypes "go/types"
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
	switch obj.(type) {
	case *gotypes.Func:
		m.Kind = types.GoFuncMember
	case *gotypes.Const:
		m.Kind = types.GoConstMember
	case *gotypes.TypeName:
		m.Kind = types.GoTypeMember
	default:
		m.Kind = types.GoVarMember
	}
	return m, nil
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
// its source, the way a program that imports it from dir would see it: dir is
// where the module's go.mod is, so a package that has to be fetched is
// reachable once the directory is prepared. An empty dir reads the standard
// library from wherever the process is.
//
// imp, when not nil, stands in for the go/build based source importer. The
// importer keeps what it read, so a loader reads each package once.
func newTypesLoader(dir string, imp gotypes.ImporterFrom) func(importPath string) (*gotypes.Package, error) {
	if imp == nil {
		imp = importer.ForCompiler(token.NewFileSet(), "source", nil).(gotypes.ImporterFrom)
	}
	return func(importPath string) (*gotypes.Package, error) {
		pkg, err := imp.ImportFrom(importPath, dir, 0)
		if err != nil {
			return nil, fmt.Errorf("cannot read the types of %s: %w", importPath, err)
		}
		return pkg, nil
	}
}

// unavailable marks err as a package that could not be read, keeping the cause.
func unavailable(err error) error {
	return fmt.Errorf("%w: %w", types.ErrGoUnavailable, err)
}
