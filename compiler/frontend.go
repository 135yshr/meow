package compiler

import (
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/types"
	"github.com/135yshr/meow/pkg/whisker"
)

// SetDialect chooses the surface language the compiler reads. A compiler that
// is never told reads meow.
func (c *Compiler) SetDialect(d *dialect.Dialect) {
	c.dialect = d
}

// Dialect answers the surface language the compiler reads.
func (c *Compiler) Dialect() *dialect.Dialect {
	if c.dialect == nil {
		return dialect.Meow
	}
	return c.dialect
}

// lexer reads source as the compiler's dialect.
func (c *Compiler) lexer(source, filename string) *lexer.Lexer {
	return lexer.NewWithDialect(source, filename, c.Dialect())
}

// parse reads one file of the compiler's dialect into the shared AST. Every
// syntax error is reported, one to a line.
func (c *Compiler) parse(source, filename string) (*ast.Program, error) {
	c.logger.Debug("lexing", "file", filename)
	l := c.lexer(source, filename)

	c.logger.Debug("parsing", "file", filename)
	var prog *ast.Program
	var errs []*parser.ParseError
	if c.Dialect() == dialect.Whisker {
		prog, errs = whisker.New(l.Tokens()).Parse()
	} else {
		prog, errs = parser.New(l.Tokens()).Parse()
	}
	if len(errs) > 0 {
		var msgs []string
		for _, e := range errs {
			msgs = append(msgs, e.Error())
		}
		return nil, fmt.Errorf("%s", strings.Join(msgs, "\n"))
	}
	return prog, nil
}

// newChecker makes a checker for the compiler's dialect, reading the Go
// packages the program imports through gp (nil for none).
func (c *Compiler) newChecker(gp types.GoPackages, opts ...checker.Option) *checker.Checker {
	ch := checker.NewWithDialect(c.Dialect(), append([]checker.Option{checker.WithGoPackages(gp)}, opts...)...)
	if c.onCheck != nil {
		c.onCheck(ch)
	}
	return ch
}

// check type-checks prog, after the Go packages it imports are ready to be
// read: the pins are recorded, and with a build site the directory is made a
// module with them fetched, so the checker can ask about a package that had to
// be downloaded. The generator reads the names through the returned goEnv.
//
// A package that cannot be read is no error here; the checker leaves what comes
// from it undetermined and the build reports why.
func (c *Compiler) check(prog *ast.Program, site *buildSite, opts ...checker.Option) (*checker.TypeInfo, goEnv, error) {
	if err := c.recordGoPins(prog); err != nil {
		return nil, goEnv{}, err
	}
	env, err := c.goEnv(prog, site)
	if err != nil {
		return nil, goEnv{}, err
	}
	c.logger.Debug("type checking")
	typeInfo, typeErrs := c.newChecker(env.pkgs, opts...).Check(prog)
	if len(typeErrs) > 0 {
		var msgs []string
		for _, e := range typeErrs {
			msgs = append(msgs, e.Error())
		}
		return nil, goEnv{}, fmt.Errorf("%s", strings.Join(msgs, "\n"))
	}
	return typeInfo, env, nil
}
