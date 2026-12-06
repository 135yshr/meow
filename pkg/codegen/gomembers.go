package codegen

import (
	"errors"
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/gopkg"
)

// goMember is a member written on a Go package, by the package's import path:
// two tags for one path, or one tag in two places, are the one lookup.
type goMember struct {
	path, member string
}

// SetGoPackages gives the generator a way to read the names a Go package
// exports, which is how a member written in the program's own spelling
// (time.rfc3339, json.html_escape) becomes the name Go knows (RFC3339,
// HTMLEscape). Without one, a member is spelled by rule alone, as it always was.
func (g *Generator) SetGoPackages(s gopkg.Source) {
	g.goSource = s
}

// resolveGoMembers reads each `nab go` package the program writes a lowercase
// member on, once, and settles the Go name of every such member.
//
// A name starting with a capital is Go's own spelling and is passed through
// without reading anything, and so is a package nothing selects a member from.
func (g *Generator) resolveGoMembers(prog *ast.Program) error {
	g.goMembers = nil
	if g.goSource == nil {
		return nil
	}
	imported := g.goImportPaths(prog)
	if len(imported) == 0 {
		return nil
	}
	names := make(map[string][]string) // import path -> exported names, once read
	unavailable := make(map[string]bool)
	for n := range ast.Preorder(prog) {
		m, ok := n.(*ast.MemberExpr)
		if !ok || isGoSpelled(m.Member) {
			continue
		}
		obj, ok := m.Object.(*ast.Ident)
		if !ok {
			continue
		}
		path, ok := imported[obj.Name]
		if !ok {
			continue
		}
		key := goMember{path, m.Member}
		if _, done := g.goMembers[key]; done {
			continue
		}
		if unavailable[path] {
			continue
		}
		exports, read := names[path]
		if !read {
			pkg, err := g.goSource.Package(path)
			if errors.Is(err, gopkg.ErrUnavailable) {
				// Nowhere to read the names from: the spelling rule decides.
				unavailable[path] = true
				continue
			}
			if err != nil {
				return err
			}
			exports = pkg.Exports
			names[path] = exports
		}
		pick, candidates := gopkg.Match(m.Member, exports)
		if pick == "" {
			return g.goMemberError(m, obj.Name, path, candidates)
		}
		if g.goMembers == nil {
			g.goMembers = make(map[goMember]string)
		}
		g.goMembers[key] = pick
	}
	return nil
}

// goMemberError says that a package has no member of the name written, in the
// voice of the program's dialect.
//
// With candidates, the name matched several that differ in case alone, and the
// message lists them so the program can write the one it means in Go's spelling.
func (g *Generator) goMemberError(m *ast.MemberExpr, written, path string, candidates []string) error {
	pos := m.Token.Pos
	var what string
	if len(candidates) > 0 {
		what = fmt.Sprintf("Go package %q has several names for %s.%s (%s); write the one you mean as Go spells it",
			path, written, m.Member, strings.Join(candidates, ", "))
	} else {
		what = fmt.Sprintf("Go package %q has no member for %s.%s", path, written, m.Member)
	}
	if g.dialect != nil && g.dialect != dialect.Meow {
		return fmt.Errorf("%s: error: %s", pos, what)
	}
	return fmt.Errorf("%s: Hiss! %s, nya~", pos, what)
}

// isGoSpelled reports whether a member is already written the way Go does: it
// starts with a capital.
func isGoSpelled(member string) bool {
	return member == "" || (member[0] >= 'A' && member[0] <= 'Z')
}

// goMemberName is the Go name of a member written on the `nab go` package
// called pkg: the one read from the package when there is one, and the spelling
// rule's otherwise.
func (g *Generator) goMemberName(pkg, member string) string {
	if name, ok := g.goMembers[goMember{g.goImports[pkg], member}]; ok && name != "" {
		return name
	}
	return goName(member)
}
