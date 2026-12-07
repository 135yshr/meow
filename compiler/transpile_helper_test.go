package compiler_test

import (
	"regexp"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

// here matches the source position codegen records before each statement.
// The position is not what a transpile test compares.
var here = regexp.MustCompile(`meow\.Here\("[^"]*"\)`)

// transpile compiles source of a dialect to Go, with the recorded source
// positions blanked out.
func transpile(t *testing.T, d *dialect.Dialect, source string) string {
	t.Helper()
	c := compiler.New(nil)
	c.SetDialect(d)
	out, err := c.CompileToGo(source, "prog")
	if err != nil {
		t.Fatalf("%s: %v", d.Name, err)
	}
	return here.ReplaceAllString(out, `meow.Here(_)`)
}
