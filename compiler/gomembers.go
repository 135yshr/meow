package compiler

import (
	"slices"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/gopkg"
)

// goImportPaths lists the Go packages a program imports with `nab go`, once
// each, in a settled order.
func goImportPaths(prog *ast.Program) []string {
	var paths []string
	for _, stmt := range prog.Stmts {
		if fs, ok := stmt.(*ast.FetchStmt); ok && fs.Go && !slices.Contains(paths, fs.Path) {
			paths = append(paths, fs.Path)
		}
	}
	slices.Sort(paths)
	return paths
}

// stdlibSource reads the packages of a program with no build directory of its
// own to read them from, as when the Go is only being shown. go list is run
// outside any module, which reaches the standard library; a package it cannot
// find that way leaves its members to the spelling rule rather than failing,
// since nothing is being built. It is nil for a program that imports no Go.
func (c *Compiler) stdlibSource(prog *ast.Program) gopkg.Source {
	paths := goImportPaths(prog)
	if len(paths) == 0 {
		return nil
	}
	return gopkg.Lenient(gopkg.NewSource(gopkg.GoList(""), paths...))
}
