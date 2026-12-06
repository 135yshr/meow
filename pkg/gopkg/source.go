package gopkg

import (
	"fmt"
	"sync"
)

// Package is a package as read: what go list said about it, and the names it
// exports.
type Package struct {
	Info
	// Exports are the exported top-level names, sorted.
	Exports []string
}

// Source gives the packages a program imports. It is an interface so that a
// compiler test can hand over names without a toolchain.
type Source interface {
	// Package reads the package imported as importPath. An error says why it
	// could not be read, with the import path in it.
	Package(importPath string) (Package, error)
}

// NewSource returns a Source that asks lister, and reads each package once.
//
// The first read lists every path in imports in a single call, since go list
// is slow to start and a program's imports are known up front. A package asked
// for that was not among them is listed on its own. Failures are remembered
// too, so a package that cannot be read is not asked for again.
func NewSource(lister Lister, imports ...string) Source {
	return &listSource{lister: lister, imports: imports, cache: make(map[string]result)}
}

type result struct {
	pkg Package
	err error
}

type listSource struct {
	lister  Lister
	imports []string

	mu     sync.Mutex
	loaded bool
	cache  map[string]result
}

func (s *listSource) Package(importPath string) (Package, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.cache[importPath]; ok {
		return r.pkg, r.err
	}
	paths := []string{importPath}
	if !s.loaded {
		s.loaded = true
		paths = append([]string(nil), s.imports...)
		if !contains(paths, importPath) {
			paths = append(paths, importPath)
		}
	}
	infos, err := Load(s.lister, paths...)
	if err != nil {
		for _, p := range paths {
			s.cache[p] = result{err: err}
		}
		return Package{}, err
	}
	for _, p := range paths {
		s.cache[p] = read(p, infos)
	}
	r := s.cache[importPath]
	return r.pkg, r.err
}

// read turns what go list said about path into a Package.
func read(path string, infos map[string]Info) result {
	info, ok := infos[path]
	if !ok {
		return result{err: fmt.Errorf("cannot read package %s: go list did not report it", path)}
	}
	if info.Err != "" {
		return result{err: fmt.Errorf("cannot read package %s: %s", path, info.Err)}
	}
	names, err := Exports(info)
	if err != nil {
		return result{err: err}
	}
	return result{pkg: Package{Info: info, Exports: names}}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
