package whisker

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/token"
)

// A binding is told from an expression by what follows it, not by looking
// ahead for it: `(a, b) := v` and `x (Int, Int) := v` are read as an
// expression (a tuple, a call), and when `:=` follows, the expression is
// taken for what it stands for here, a pattern or a type. Whatever a
// parenthesis holds, a line break in it is read as anywhere else.

const (
	leftOfDefine  = "the left of := must be a name, _ or a tuple of them"
	fnTypeIsValue = "a function type is not a value; a function is written fn(x T) U { ... }"
	tupleTypeSize = "a tuple type has two or more types: Unit is the type of no value, and (T) is only T"
)

// coverBinding takes the expression a statement began with for the left of a
// binding, now that `:=` follows it. It reports false when the statement is
// not one: it began with neither a parenthesis nor a call of a name.
func (p *Parser) coverBinding(start token.Token, expr ast.Expr) (ast.Stmt, bool) {
	switch {
	case start.Type == token.LPAREN:
		return p.finishDestruct(start, expr), true
	case start.Type == token.IDENT:
		if call, ok := expr.(*ast.CallExpr); ok {
			if id, ok := call.Fn.(*ast.Ident); ok && id.Token.Pos == start.Pos {
				return p.finishTypedBinding(start, call), true
			}
		}
	}
	return nil, false
}

// finishDestruct reads the rest of `(a, b) := value`, a binding that takes a
// tuple apart. Its pattern is irrefutable: names, _ and nested tuples.
func (p *Parser) finishDestruct(start token.Token, expr ast.Expr) ast.Stmt {
	mark := len(p.pend)
	tl, isTuple := expr.(*ast.TupleLit)
	var pat ast.Pattern
	ok := false
	if isTuple {
		pat, ok = p.exprToPattern(tl)
	}
	switch {
	case ok:
	case isUnitOrGrouped(expr):
		p.errorf(start.Pos, "%s", parser.TuplePatternSize)
	default:
		p.errorf(start.Pos, "%s", leftOfDefine)
	}
	p.dropPending(mark)
	p.advance() // :=
	value := p.parseExpr(precNone)
	p.consumeTerminator()
	if !ok {
		return nil
	}
	tp := pat.(*ast.TuplePattern)
	for _, b := range ast.PatternBindings(tp) {
		p.bind(b.Name)
	}
	return &ast.DestructStmt{Token: start, Pattern: tp, Value: value}
}

// isUnitOrGrouped reports whether an expression is what () or (a) reads as:
// the unit value, or a name, which a pattern of one element would be.
func isUnitOrGrouped(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.UnitLit:
		return true
	case *ast.Ident:
		return !isCapitalised(e.Name)
	}
	return false
}

// exprToPattern takes an expression for a binding pattern: a name, _, or a
// tuple of those.
func (p *Parser) exprToPattern(e ast.Expr) (ast.Pattern, bool) {
	switch e := e.(type) {
	case *ast.Ident:
		if isCapitalised(e.Name) {
			return nil, false
		}
		if e.Name == "_" {
			return &ast.WildcardPattern{Token: e.Token}, true
		}
		return &ast.BindPattern{Token: e.Token, Name: e.Name}, true
	case *ast.BoolLit:
		// true and false are names a binding may take over.
		return &ast.BindPattern{Token: e.Token, Name: e.Token.Literal}, true
	case *ast.TupleLit:
		tp := &ast.TuplePattern{Token: e.Token}
		for _, el := range e.Elems {
			sub, ok := p.exprToPattern(el)
			if !ok {
				return nil, false
			}
			tp.Elems = append(tp.Elems, sub)
		}
		return tp, true
	}
	return nil, false
}

// finishTypedBinding reads the rest of `x (T, U) := value`, which was read as
// a call of x: the arguments are the type.
func (p *Parser) finishTypedBinding(start token.Token, call *ast.CallExpr) ast.Stmt {
	mark := len(p.pend)
	if isCapitalised(start.Literal) {
		p.errorf(start.Pos, "a binding's name starts with a lowercase letter, but %s is a type or a constructor's", start.Literal)
	}
	var typeAnn ast.TypeExpr
	switch len(call.Args) {
	case 0:
		p.errorf(call.Token.Pos, "%s", tupleTypeSize)
	case 1:
		typeAnn = p.exprToType(call.Args[0], nil)
	default:
		tt := &ast.TupleTypeExpr{Token: call.Token}
		for _, a := range call.Args {
			tt.Elems = append(tt.Elems, p.exprToType(a, nil))
		}
		typeAnn = tt
	}
	p.dropPending(mark)
	p.advance() // :=
	return p.finishBinding(start, typeAnn)
}

// exprToType takes an expression for a type: a name, a Go package's type, a
// type with arguments, a tuple, or a function type. args are the type
// arguments already read for it.
func (p *Parser) exprToType(e ast.Expr, args []ast.TypeExpr) ast.TypeExpr {
	switch e := e.(type) {
	case *ast.Ident:
		return p.typeOfWord(e.Token, nil, func() []ast.TypeExpr { return args })
	case *ast.MemberExpr:
		if first, pkg, ok := qualifiedName(e); ok {
			name := e.Member
			return p.typeOfWord(first, func() (string, string) { return pkg, name }, func() []ast.TypeExpr { return args })
		}
	case *ast.IndexExpr:
		var typeArgs []ast.TypeExpr
		elems := []ast.Expr{e.Index}
		if tl, ok := e.Index.(*ast.TupleLit); ok && p.isMultiIndex(e) {
			elems = tl.Elems
			p.take(e)
		}
		for _, el := range elems {
			typeArgs = append(typeArgs, p.exprToType(el, nil))
		}
		switch e.Left.(type) {
		case *ast.Ident, *ast.MemberExpr:
			return p.exprToType(e.Left, typeArgs)
		}
	case *ast.TupleLit:
		tt := &ast.TupleTypeExpr{Token: e.Token}
		for _, el := range e.Elems {
			tt.Elems = append(tt.Elems, p.exprToType(el, nil))
		}
		return tt
	case *ast.LambdaExpr:
		if ft, ok := p.fnTypes[e]; ok {
			p.take(e)
			return &ast.FuncTypeExpr{Token: ft.tok, Params: ft.params, Return: ft.ret, Effect: e.Effect}
		}
	}
	p.errorf(e.(ast.Node).Pos(), "expected a type")
	return &ast.BasicType{Name: "any"}
}

// isMultiIndex reports whether an index expression has the several indexes
// of a type's arguments, `Result[Int, String]`, rather than one tuple.
func (p *Parser) isMultiIndex(e *ast.IndexExpr) bool {
	for _, n := range p.pend {
		if n.node == ast.Node(e) {
			return true
		}
	}
	return false
}

// qualifiedName reads a.b.c as the first word and what stands before the
// last dot, when every part is a plain name.
func qualifiedName(e *ast.MemberExpr) (first token.Token, pkg string, ok bool) {
	switch o := e.Object.(type) {
	case *ast.Ident:
		return o.Token, o.Name, true
	case *ast.MemberExpr:
		first, pkg, ok = qualifiedName(o)
		return first, pkg + "." + o.Member, ok
	}
	return token.Token{}, "", false
}

// --- fn: a lambda, or a function type ---

// fnType is a function type read as an expression: `fn(Int) Int`, with no
// body after it. It stands in the tree as a lambda until a binding takes it
// for a type; used as a value it is an error.
type fnType struct {
	tok    token.Token
	params []ast.TypeExpr
	ret    ast.TypeExpr
}

const (
	itemBare  = iota // a word alone: a parameter's name, or a type
	itemParam        // a name and its type
	itemType         // anything else that can only be a type
)

// lambdaItem is one entry between the parentheses after fn.
type lambdaItem struct {
	kind int
	tok  token.Token
	typ  ast.TypeExpr // the type of a param, or an itemType's type
}

// parseLambdaItem reads one entry of `fn(...)`. `x Int` is a parameter, a
// word alone could be either, and the rest can only be a type; which it is
// for the whole list is settled at the closing parenthesis and what follows.
func (p *Parser) parseLambdaItem() lambdaItem {
	if p.cur.Type == token.IDENT && !p.atEffectMarker() {
		switch p.peek().Type {
		case token.COMMA, token.RPAREN:
			return lambdaItem{kind: itemBare, tok: p.advance()}
		case token.IDENT, token.FUNC, token.LPAREN:
			tok := p.advance()
			return lambdaItem{kind: itemParam, tok: tok, typ: p.parseValueType()}
		}
	}
	tok := p.cur
	return lambdaItem{kind: itemType, tok: tok, typ: p.parseType()}
}

// parseLambda reads `fn(params) { body }`. A body of one expression is that
// expression, as meow's paw is. Without a body it is a function type,
// `fn(Int) Int`, which only a binding's type can use.
func (p *Parser) parseLambda() ast.Expr {
	tok := p.advance() // fn
	p.pushScope()
	defer p.popScope()
	p.expect(token.LPAREN)
	var items []lambdaItem
	for p.cur.Type != token.RPAREN && p.cur.Type != token.EOF {
		items = append(items, p.parseLambdaItem())
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
	}
	p.expect(token.RPAREN)
	hasParam := false
	for _, it := range items {
		hasParam = hasParam || it.kind == itemParam
	}
	atBody := p.cur.Type == token.LBRACE || p.peekPastNewlines(0) == token.LBRACE || p.isContractWord()
	if !hasParam && !atBody {
		return p.fnTypeExpr(tok, items)
	}
	params := make([]ast.Param, 0, len(items))
	for _, it := range items {
		if it.kind == itemType {
			p.errorf(it.tok.Pos, "a parameter is a name and its type, x T")
			continue
		}
		param := ast.Param{Name: it.tok.Literal, Pos: it.tok.Pos}
		if it.kind == itemParam {
			param.TypeAnn = it.typ
		}
		params = append(params, param)
		p.bind(param.Name)
	}
	groupParamTypes(params)
	if p.isContractWord() {
		p.errorf(p.cur.Pos, "a contract (%s) can only be written on a named function, not on a lambda", p.cur.Literal)
		p.parseContracts() // read past the clauses so one mistake is one error
	}
	stmts := ast.ValueBlock(p.parseBlock())
	if len(stmts) == 1 {
		if es, ok := stmts[0].(*ast.ExprStmt); ok {
			return &ast.LambdaExpr{Token: tok, Params: params, Body: es.Expr}
		}
	}
	if stmts == nil {
		stmts = []ast.Stmt{}
	}
	return &ast.LambdaExpr{Token: tok, Params: params, Block: stmts}
}

// fnTypeExpr finishes a function type read as an expression: its parameter
// types are the entries, its result type follows if one is written.
func (p *Parser) fnTypeExpr(tok token.Token, items []lambdaItem) ast.Expr {
	ft := &fnType{tok: tok}
	for _, it := range items {
		if it.kind == itemBare {
			it.typ = p.typeOfWord(it.tok, nil, nil)
		}
		ft.params = append(ft.params, it.typ)
	}
	if startsType(p.cur.Type) {
		ft.ret = p.parseResultUnion()
	}
	lam := &ast.LambdaExpr{Token: tok}
	if p.fnTypes == nil {
		p.fnTypes = map[*ast.LambdaExpr]*fnType{}
	}
	p.fnTypes[lam] = ft
	p.later(lam, tok.Pos, fnTypeIsValue)
	return lam
}
