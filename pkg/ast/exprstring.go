package ast

import (
	"reflect"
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
	return exprString(e, 0, "result")
}

// ExprStringIn is ExprString with the returned value written as result, the
// word a dialect has for it: `result` in Whisker, `prey` in meow. A contract
// violation quotes its clause in the program's own words, so the one place
// that spells a dialect's word is the caller, and the rest of the text is still
// this one function's.
func ExprStringIn(e Expr, result string) string {
	return exprString(e, 0, result)
}

// ClauseNames lists the names a contract clause mentions, once each in the order
// they are first met: identifiers, and `result` for the returned value. A
// violation reports the value of each that is a parameter or the result.
func ClauseNames(e Expr) []string {
	var out []string
	seen := map[string]bool{}
	add := func(n string) {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	var visit func(v reflect.Value)
	visit = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer, reflect.Interface:
			if v.IsNil() {
				return
			}
			switch n := v.Interface().(type) {
			case *Ident:
				add(n.Name)
				return
			case *ResultExpr:
				add("result")
				return
			case *SelfExpr:
				add("self")
				return
			}
			visit(v.Elem())
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					visit(v.Field(i))
				}
			}
		case reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				visit(v.Index(i))
			}
		}
	}
	visit(reflect.ValueOf(e))
	return out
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

func exprString(e Expr, parent int, res string) string {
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
		return res
	case *SelfExpr:
		return "self"
	case *UnaryExpr:
		op := "-"
		if e.Op == token.NOT {
			op = "!"
		}
		s := op + exprString(e.Right, precUnary, res)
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
		s := exprString(e.Left, p, res) + " " + op + " " + exprString(e.Right, p+1, res)
		if parent > p {
			return "(" + s + ")"
		}
		return s
	case *CallExpr:
		args := make([]string, len(e.Args))
		for i, a := range e.Args {
			args[i] = exprString(a, 0, res)
		}
		return exprString(e.Fn, precPostfix, res) + "(" + strings.Join(args, ", ") + ")"
	case *MemberExpr:
		return exprString(e.Object, precPostfix, res) + "." + e.Member
	case *IndexExpr:
		return exprString(e.Left, precPostfix, res) + "[" + exprString(e.Index, 0, res) + "]"
	case *ListLit:
		items := make([]string, len(e.Items))
		for i, a := range e.Items {
			items[i] = exprString(a, 0, res)
		}
		return "[" + strings.Join(items, ", ") + "]"
	case *PipeExpr:
		s := exprString(e.Left, 1, res) + " |> " + exprString(e.Right, 1, res)
		if parent > 0 {
			return "(" + s + ")"
		}
		return s
	}
	return "…"
}
