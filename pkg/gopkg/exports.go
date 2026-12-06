// Package gopkg reads what a Go package exports, so that a name a program
// writes in its own spelling can be matched to the one Go knows.
//
// It is built in layers, each usable alone: Lister finds a package's files
// with `go list`, Exports reads the exported names out of those files with
// go/parser, and Source ties the two together with a cache. A later layer that
// needs types rather than names can start from the same Info.
package gopkg

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
)

// Info is what `go list` says about one package.
type Info struct {
	// ImportPath is the path a program imports the package by.
	ImportPath string
	// Name is the package clause's name.
	Name string
	// Dir is the directory holding the package's files.
	Dir string
	// GoFiles are the files that make up the package for this build, relative
	// to Dir: go list's GoFiles and CgoFiles. The directory is not globbed,
	// since a file for another platform, a test, or one behind a build
	// constraint is not part of the package (encoding/json holds v2_*.go files
	// that only some builds include).
	GoFiles []string
	// Export is the file holding the package's compiled export data, which go
	// list reports only when asked with -export. It is empty otherwise.
	Export string
	// Err is what go list said was wrong with the package, such as that it
	// cannot be found. It is empty for a package that was read.
	Err string
}

// Exports returns the exported top-level names of the package described by
// info, sorted: functions without a receiver, types, constants and variables,
// including those declared in a group. Methods and unexported names are left
// out.
func Exports(info Info) ([]string, error) {
	fset := token.NewFileSet()
	seen := make(map[string]bool)
	for _, f := range info.GoFiles {
		path := filepath.Join(info.Dir, f)
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("cannot read %s of package %s: %w", f, info.ImportPath, err)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() {
					seen[d.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							seen[s.Name.Name] = true
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								seen[n.Name] = true
							}
						}
					}
				}
			}
		}
	}
	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, nil
}
