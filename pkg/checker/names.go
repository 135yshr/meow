package checker

import (
	"strings"
	"unicode"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// checkWhiskerNames holds a Whisker program to the way it spells the names it
// declares: functions, bindings, parameters and fields are camelCase, with no
// underscore, and start with a lowercase letter; a member of a Go package, or
// of a value from Go, is written the same way (strings.toUpper), and codegen
// gives it the exported name Go has for it. The first letter alone tells the
// kind of a name: a capital is a type or a constructor.
//
// meow is not held to this: its names are snake_case.
func (c *Checker) checkWhiskerNames(prog *ast.Program) {
	if c.dialect == nil || !c.dialect.ShortBinding {
		return
	}
	for n := range ast.Preorder(prog) {
		switch n := n.(type) {
		case *ast.FuncStmt:
			c.checkFuncName(n)
			c.checkParamNames(n.Params)
		case *ast.LambdaExpr:
			c.checkParamNames(n.Params)
		case *ast.VarStmt:
			c.checkValueName(n.Token.Pos, n.Name, "binding")
		case *ast.BindPattern:
			c.checkValueName(n.Token.Pos, n.Name, "binding")
		case *ast.KittyStmt:
			if n.Prelude {
				continue
			}
			c.checkFieldNames(n.Token.Pos, n.Fields)
			for _, v := range n.Variants {
				c.checkFieldNames(v.Token.Pos, v.Fields)
			}
		case *ast.MemberExpr:
			c.checkMemberName(n.Token.Pos, n.Member)
		case *ast.UpdateExpr:
			for _, f := range n.Fields {
				c.checkValueName(f.Pos, f.Name, "field")
			}
		}
	}
}

// checkFuncName is checkValueName for a function, which may also be a test
// written with a prefix the dialect retired: it is told the name that is run.
func (c *Checker) checkFuncName(fn *ast.FuncStmt) {
	if renamed, ok := c.dialect.RenamedPrefix(fn.Name); ok {
		c.addError(fn.Token.Pos, "%s is not run as a test, and is not a name Whisker accepts: names are camelCase and a test is testXxx, so write %s", fn.Name, renamed)
		return
	}
	c.checkValueName(fn.Token.Pos, fn.Name, "function")
}

func (c *Checker) checkParamNames(params []ast.Param) {
	for _, p := range params {
		c.checkValueName(p.Pos, p.Name, "parameter")
	}
}

func (c *Checker) checkFieldNames(pos token.Position, fields []ast.KittyField) {
	for _, f := range fields {
		c.checkValueName(pos, f.Name, "field")
	}
}

// checkValueName refuses a name of a function, binding, parameter or field that
// is not camelCase.
func (c *Checker) checkValueName(pos token.Position, name, what string) {
	if want, ok := camelCaseName(name); !ok {
		c.addError(pos, "%s is not a name Whisker accepts for a %s: names are camelCase, with no underscore and a lowercase first letter, so write %s", name, what, want)
	}
}

// checkMemberName refuses a member written the way Go or meow spells it.
func (c *Checker) checkMemberName(pos token.Position, name string) {
	if want, ok := camelCaseName(name); !ok {
		c.addError(pos, "%s is not a member name Whisker accepts: members are written camelCase with a lowercase first letter (strings.toUpper for strings.ToUpper), so write %s", name, want)
	}
}

// lowerLeadingCapitals lowers the run of capitals a name starts with, so that
// an acronym is written as one word: RFC3339 is rfc3339, HTMLEscape is
// htmlEscape, URLFor is urlFor, ToUpper is toUpper. When the run is followed by
// a lowercase letter, the last capital begins the next word and stays.
func lowerLeadingCapitals(name string) string {
	r := []rune(name)
	n := 0
	for n < len(r) && unicode.IsUpper(r[n]) {
		n++
	}
	if n > 1 && n < len(r) && unicode.IsLower(r[n]) {
		n--
	}
	for i := range n {
		r[i] = unicode.ToLower(r[i])
	}
	return string(r)
}

// camelCaseName reports whether name is spelled the way Whisker spells a value:
// camelCase, no underscore, a lowercase first letter. When it is not, it also
// answers the spelling to write. The blank name `_` is fine.
func camelCaseName(name string) (want string, ok bool) {
	// A name beginning with two underscores is one the compiler made.
	if name == "" || name == "_" || strings.HasPrefix(name, "__") {
		return name, true
	}
	r := []rune(name)
	if !strings.Contains(name, "_") && !unicode.IsUpper(r[0]) {
		return name, true
	}
	want = name
	if name == strings.ToUpper(name) {
		want = strings.ToLower(name)
	}
	want = dialect.Camel(strings.TrimLeft(want, "_"))
	want = lowerLeadingCapitals(want)
	if want == "" || want == name {
		want = "a name that starts with a lowercase letter and has no underscore"
	}
	return want, false
}
