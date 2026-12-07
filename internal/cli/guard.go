package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
)

func runGuardCommand(args []string) {
	os.Exit(runGuard(args, outOut, errOut))
}

// guardTarget is one file to compare.
type guardTarget struct {
	name string // as shown
	dir  string // where git runs
	spec string // the path git reads the old version by, relative to dir
	path string // the current file, which may no longer exist
}

// runGuard compares the declarations of each file with the ones it had at a git
// revision, and reports each that was loosened: a contract clause removed or
// changed, a pure function made effectful, a function with a contract removed,
// a Go import added. Those are what a person reviews; everything else is left
// to the checks. It answers the exit status: 1 when something was loosened or a
// file could not be compared.
func runGuard(args []string, stdout, stderr io.Writer) int {
	since := ""
	var patterns []string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-since":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, say("Hiss! -since needs a revision, nya~"))
				return 1
			}
			i++
			since = args[i]
		case strings.HasPrefix(args[i], "-since="):
			since = strings.TrimPrefix(args[i], "-since=")
		case strings.HasPrefix(args[i], "-"):
			sayf(stderr, "Hiss! Unknown flag for guard: %s, nya~\n", args[i])
			return 1
		default:
			patterns = append(patterns, args[i])
		}
	}
	if since == "" {
		fmt.Fprintln(stderr, say("Hiss! guard needs -since <rev>, the revision to compare with, nya~"))
		return 1
	}

	var targets []guardTarget
	if len(patterns) == 0 {
		top, err := gitOutput(".", "rev-parse", "--show-toplevel")
		if err != nil {
			sayf(stderr, "Hiss! guard needs a git repository: %v, nya~\n", err)
			return 1
		}
		top = strings.TrimSpace(top)
		if _, err = gitOutput(top, "rev-parse", "--verify", "--quiet", since+"^{commit}"); err != nil {
			sayf(stderr, "Hiss! %s is not a revision of this repository, nya~\n", since)
			return 1
		}
		changed, err := gitOutput(top, "diff", "--name-only", "--no-renames", since)
		if err != nil {
			sayf(stderr, "Hiss! git cannot compare with %s: %v, nya~\n", since, err)
			return 1
		}
		fresh, err := gitOutput(top, "ls-files", "--others", "--exclude-standard")
		if err != nil {
			sayf(stderr, "Hiss! git cannot list files: %v, nya~\n", err)
			return 1
		}
		seen := map[string]bool{}
		for _, name := range strings.Split(changed+fresh, "\n") {
			name = strings.TrimSpace(name)
			if name == "" || seen[name] || !strings.HasSuffix(name, d.Ext) {
				continue
			}
			seen[name] = true
			targets = append(targets, guardTarget{name: name, dir: top, spec: name, path: filepath.Join(top, filepath.FromSlash(name))})
		}
		slices.SortFunc(targets, func(a, b guardTarget) int { return strings.Compare(a.name, b.name) })
	} else {
		files, err := resolveLintPaths(patterns)
		if err != nil {
			report(stderr, err)
			return 1
		}
		if len(files) == 0 {
			fmt.Fprintln(stderr, say("Hiss! No .nyan files found, nya~"))
			return 1
		}
		for _, f := range files {
			checkSource(f)
			dir := filepath.Dir(f)
			if _, err := gitOutput(dir, "rev-parse", "--verify", "--quiet", since+"^{commit}"); err != nil {
				sayf(stderr, "Hiss! %s is not a revision of the repository of %s, nya~\n", since, f)
				return 1
			}
			targets = append(targets, guardTarget{name: f, dir: dir, spec: "./" + filepath.Base(f), path: f})
		}
	}

	status := 0
	for _, t := range targets {
		oldSrc, err := gitFileAt(t.dir, since, t.spec)
		if err != nil {
			sayf(stderr, "Hiss! cannot read %s at %s: %v, nya~\n", t.name, since, err)
			return 1
		}
		newSrc := ""
		if data, err := os.ReadFile(t.path); err == nil {
			newSrc = string(data)
		} else if !os.IsNotExist(err) {
			cannotRead(stderr, t.name, err)
			return 1
		}
		oldProg, perrs := parseFile(oldSrc, t.name)
		if len(perrs) > 0 {
			sayf(stderr, "Hiss! %s at %s does not parse, nya~\n", t.name, since)
			for _, e := range perrs {
				fmt.Fprintln(stderr, e)
			}
			status = 1
			continue
		}
		newProg, perrs := parseFile(newSrc, t.name)
		if len(perrs) > 0 {
			for _, e := range perrs {
				fmt.Fprintln(stderr, e)
			}
			status = 1
			continue
		}
		for _, line := range guardCompare(d, t.name, oldProg, newProg) {
			fmt.Fprintln(stdout, line)
			status = 1
		}
	}
	if status != 0 {
		sayf(stderr, "Hiss! guard found declarations that were loosened since %s, a person should review them, nya~\n", since)
		return 1
	}
	sayf(stdout, "No declarations loosened since %s, nya~\n", since)
	return 0
}

// gitOutput runs git in dir and answers its standard output.
func gitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(errb.String()); msg != "" {
			return "", fmt.Errorf("%s", msg)
		}
		return "", err
	}
	return out.String(), nil
}

// gitFileAt answers the contents of spec (a path relative to dir) at rev, or
// "" when the file did not exist then. Any other failure is an error: reading
// it as empty would hide every declaration the file had.
func gitFileAt(dir, rev, spec string) (string, error) {
	if _, err := gitOutput(dir, "cat-file", "-e", rev+":"+spec); err != nil {
		return "", nil
	}
	return gitOutput(dir, "show", rev+":"+spec)
}

// guardCompare lists, one line each, what the new program loosened of the old
// one's declarations; file is the name shown in front of each line. A contract
// clause is compared as source text, so a rewritten clause counts as loosened:
// whether it is weaker cannot be told, and the check fails closed.
func guardCompare(dl *dialect.Dialect, file string, oldProg, newProg *ast.Program) []string {
	var out []string
	req, ens, eff := dl.Term("beg"), dl.Term("vow"), dl.Term("pounce")
	oldFns, order := guardFuncs(oldProg)
	newFns, _ := guardFuncs(newProg)
	for _, name := range order {
		of := oldFns[name]
		nf, ok := newFns[name]
		if !ok {
			if len(of.Requires) > 0 || len(of.Ensures) > 0 {
				out = append(out, fmt.Sprintf("%s: %s: removed, it had a contract", file, name))
			}
			continue
		}
		for _, c := range lostClauses(dl, of.Requires, nf.Requires) {
			out = append(out, fmt.Sprintf("%s: %s: %s removed or changed: %s", file, name, req, c))
		}
		for _, c := range lostClauses(dl, of.Ensures, nf.Ensures) {
			out = append(out, fmt.Sprintf("%s: %s: %s removed or changed: %s", file, name, ens, c))
		}
		if !of.Effect && nf.Effect {
			out = append(out, fmt.Sprintf("%s: %s: was pure, now %s", file, name, eff))
		}
	}
	had := map[string]bool{}
	for _, p := range guardGoImports(oldProg) {
		had[p] = true
	}
	for _, p := range guardGoImports(newProg) {
		if !had[p] {
			out = append(out, fmt.Sprintf("%s: go import added: %q", file, p))
			had[p] = true
		}
	}
	return out
}

// lostClauses answers each old clause, as source text, that the new clauses do
// not have (counting repeats).
func lostClauses(dl *dialect.Dialect, old, now []ast.Expr) []string {
	left := map[string]int{}
	for _, e := range now {
		left[ast.ExprStringIn(e, dl)]++
	}
	var lost []string
	for _, e := range old {
		s := ast.ExprStringIn(e, dl)
		if left[s] > 0 {
			left[s]--
			continue
		}
		lost = append(lost, s)
	}
	return lost
}

// guardFuncs answers the functions of the program by name, and the names in the
// order written. There are no methods in the language (a function takes the
// value as its first parameter), so nothing is keyed by a type; a function
// declared inside another is named outer.inner.
func guardFuncs(p *ast.Program) (byName map[string]*ast.FuncStmt, order []string) {
	byName = map[string]*ast.FuncStmt{}
	collectFuncs(p.Stmts, "", byName, &order)
	return byName, order
}

func collectFuncs(stmts []ast.Stmt, prefix string, m map[string]*ast.FuncStmt, order *[]string) {
	for _, s := range stmts {
		fn, ok := s.(*ast.FuncStmt)
		if !ok {
			continue
		}
		name := prefix + fn.Name
		if _, dup := m[name]; !dup {
			*order = append(*order, name)
		}
		m[name] = fn
		collectFuncs(fn.Body, name+".", m, order)
	}
}

// guardGoImports answers the Go packages the program imports, in order.
func guardGoImports(p *ast.Program) []string {
	var paths []string
	for _, s := range p.Stmts {
		if f, ok := s.(*ast.FetchStmt); ok && f.Go {
			paths = append(paths, f.Path)
		}
	}
	return paths
}
