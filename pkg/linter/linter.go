// Package linter reads a Meow program and reports what is legal but probably
// not meant: a name declared and never used, a statement after a `bring`, a
// body with nothing in it, a binding that quietly takes a builtin's name, a
// `:=` that hides a name from an outer block.
//
// Nothing here refuses a program. `pkg/checker` decides what a program may
// say; this says what a reader of it would raise an eyebrow at, and `meow
// lint` prints the result. Each rule lives in its own file and implements
// [Rule].
package linter

import (
	"fmt"
	"sort"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// Severity represents the severity of a diagnostic.
type Severity int

const (
	Warning Severity = iota
	Error
)

func (s Severity) String() string {
	if s == Error {
		return "error"
	}
	return "warning"
}

// Diagnostic represents a single lint finding.
type Diagnostic struct {
	Pos      token.Position
	Severity Severity
	Rule     string
	Message  string
}

func (d Diagnostic) String() string {
	return fmt.Sprintf("%s: %s[%s]: %s", d.Pos, d.Severity, d.Rule, d.Message)
}

// Rule is the interface that all lint rules implement.
type Rule interface {
	Name() string
	Check(prog *ast.Program, report func(Diagnostic))
}

// Linter runs a set of rules on a program.
type Linter struct {
	rules []Rule
}

// New creates a Linter with all built-in rules.
func New() *Linter {
	return &Linter{
		rules: []Rule{
			&SnakeCaseRule{},
			&UnusedVarRule{},
			&UnreachableCodeRule{},
			&UnreachableArmRule{},
			&EmptyBlockRule{},
			&ShadowsBuiltinRule{},
			&NoReturnRule{},
		},
	}
}

// NewWithDialect creates a Linter for a program written in the given dialect,
// whose builtins it knows by the names that dialect gives them.
func NewWithDialect(d *dialect.Dialect) *Linter {
	l := New()
	// Whisker names are camelCase, which its checker already enforces, so the
	// snake_case rule has nothing to say there.
	if d != dialect.Meow {
		kept := l.rules[:0]
		for _, r := range l.rules {
			if _, snake := r.(*SnakeCaseRule); !snake {
				kept = append(kept, r)
			}
		}
		l.rules = kept
	}
	if d != dialect.Meow {
		for i, r := range l.rules {
			switch r.(type) {
			case *ShadowsBuiltinRule:
				l.rules[i] = &ShadowsBuiltinRule{Dialect: d}
			case *NoReturnRule:
				l.rules[i] = &NoReturnRule{Dialect: d}
			}
		}
	}
	// Only a dialect that binds with := can hide a name with one.
	if d.ShortBinding {
		l.rules = append(l.rules, &ShadowsOuterRule{})
	}
	return l
}

// Lint runs all rules and returns sorted diagnostics.
func (l *Linter) Lint(prog *ast.Program) []Diagnostic {
	if l == nil || prog == nil {
		return nil
	}
	var diags []Diagnostic
	report := func(d Diagnostic) {
		diags = append(diags, d)
	}
	for _, rule := range l.rules {
		rule.Check(prog, report)
	}
	sort.SliceStable(diags, func(i, j int) bool {
		a, b := diags[i], diags[j]
		if a.Pos.Line != b.Pos.Line {
			return a.Pos.Line < b.Pos.Line
		}
		if a.Pos.Column != b.Pos.Column {
			return a.Pos.Column < b.Pos.Column
		}
		return a.Rule < b.Rule
	})
	return diags
}
