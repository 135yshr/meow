package checker

import (
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
)

// checkTestFunc holds a test function of a test file to its rules. A test
// function gives nothing back: it fails through an assertion (judge, expect,
// refuse) or a failure passed on with `?`, never through a value it returns, so
// a type written for its result, even unit, is refused. Left unwritten, a
// last value that is not used is found as for any function that gives nothing.
func (c *Checker) checkTestFunc(fn *ast.FuncStmt) {
	if !c.testFile || fn.ReturnType == nil {
		return
	}
	kind, ok := c.testFuncKind(fn.Name)
	if !ok {
		return
	}
	// The assertion is named the way the program's dialect spells it.
	judge := "judge"
	if c.dialect != nil {
		if name, ok := c.dialect.BuiltinName("judge"); ok {
			judge = name
		}
	}
	c.addError(fn.ReturnType.Pos(), "%s function %s returns nothing: state what it checks with %s", kind, fn.Name, judge)
}

// testFuncKind says what kind of test function name is, in the words the
// generator's own messages use, or false when it is not a test function.
func (c *Checker) testFuncKind(name string) (string, bool) {
	d := c.dialect
	if d == nil {
		d = dialect.Meow
	}
	p := d.Prefixes
	switch {
	case dialect.HasPrefix(name, p.Prop):
		return "property", true
	case dialect.HasPrefix(name, p.Fuzz):
		return "fuzz", true
	case dialect.HasPrefix(name, p.Test):
		return "test", true
	case dialect.HasPrefix(name, p.Output):
		return strings.TrimSuffix(p.Output, "_"), true
	}
	return "", false
}
