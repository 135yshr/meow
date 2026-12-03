package ast

import (
	"strconv"
	"strings"

	"github.com/135yshr/meow/pkg/token"
)

// ExprString writes an expression back as source, in one fixed spelling that
// belongs to no dialect: the same condition gives the same text whether it was
// read from meow or from Whisker. It is what a contract violation quotes, and
// every backend builds that quotation from this one function, so that they
// cannot disagree about it.
//
// Parentheses are put back where precedence needs them. A construct it does not
// write out (a lambda, a match, a map) is shown as `…`.
func ExprString(e Expr) string {
	return exprString(e, 0)
}

// binary operator precedence, loosest first.
func binPrec(t token.TokenType) int {
	switch t {
	case token.OR:
		return 1
	case token.AND:
		return 2
	case token.EQ, token.NEQ:
		return 3
	case token.LT, token.GT, token.LTE, token.GTE:
		return 4
	case token.PLUS, token.MINUS:
		return 5
	case token.STAR, token.SLASH, token.PERCENT:
		return 6
	}
	return 0
}

var binOps = map[token.TokenType]string{
	token.PLUS: "+", token.MINUS: "-", token.STAR: "*", token.SLASH: "/", token.PERCENT: "%",
	token.EQ: "==", token.NEQ: "!=", token.LT: "<", token.GT: ">", token.LTE: "<=", token.GTE: ">=",
	token.AND: "&&", token.OR: "||",
}

const precUnary, precPostfix = 7, 8

func exprString(e Expr, parent int) string {
	switch e := e.(type) {
	case *IntLit:
		if e.Big {
			return strconv.FormatUint(uint64(e.Value), 10)
		}
		return strconv.FormatInt(e.Value, 10)
	case *FloatLit:
		s := strconv.FormatFloat(e.Value, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eEn") {
			s += ".0"
		}
		return s
	case *StringLit:
		return strconv.Quote(e.Value)
	case *BoolLit:
		return strconv.FormatBool(e.Value)
	case *NilLit:
		return "nil"
	case *Ident:
		return e.Name
	case *ResultExpr:
		return "result"
	case *SelfExpr:
		return "self"
	case *UnaryExpr:
		op := "-"
		if e.Op == token.NOT {
			op = "!"
		}
		s := op + exprString(e.Right, precUnary)
		if parent > precUnary {
			return "(" + s + ")"
		}
		return s
	case *BinaryExpr:
		p := binPrec(e.Op)
		op, ok := binOps[e.Op]
		if !ok {
			op = e.Token.Literal
		}
		// Operators associate to the left, so an equal-precedence operand on
		// the right needs its parentheses.
		s := exprString(e.Left, p) + " " + op + " " + exprString(e.Right, p+1)
		if parent > p {
			return "(" + s + ")"
		}
		return s
	case *CallExpr:
		args := make([]string, len(e.Args))
		for i, a := range e.Args {
			args[i] = exprString(a, 0)
		}
		return exprString(e.Fn, precPostfix) + "(" + strings.Join(args, ", ") + ")"
	case *MemberExpr:
		return exprString(e.Object, precPostfix) + "." + e.Member
	case *IndexExpr:
		return exprString(e.Left, precPostfix) + "[" + exprString(e.Index, 0) + "]"
	case *ListLit:
		items := make([]string, len(e.Items))
		for i, a := range e.Items {
			items[i] = exprString(a, 0)
		}
		return "[" + strings.Join(items, ", ") + "]"
	case *PipeExpr:
		s := exprString(e.Left, 1) + " |> " + exprString(e.Right, 1)
		if parent > 0 {
			return "(" + s + ")"
		}
		return s
	}
	return "…"
}
