package interpreter

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/runtime/meowrt"
)

// importPackage deals with one import. A Go package in the table is bound to the
// name the program calls it by; anything else is refused, since the playground
// has no Go toolchain to fetch it with and no Meow package that needs a file or
// a socket.
func (interp *Interpreter) importPackage(s *ast.FetchStmt) {
	if s.Go && s.Version == "" {
		if members, ok := interp.goPackages[s.Path]; ok {
			if name := s.Name(); name != "" {
				if interp.goImports == nil {
					interp.goImports = make(map[string]map[string]reflect.Value)
				}
				interp.goImports[name] = members
			}
			return
		}
	}
	meowrt.Here(s.Pos().String())
	spec := s.Path
	if s.Version != "" {
		// The pin was written inside the string, so it belongs back inside
		// it — an import said back without it is a different import.
		spec += "@" + s.Version
	}
	msg := fmt.Sprintf("Hiss! %s is not supported in the playground, nya~", interp.importAsWritten(s, spec))
	if s.Go {
		msg += "\n" + interp.availablePackages() + "\n" + interp.cliHint()
	}
	panic(meowrt.Defect("%s", msg))
}

// availablePackages lists the Go packages a program here can reach.
func (interp *Interpreter) availablePackages() string {
	if len(interp.goPackages) == 0 {
		return "The playground can call no Go packages."
	}
	paths := make([]string, 0, len(interp.goPackages))
	for p := range interp.goPackages {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	return "The Go packages the playground can call: " + strings.Join(paths, ", ")
}

// cliHint says how to run the program with every Go package, in the program's
// own dialect.
func (interp *Interpreter) cliHint() string {
	d := interp.dialect
	if d == nil {
		d = dialect.Meow
	}
	return fmt.Sprintf("To use any Go package, run the program with the command line: %s run file%s", d.Name, d.Ext)
}

// goPackageOf answers the members of the Go package an expression names, if it
// names one: a bare name the program imported.
func (interp *Interpreter) goPackageOf(e ast.Expr) (map[string]reflect.Value, bool) {
	if len(interp.goImports) == 0 {
		return nil, false
	}
	id, ok := e.(*ast.Ident)
	if !ok {
		return nil, false
	}
	members, ok := interp.goImports[id.Name]
	return members, ok
}

// goPackageOfMember answers the members of the Go package a member expression
// is a member of, if it is one; a nil expression is not.
func (interp *Interpreter) goPackageOfMember(m *ast.MemberExpr) (map[string]reflect.Value, bool) {
	if m == nil {
		return nil, false
	}
	return interp.goPackageOf(m.Object)
}

// goMember finds the Go name a program means by member in a package, written
// as the program calls the package. Failing to find one is a defect.
func (interp *Interpreter) goMember(wrote string, members map[string]reflect.Value, member string) reflect.Value {
	v, problem := lookupGoMember(members, member)
	if problem != "" {
		panic(meowrt.Defect("Hiss! %s%s, nya~", wrote, problem))
	}
	return v
}

// lookupGoMember finds the exported name a program means by member: the name
// the way Go spells it from the way Meow writes it (to_upper is ToUpper) when
// that is a name, otherwise the one name that is the same but for case and
// underscores. It says what is wrong, ready to follow the package's name, when
// it cannot find one name.
func lookupGoMember(members map[string]reflect.Value, member string) (found reflect.Value, problem string) {
	if v, ok := members[goName(member)]; ok {
		return v, ""
	}
	flat := strings.ReplaceAll(member, "_", "")
	var names []string
	for name := range members {
		if strings.EqualFold(name, flat) {
			names = append(names, name)
		}
	}
	switch len(names) {
	case 0:
		return reflect.Value{}, " has no " + member
	case 1:
		return members[names[0]], ""
	}
	sort.Strings(names)
	return reflect.Value{}, "." + member + " could mean " + strings.Join(names, " or ")
}

// goName spells a name the way Go writes it: new_from_config becomes
// NewFromConfig. It is the spelling compiled programs use, kept the same here.
func goName(member string) string {
	if member == "" {
		return member
	}
	if r := rune(member[0]); r >= 'A' && r <= 'Z' {
		return member
	}
	var b strings.Builder
	up := true
	for _, r := range member {
		if r == '_' {
			up = true
			continue
		}
		if up {
			b.WriteString(strings.ToUpper(string(r)))
			up = false
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// goTypeMember says whether a member of a Go package's table is a type, which
// the table holds as its reflect.Type, and which type. Nothing else in a table
// is one: a function, a constant and a variable are held as themselves.
func goTypeMember(v reflect.Value) (reflect.Type, bool) {
	if !v.IsValid() || !v.CanInterface() {
		return nil, false
	}
	t, ok := v.Interface().(reflect.Type)
	return t, ok
}

// convertToGoType is a call that writes a Go type as a function, time.Duration(5):
// the value is converted to the type, as the compiled program converts it. The
// type is written as Go spells it, so that a Go type is written alike in both
// dialects and the lowercase spelling of a function is refused with what to
// write instead; the words are the checker's.
func convertToGoType(what string, t reflect.Type, args []meowrt.Value) meowrt.Value {
	if _, member, _ := strings.Cut(what, "."); member != t.Name() {
		shown := "..."
		if len(args) == 1 {
			shown = args[0].String()
			if _, isText := args[0].(*meowrt.String); isText {
				shown = strconv.Quote(shown)
			}
		}
		pkg, _, _ := strings.Cut(what, ".")
		panic(meowrt.Defect("Hiss! %s is a Go type; write %s.%s(%s) to convert to it, nya~", what, pkg, t.Name(), shown))
	}
	if len(args) != 1 {
		panic(meowrt.Defect("Hiss! %s converts one value but got %d, nya~", what, len(args)))
	}
	return meowrt.Convert(what, args[0], t)
}
