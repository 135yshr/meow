package codegen

import (
	"fmt"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
)

// tailMatchOf answers the match a return statement hands back when each of its
// arms returns on its own, or nil for any other return.
//
// A match a mutant replaces is not one: it is generated as the value the
// mutation schema chooses, so that the mutant is switched on. Its arms are then
// ordinary calls rather than jumps, which only the mutation build sees.
func (g *Generator) tailMatchOf(s *ast.ReturnStmt) *ast.MatchExpr {
	m, ok := s.Value.(*ast.MatchExpr)
	if !ok || !m.Tail || len(g.mutations[m]) > 0 {
		return nil
	}
	return m
}

// genTailMatch writes a match that a function returns as statements rather than
// as a function literal called where it stands. Each arm is the test of its
// pattern around the statements that return its value, so a call to the
// enclosing function that an arm ends in is a jump back to the top of its loop,
// as one at the end of an if is.
//
// The statements after the last arm are not reached: the checker makes the
// match cover its subject. They are there so that Go sees the block end in a
// terminating statement.
func (g *Generator) genTailMatch(m *ast.MatchExpr, typed bool) string {
	var b strings.Builder
	var subject string
	if typed {
		subject = g.boxValue(m.Subject)
	} else {
		subject = g.genExpr(m.Subject)
	}
	fmt.Fprintf(&b, "{\n\t__subject := %s\n\t_ = __subject\n", subject)
	for _, arm := range m.Arms {
		restore := g.enterNativeScope()
		code := g.genArmPattern("__subject", arm.Pattern, func() string {
			body := g.genBlockStmts(arm.Tail, func(st ast.Stmt) string {
				if typed {
					return g.genTypedStmt(st)
				}
				return g.genStmt(st)
			})
			if arm.Guard != nil {
				return fmt.Sprintf("if %s {\n%s}\n", g.condition(arm.Guard), body)
			}
			return body
		})
		restore()
		fmt.Fprintf(&b, "\t{\n%s\t}\n", code)
	}
	b.WriteString("\tmeow.NoArm()\n\tpanic(\"unreachable\")\n}")
	return b.String()
}

// condition is a boxed expression read as the Go bool a condition is: a defect
// at run time when it is not a bool.
func (g *Generator) condition(e ast.Expr) string {
	return fmt.Sprintf("meow.Cond(%s)", g.genExpr(e))
}
