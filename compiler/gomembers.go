package compiler

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/gopkg"
	"github.com/135yshr/meow/pkg/types"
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

// buildSite is the directory a program is built in. It exists before the Go is
// made, because the names a Go package exports are read from it: a package that
// has to be fetched is only reachable once the directory is a module.
type buildSite struct {
	dir string
	// prepared is set once go.mod is written and the pins are fetched, so that
	// finishing the directory does not do it twice.
	prepared bool
}

// newBuildSite makes a temporary build directory.
func newBuildSite(pattern string) (*buildSite, error) {
	dir, err := os.MkdirTemp("", pattern)
	if err != nil {
		return nil, fmt.Errorf("Hiss! Cannot create temp dir, nya~: %w", err)
	}
	return &buildSite{dir: dir}, nil
}

// goEnv gives the generator a way to read the names of the Go packages the
// program imports. It is nil for a program that imports none, which keeps the
// flow it always had.
//
// With a build site, the directory is made a module first, with the program's
// pins fetched and its imports in a stub main.go, so that go list can reach
// whatever the program imports. Without one — the Go is only being shown — the
// standard library is read with go list outside any module, and a package that
// cannot be found that way leaves its members to the spelling rule rather than
// failing, since nothing is being built.
func (c *Compiler) goEnv(prog *ast.Program, site *buildSite) (goEnv, error) {
	paths := goImportPaths(prog)
	if len(paths) == 0 {
		return goEnv{}, nil
	}
	var src gopkg.Source
	dir := ""
	switch {
	case site == nil:
		src = gopkg.Lenient(gopkg.NewSource(gopkg.GoList(""), paths...))
	default:
		if err := c.prepareBuildDir(site.dir, paths); err != nil {
			return goEnv{}, err
		}
		site.prepared = true
		dir = site.dir
		if c.newGoSource != nil {
			src = c.newGoSource(dir)
		} else {
			src = gopkg.NewSource(gopkg.GoList(dir), paths...)
		}
	}
	// The types are read when a member is asked for, from the same directory.
	return goEnv{src: src, pkgs: newGoPackages(src, newTypesLoader(gopkg.GoList(dir)))}, nil
}

// goEnv is what a program's Go imports are read through: the names for the
// generator and the same packages for the checker. Both are nil for a program
// that imports no Go.
type goEnv struct {
	src  gopkg.Source
	pkgs types.GoPackages
}

// prepareBuildDir makes dir a module that imports paths: go.mod, the pinned
// versions, a main.go that only imports them, and a go mod tidy to resolve
// them. The real main.go replaces the stub later.
func (c *Compiler) prepareBuildDir(dir string, paths []string) error {
	if err := c.writeGoMod(dir); err != nil {
		return err
	}
	if err := c.fetchGoPins(dir); err != nil {
		return err
	}
	var stub strings.Builder
	stub.WriteString("package main\n\n")
	for _, p := range paths {
		fmt.Fprintf(&stub, "import _ %q\n", p)
	}
	stub.WriteString("\nfunc main() {}\n")
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(stub.String()), 0o644); err != nil {
		return fmt.Errorf("Hiss! Cannot write main.go, nya~: %w", err)
	}
	return c.tidy(dir)
}

// writeGoMod writes the build module's go.mod.
func (c *Compiler) writeGoMod(dir string) error {
	modRoot := c.findModuleRoot()
	modContent, err := buildModContent(goVersionFor(modRoot), modRoot)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(modContent), 0o644); err != nil {
		return fmt.Errorf("Hiss! Cannot write go.mod, nya~: %w", err)
	}
	return nil
}

// tidy runs go mod tidy in dir, which also writes go.sum.
func (c *Compiler) tidy(dir string) error {
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Hiss! go mod tidy failed, nya~: %w", err)
	}
	return nil
}

// buildFile is a file of the generated program.
type buildFile struct {
	name, text string
}

// finishBuildDir writes the generated files into the site and leaves it ready
// for go build: the module is set up here unless reading the Go names already
// did it, and go mod tidy runs over the real imports either way.
func (c *Compiler) finishBuildDir(site *buildSite, files ...buildFile) error {
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(site.dir, f.name), []byte(f.text), 0o644); err != nil {
			return fmt.Errorf("Hiss! Cannot write %s, nya~: %w", f.name, err)
		}
	}
	if err := c.writeDialectWords(site.dir); err != nil {
		return err
	}
	if !site.prepared {
		if err := c.writeGoMod(site.dir); err != nil {
			return err
		}
		if err := c.fetchGoPins(site.dir); err != nil {
			return err
		}
	}
	return c.tidy(site.dir)
}
