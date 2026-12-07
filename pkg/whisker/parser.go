// Package whisker reads Whisker source into the AST every dialect shares.
//
// Whisker is the plain-spoken dialect of Meow (docs/whisker/spec.md). It is
// lexed by the shared lexer with the Whisker dialect's tables, and parsed here
// into the same AST meow's parser produces, so the checker, codegen and the
// interpreter need not know which dialect a program was written in. Two
// programs that mean the same thing in the two dialects parse to the same AST.
//
// Two things are settled here that meow settles in its lexer:
//
//   - true, false and nil are predeclared rather than reserved. Where nothing
//     the program bound has taken one over, it is the literal.
//   - A type name (int, string, list, ...) is predeclared too, and is read as
//     the type it names where a type is expected.
package whisker

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/token"
)

// Parse reads a Whisker source file into the shared AST.
func Parse(source, filename string) (*ast.Program, []*parser.ParseError) {
	return ParseIn(dialect.Whisker, source, filename)
}

// ParseIn is Parse with the dialect's tables given. The formatter alone passes
// dialect.Whisker.WithReturn(), to read the return statements of an old source
// it is migrating; every other reader uses Parse, which refuses them.
func ParseIn(d *dialect.Dialect, source, filename string) (*ast.Program, []*parser.ParseError) {
	return New(lexer.NewWithDialect(source, filename, d).Tokens()).Parse()
}

// Parser produces the shared AST from a stream of Whisker tokens.
type Parser struct {
	toks []token.Token
	i    int
	cur  token.Token
	errs []*parser.ParseError
	// nesting counts the expressions and blocks being read, one inside another.
	nesting parser.Nesting

	// scopes holds, innermost last, the names bound in each enclosing scope.
	// Only one question is asked of it: whether a predeclared constant has
	// been taken over.
	scopes []map[string]bool
	// declaredTypes are the names the program declares types under.
	declaredTypes map[string]bool
	// inEnsures is set while an ensures clause is read: `result` there is the
	// value the function returns, and a name like any other everywhere else.
	inEnsures bool
	// surface holds the name of every use of Option, Result, Some, None, Ok
	// and Err as written: where the program declares no type or variant of
	// that name they are the built-in ones, which the AST holds under internal
	// names (prelude.Option, ...), and are renamed when the whole program has
	// been read.
	surface []*string
	// inHeader is set while the header of an if, for or match is read: the
	// brace after `x catch name` there opens the body (#238). Brackets inside
	// the header clear it.
	inHeader bool
	// pend holds what was read in a form that is an error unless a binding
	// takes it for a type before the statement ends: a function type used
	// as a value, a bracket with a comma in it.
	pend []*pendingNode
	// fnTypes are the function types read as expressions, by their stand-in.
	fnTypes map[*ast.LambdaExpr]*fnType
}

// pendingNode is one such thing: the node, where to point, what to say.
type pendingNode struct {
	node ast.Node
	pos  token.Position
	msg  string
	used bool
}

// later records a node that is an error unless it is taken for a type.
func (p *Parser) later(node ast.Node, pos token.Position, msg string) *pendingNode {
	n := &pendingNode{node: node, pos: pos, msg: msg}
	p.pend = append(p.pend, n)
	return n
}

// take marks a pending node as taken for a type.
func (p *Parser) take(node ast.Node) {
	for _, n := range p.pend {
		if n.node == node {
			n.used = true
		}
	}
}

// flushPending reports what was read since mark and was not taken for a type.
func (p *Parser) flushPending(mark int) {
	for _, n := range p.pend[mark:] {
		if !n.used {
			p.errorf(n.pos, "%s", n.msg)
		}
	}
	p.pend = p.pend[:mark]
}

// dropPending forgets what was read since mark: the statement has its one
// error already.
func (p *Parser) dropPending(mark int) {
	for _, n := range p.pend[mark:] {
		n.used = true
	}
}

// New creates a parser over a token stream.
func New(tokens func(func(token.Token) bool)) *Parser {
	p := &Parser{}
	for tok := range tokens {
		// Comments are whitespace to the parser. Dropped here, a block comment
		// between an operand and its operator cannot end the expression.
		if tok.Type == token.COMMENT {
			// A block comment that spans lines still ends the line it starts
			// on, as Go reads one.
			if tok.BlockComment && strings.Contains(tok.Literal, "\n") {
				p.toks = append(p.toks, token.Token{Type: token.NEWLINE, Literal: "\n", Pos: tok.Pos})
			}
			continue
		}
		p.toks = append(p.toks, tok)
		if tok.Type == token.EOF {
			break
		}
	}
	if len(p.toks) == 0 || p.toks[len(p.toks)-1].Type != token.EOF {
		p.toks = append(p.toks, token.Token{Type: token.EOF})
	}
	p.cur = p.toks[0]
	p.pushScope()
	// A type the program declares hides a predeclared type of the same name
	// everywhere in the file, as a package-level declaration does in Go.
	p.declaredTypes = map[string]bool{}
	for i := 0; i+1 < len(p.toks); i++ {
		if p.toks[i].Type == token.TYPE && p.toks[i+1].Type == token.IDENT {
			p.declaredTypes[p.toks[i+1].Literal] = true
		}
	}
	return p
}

// --- token stream ---

func (p *Parser) advance() token.Token {
	prev := p.cur
	if p.i < len(p.toks)-1 {
		p.i++
	}
	p.cur = p.toks[p.i]
	return prev
}

// peekAt returns the token n places after the current one.
func (p *Parser) peekAt(n int) token.Token {
	if j := p.i + n; j < len(p.toks) {
		return p.toks[j]
	}
	return p.toks[len(p.toks)-1]
}

func (p *Parser) peek() token.Token { return p.peekAt(1) }

func (p *Parser) curIs(types ...token.TokenType) bool {
	return slices.Contains(types, p.cur.Type)
}

// curWord reports whether the current token is the name word — how a
// contextual keyword is recognized.
func (p *Parser) curWord(word string) bool {
	return p.cur.Type == token.IDENT && p.cur.Literal == word
}

func (p *Parser) errorf(pos token.Position, format string, args ...any) {
	p.errs = append(p.errs, &parser.ParseError{Pos: pos, Message: fmt.Sprintf(format, args...)})
}

func name(t token.TokenType) string {
	return dialect.Whisker.TokenName(t)
}

// describe names a token for an error: what kind it is and, when that is not
// already its spelling, how it was written.
func describe(tok token.Token) string {
	n := name(tok.Type)
	if tok.Literal == "" || tok.Literal == n || tok.Type == token.NEWLINE {
		return n
	}
	return fmt.Sprintf("%s (%q)", n, tok.Literal)
}

func (p *Parser) expect(typ token.TokenType) token.Token {
	if p.cur.Type != typ {
		p.errorf(p.cur.Pos, "expected %s but got %s", name(typ), describe(p.cur))
	}
	return p.advance()
}

func (p *Parser) skipNewlines() {
	for p.cur.Type == token.NEWLINE || p.cur.Type == token.COMMENT {
		p.advance()
	}
}

// consumeTerminator ends a simple statement: a line break, the end of the
// file, or the brace that closes the block. Anything else on the same line is
// a second statement with no line break before it, which is an error.
func (p *Parser) consumeTerminator() {
	switch p.cur.Type {
	case token.NEWLINE:
		p.advance()
	case token.EOF, token.RBRACE:
	default:
		p.errorf(p.cur.Pos, "expected end of line but got %s", describe(p.cur))
		for !p.curIs(token.NEWLINE, token.EOF) {
			p.advance()
		}
	}
}

// --- scopes ---

func (p *Parser) pushScope() { p.scopes = append(p.scopes, map[string]bool{}) }
func (p *Parser) popScope()  { p.scopes = p.scopes[:len(p.scopes)-1] }

func (p *Parser) bind(name string) { p.scopes[len(p.scopes)-1][name] = true }

// boundFrom reports whether name is bound in any scope from depth inward.
func (p *Parser) boundFrom(name string, depth int) bool {
	for i := len(p.scopes) - 1; i >= depth; i-- {
		if p.scopes[i][name] {
			return true
		}
	}
	return false
}

// --- program and statements ---

// Parse parses the token stream into a Program.
func (p *Parser) Parse() (prog *ast.Program, errs []*parser.ParseError) {
	defer func() {
		if parser.RecoverNesting(recover()) {
			prog, errs = nil, p.errs
		}
	}()
	prog = &ast.Program{}
	p.skipNewlines()
	for p.cur.Type != token.EOF {
		prog.Stmts = appendStmt(prog.Stmts, p.parseStmt())
		p.skipNewlines()
	}
	p.resolveSurface(prog)
	if len(p.errs) > 0 {
		return nil, p.errs
	}
	return prog, nil
}

// appendStmt adds a statement, unless it was dropped: a statement the parser
// refused is read and left out, so that its one error is the only one.
func appendStmt(stmts []ast.Stmt, stmt ast.Stmt) []ast.Stmt {
	if stmt == nil {
		return stmts
	}
	return append(stmts, stmt)
}

func (p *Parser) parseStmt() ast.Stmt {
	mark := len(p.pend)
	stmt := p.parseStmtBody()
	p.flushPending(mark)
	return stmt
}

func (p *Parser) parseStmtBody() ast.Stmt {
	switch p.cur.Type {
	case token.LET:
		return p.parseLetStmt()
	case token.FUNC:
		if p.atMethodDecl() {
			return p.parseMethodDecl()
		}
		if p.peek().Type == token.IDENT {
			return p.parseFuncStmt()
		}
		return p.parseExprStmtOrAssign()
	case token.RETURN:
		return p.parseReturnStmt()
	case token.IF:
		return p.parseIfStmt()
	case token.RETIRED:
		return p.parseRetiredStmt()
	case token.IMPORT:
		return p.parseImportStmt()
	case token.TYPE:
		return p.parseTypeDecl()
	case token.IDENT:
		if p.curWord("pure") && p.peek().Type == token.FUNC {
			tok := p.advance()
			p.errorf(tok.Pos, "%s", parser.RetiredPureMessage(tok.Literal, "effect"))
			return p.parseFuncStmt()
		}
		if p.atEffectMarker() {
			return p.parseEffectStmt()
		}
		// `name := value` and `name T := value` bind a name. The name is read
		// as a name before anything else can read it as a predeclared
		// constant: `true := 1` binds true. Two names in a row cannot start
		// an expression, so a second one (or fn) after the first is a type.
		switch {
		case p.peek().Type == token.DEFINE:
			nameTok := p.advance()
			p.advance() // :=
			return p.finishBinding(nameTok, nil)
		case startsType(p.peek().Type) || p.atPointerBinding():
			nameTok := p.advance()
			typeAnn := p.parseValueType()
			if p.cur.Type == token.ASSIGN {
				p.errorf(nameTok.Pos, "%s %s = ... is not a binding; write %s %s := ...", nameTok.Literal, typeString(typeAnn), nameTok.Literal, typeString(typeAnn))
				p.advance()
				return p.finishBinding(nameTok, typeAnn)
			}
			p.expect(token.DEFINE)
			return p.finishBinding(nameTok, typeAnn)
		case p.peek().Type == token.ASSIGN:
			return p.parseAssign(p.advance())
		}
	}
	return p.parseExprStmtOrAssign()
}

// finishBinding reads the value of a binding whose name, and type if it has
// one, are read, and binds the name once the value is read: in `x := x + 1`
// the x on the right is the one from outside.
func (p *Parser) finishBinding(nameTok token.Token, typeAnn ast.TypeExpr) ast.Stmt {
	value := p.parseExpr(precNone)
	p.consumeTerminator()
	p.bind(nameTok.Literal)
	return &ast.VarStmt{Token: nameTok, Name: nameTok.Literal, TypeAnn: typeAnn, Value: value}
}

// parseAssign reads `name = value`, whose name has been read. Bindings are
// immutable and there is no reassignment, so it is only ever an error: for a
// name that is bound, the checker says so and points at `:=`, which declares a
// new one; for one that is not, the statement was meant to be a binding, and
// is refused here with `:=`.
func (p *Parser) parseAssign(nameTok token.Token) ast.Stmt {
	p.advance() // =
	if !p.boundFrom(nameTok.Literal, 0) {
		p.errorf(nameTok.Pos, "%s = ... is not a binding; write %s := ... (with a type, write %s <type> := ...)", nameTok.Literal, nameTok.Literal, nameTok.Literal)
	}
	value := p.parseExpr(precNone)
	p.consumeTerminator()
	p.bind(nameTok.Literal)
	return &ast.VarStmt{Token: nameTok, Name: nameTok.Literal, Value: value, Implicit: true}
}

// parseLetStmt reads the retired `let x = v` and `let x T = v`. It is read
// all the same, so that the one error can point at the `:=` form to write.
func (p *Parser) parseLetStmt() ast.Stmt {
	tok := p.advance() // let
	if p.cur.Type != token.IDENT {
		p.errorf(tok.Pos, "let is reserved and no longer begins a binding; write x := ... (with a type, write x <type> := ...)")
		// The one error says it; the rest of the line is read and dropped.
		if p.cur.Type == token.ASSIGN || p.cur.Type == token.DEFINE {
			p.advance()
		}
		return p.finishBinding(token.Token{Type: token.IDENT, Literal: "_", Pos: tok.Pos}, nil)
	}
	nameTok := p.advance()
	var typeAnn ast.TypeExpr
	if p.cur.Type != token.ASSIGN {
		typeAnn = p.parseValueType()
	}
	if typeAnn != nil && typeString(typeAnn) != "" {
		p.errorf(tok.Pos, "let no longer begins a binding; write %s %s := ...", nameTok.Literal, typeString(typeAnn))
	} else {
		p.errorf(tok.Pos, "let no longer begins a binding; write %s := ...", nameTok.Literal)
	}
	p.expect(token.ASSIGN)
	return p.finishBinding(nameTok, typeAnn)
}

// typeString writes a type as it is written in source.
func typeString(t ast.TypeExpr) string {
	switch t := t.(type) {
	case *ast.BasicType:
		// As written: Whisker's Int, where the tree says int.
		return t.Token.Literal + typeArgString(t.Args)
	case *ast.NamedType:
		if t.Pkg != "" {
			return t.Pkg + "." + t.Name + typeArgString(t.Args)
		}
		return t.Name + typeArgString(t.Args)
	case *ast.FuncTypeExpr:
		params := make([]string, len(t.Params))
		for i, param := range t.Params {
			params[i] = typeString(param)
		}
		s := "fn(" + strings.Join(params, ", ") + ")"
		if t.Effect {
			s = "effect " + s
		}
		if t.Return != nil {
			s += " " + typeString(t.Return)
		}
		return s
	}
	return "T"
}

// typeArgString writes type arguments as they are written in source.
func typeArgString(args []ast.TypeExpr) string {
	if len(args) == 0 {
		return ""
	}
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = typeString(a)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// atEffectMarker reports whether the current token is `effect` used as the
// marker: a contextual word, so it is one only directly before fn, and a name
// like any other everywhere else.
func (p *Parser) atEffectMarker() bool {
	return p.curWord("effect") && p.peek().Type == token.FUNC
}

// parseEffectStmt reads a statement that starts with `effect fn`: a function,
// a method, or a lambda used as an expression.
func (p *Parser) parseEffectStmt() ast.Stmt {
	switch {
	case p.atMethodDeclAt(1):
		p.advance() // effect
		return p.parseMethodDecl()
	case p.peekAt(2).Type == token.IDENT:
		p.advance() // effect
		fn := p.parseFuncStmt()
		fn.Effect = true
		return fn
	}
	return p.parseExprStmtOrAssign()
}

func (p *Parser) parseFuncStmt() *ast.FuncStmt {
	tok := p.advance() // fn
	nameTok := p.expect(token.IDENT)
	p.bind(nameTok.Literal)
	typeParams := p.parseTypeParams()
	p.pushScope()
	defer p.popScope()
	params := p.parseParamList()
	ret := p.parseResultType()
	requires, ensures := p.parseContracts()
	body := ast.ImplicitReturn(ret, p.parseBlock())
	return &ast.FuncStmt{Token: tok, Name: nameTok.Literal, TypeParams: typeParams, Params: params, ReturnType: ret, Body: body,
		Requires: requires, Ensures: ensures}
}

// parseTypeParams reads the type parameters of a declaration, `[A, B]` or
// `[T ordered]`, when a bracket follows the name; none otherwise. The words
// comparable and ordered are constraints only here.
func (p *Parser) parseTypeParams() []ast.TypeParam {
	if p.cur.Type != token.LBRACKET {
		return nil
	}
	p.advance() // [
	var params []ast.TypeParam
	for p.cur.Type != token.RBRACKET && p.cur.Type != token.EOF {
		name := p.expect(token.IDENT)
		tp := ast.TypeParam{Name: name.Literal, Pos: name.Pos}
		if p.cur.Type == token.IDENT {
			c := p.advance()
			if c.Literal != "comparable" && c.Literal != "ordered" {
				p.errorf(c.Pos, "unknown constraint %q: a type parameter can be comparable or ordered", c.Literal)
			}
			tp.Constraint = c.Literal
		}
		params = append(params, tp)
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
	}
	p.expect(token.RBRACKET)
	if len(params) == 0 {
		p.errorf(p.cur.Pos, "expected a type parameter between [ and ]")
	}
	return params
}

// parseTypeArgs reads the type arguments after a type's name, `[int, string]`,
// when a bracket follows it.
func (p *Parser) parseTypeArgs() []ast.TypeExpr {
	if p.cur.Type != token.LBRACKET {
		return nil
	}
	p.advance() // [
	var args []ast.TypeExpr
	for p.cur.Type != token.RBRACKET && p.cur.Type != token.EOF {
		args = append(args, p.parseType())
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
	}
	p.expect(token.RBRACKET)
	return args
}

// isContractWord reports whether the current token is requires or ensures
// where a contract clause may start. Both are contextual: past a signature
// they open a clause, anywhere else they are names like any other, so
// `requires := 1` still binds one.
func (p *Parser) isContractWord() bool {
	return p.curWord("requires") || p.curWord("ensures")
}

// parseContracts reads the clauses between a signature and its body: any
// number of `requires <expr>` and `ensures <expr>`, each on a line of its own
// or all on one, kept in the order they were written. Inside an ensures
// clause, `result` is the returned value.
func (p *Parser) parseContracts() (requires, ensures []ast.Expr) {
	// The body's brace may be on a line of its own, so line breaks before a
	// clause are skipped here; parseBlock would skip them anyway.
	p.skipNewlines()
	for p.isContractWord() {
		kw := p.advance()
		if p.curIs(token.NEWLINE, token.LBRACE, token.EOF) {
			p.errorf(kw.Pos, "expected an expression after %s", kw.Literal)
			p.skipNewlines()
			continue
		}
		outerEnsures := p.inEnsures
		p.inEnsures = kw.Literal == "ensures"
		// A clause is a header: the body's brace follows it.
		expr := p.parseHeaderExpr()
		p.inEnsures = outerEnsures
		if kw.Literal == "requires" {
			requires = append(requires, expr)
		} else {
			ensures = append(ensures, expr)
		}
		p.skipNewlines()
	}
	return requires, ensures
}

// atMethodDecl reports whether `fn (` opens a method declaration: a receiver
// of a name and a type, then the method's name.
func (p *Parser) atMethodDecl() bool { return p.atMethodDeclAt(0) }

// atMethodDeclAt is atMethodDecl for an fn that is off tokens ahead, as it is
// after the `effect` marker.
func (p *Parser) atMethodDeclAt(off int) bool {
	if p.peekAt(off).Type != token.FUNC ||
		p.peekAt(off+1).Type != token.LPAREN ||
		p.peekAt(off+2).Type != token.IDENT ||
		p.peekAt(off+3).Type != token.IDENT {
		return false
	}
	i := off + 4
	// A generic receiver names the parameters of its type: `(o Option[T])`.
	if p.peekAt(i).Type == token.LBRACKET {
		for depth := 0; ; i++ {
			switch p.peekAt(i).Type {
			case token.LBRACKET:
				depth++
			case token.RBRACKET:
				depth--
			case token.EOF, token.NEWLINE:
				return false
			}
			if depth == 0 {
				i++
				break
			}
		}
	}
	return p.peekAt(i).Type == token.RPAREN && p.peekAt(i+1).Type == token.IDENT
}

// parseMethodDecl refuses `fn (r T) name(params) result { body }`: methods are
// gone. The declaration is read as the function it should have been, with the
// receiver as its first parameter, so that the one error is the only one, and
// is left out.
func (p *Parser) parseMethodDecl() ast.Stmt {
	tok := p.advance() // fn
	p.errorf(tok.Pos, "%s", parser.RetiredMethodMessage("fn area(s Shape) Float", dialect.Whisker.Pipe))
	p.expect(token.LPAREN)
	recvName := p.expect(token.IDENT)
	p.expect(token.IDENT)
	if p.cur.Type == token.LBRACKET {
		p.parseTypeArgs()
	}
	p.expect(token.RPAREN)
	p.expect(token.IDENT)
	if p.cur.Type == token.LBRACKET {
		p.parseTypeParams()
	}
	p.pushScope()
	p.bind(recvName.Literal)
	p.parseParamList()
	ret := p.parseResultType()
	p.parseContracts()
	ast.ImplicitReturn(ret, p.parseBlock())
	p.popScope()
	return nil
}

// parseParamList reads `(a int, b, c string)` and binds each name in the
// current scope. A name without a type takes the type of the next one that
// has one, as Go's grouped parameters do.
func (p *Parser) parseParamList() []ast.Param {
	p.expect(token.LPAREN)
	var params []ast.Param
	for p.cur.Type != token.RPAREN && p.cur.Type != token.EOF {
		nameTok := p.expect(token.IDENT)
		var typeAnn ast.TypeExpr
		if !p.curIs(token.COMMA, token.RPAREN) {
			typeAnn = p.parseValueType()
		}
		params = append(params, ast.Param{Name: nameTok.Literal, TypeAnn: typeAnn, Pos: nameTok.Pos})
		p.bind(nameTok.Literal)
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
	}
	p.expect(token.RPAREN)
	groupParamTypes(params)
	return params
}

// groupParamTypes gives a parameter without a type the type of the next one
// that has one.
func groupParamTypes(params []ast.Param) {
	var last ast.TypeExpr
	for i := len(params) - 1; i >= 0; i-- {
		if params[i].TypeAnn != nil {
			last = params[i].TypeAnn
		} else if last != nil {
			params[i].TypeAnn = last
		}
	}
}

// parseValueType reads the type of a binding, a parameter or a field. A |
// after it is for a function's result type, so it is said where it belongs and
// the error type after it is read past.
func (p *Parser) parseValueType() ast.TypeExpr {
	t := p.parseType()
	if p.cur.Type == token.BAR {
		p.refuseUnion()
	}
	return t
}

// parseResultType reads a declaration's result type, when one is written
// before its body.
func (p *Parser) parseResultType() ast.TypeExpr {
	if p.curIs(token.LBRACE, token.NEWLINE, token.COMMENT, token.EOF) || p.isContractWord() {
		return nil
	}
	return p.parseResultUnion()
}

// parseResultUnion reads the type a declaration gives as its result. The
// result type of earlier versions, `int | error`, is gone: it is read (so that
// one error is said and the rest of the program is still checked) and refused
// with the spelling that replaces it.
func (p *Parser) parseResultUnion() ast.TypeExpr {
	value := p.parseType()
	if p.cur.Type != token.BAR {
		return value
	}
	p.refuseUnion()
	return value
}

// refuseUnion reads past a `| error` that follows a type, saying that it is
// gone.
func (p *Parser) refuseUnion() {
	bar := p.advance()
	p.errorf(bar.Pos, "T | Error is gone: write Result[T, E] with an error type of your own (Result[Unit, E] for a function with no value), or Option[T] when no reason is needed")
	for {
		p.parseType()
		if p.cur.Type != token.BAR {
			break
		}
		p.advance()
	}
}

func (p *Parser) parseBlock() []ast.Stmt {
	p.nesting.Enter(p.cur.Pos, &p.errs)
	defer p.nesting.Leave()
	p.skipNewlines()
	p.expect(token.LBRACE)
	outer := p.inHeader
	p.inHeader = false
	defer func() { p.inHeader = outer }()
	p.pushScope()
	defer p.popScope()
	p.skipNewlines()
	var stmts []ast.Stmt
	for p.cur.Type != token.RBRACE && p.cur.Type != token.EOF {
		stmts = appendStmt(stmts, p.parseStmt())
		p.skipNewlines()
	}
	p.expect(token.RBRACE)
	return stmts
}

func (p *Parser) parseReturnStmt() ast.Stmt {
	tok := p.advance() // return
	var value ast.Expr
	if !p.curIs(token.NEWLINE, token.RBRACE, token.EOF, token.COMMENT) {
		value = p.parseExpr(precNone)
	}
	p.consumeTerminator()
	return ast.ReturnOfIf(&ast.ReturnStmt{Token: tok, Value: value})
}

func (p *Parser) parseIfStmt() *ast.IfStmt {
	return p.parseIf(false)
}

// parseIf reads an if. Where a value is wanted, each branch is a block that
// gives its last expression, and a branch that ends in an if has that if as its
// value.
func (p *Parser) parseIf(value bool) *ast.IfStmt {
	tok := p.advance() // if
	cond := p.parseHeaderExpr()
	body := p.parseBlock()
	var elseBody []ast.Stmt
	if p.nextIsElse() {
		p.skipNewlines()
		p.advance() // else
		if p.cur.Type == token.IF {
			elseBody = []ast.Stmt{p.parseIf(value)}
		} else {
			elseBody = p.parseBlock()
		}
	}
	if value {
		body, elseBody = ast.ValueBlockAlways(body), ast.ValueBlockAlways(elseBody)
	}
	return &ast.IfStmt{Token: tok, Condition: cond, Body: body, ElseBody: elseBody}
}

// nextIsElse reports whether `else` is the next token past line breaks and
// comments.
func (p *Parser) nextIsElse() bool {
	for n := 0; ; n++ {
		switch t := p.peekAt(n).Type; t {
		case token.NEWLINE, token.COMMENT:
			continue
		default:
			return t == token.ELSE
		}
	}
}

// skipRetiredReturnValue reads the value written after a retired return, a
// lambda's braces included, so that the one message is the only one. A return
// with nothing after it reads nothing.
func (p *Parser) skipRetiredReturnValue() {
	if !p.curIs(token.NEWLINE, token.RBRACE, token.EOF, token.COMMENT, token.COMMA, token.RPAREN, token.RBRACKET) {
		p.parseExpr(precNone)
	}
}

// parseRetiredStmt refuses a statement that begins with a word whose construct
// was removed. The word stays reserved, so that a loop written the old way is
// told what to write now rather than failing on a name it never meant. The
// rest of the statement, a braced body included, is dropped so that the one
// message is the only one.
func (p *Parser) parseRetiredStmt() ast.Stmt {
	tok := p.advance()
	if tok.Literal == dialect.Whisker.ReturnWord {
		p.errorf(tok.Pos, "%s", parser.RetiredReturnMessage(tok.Literal, "if/else", "match", "whisker fmt"))
		// Read the returned expression, a lambda's braces included, so that
		// the one message is the only one.
		p.skipRetiredReturnValue()
		p.consumeTerminator()
		return nil
	}
	p.errorf(tok.Pos, "%s", parser.RetiredMessage(tok.Literal, "map, filter, fold, each"))
	depth := 0
	for p.cur.Type != token.EOF {
		switch p.cur.Type {
		case token.LBRACE:
			depth++
		case token.RBRACE:
			if depth == 0 {
				return nil
			}
			depth--
			if depth == 0 {
				p.advance()
				return nil
			}
		case token.NEWLINE:
			if depth == 0 {
				return nil
			}
		}
		p.advance()
	}
	return nil
}

// parseImportStmt reads `import [go] [name] "path"`.
func (p *Parser) parseImportStmt() ast.Stmt {
	tok := p.advance() // import
	isGo := false
	if p.curWord("go") && (p.peek().Type == token.STRING || p.peek().Type == token.IDENT) {
		p.advance()
		isGo = true
	}
	var alias string
	if p.cur.Type == token.IDENT {
		alias = p.advance().Literal
	}
	path := p.expect(token.STRING)
	p.consumeTerminator()

	spec, err := unescape(path.Literal)
	if err != nil {
		p.errorf(path.Pos, "%s", err)
	}
	version := ""
	if isGo {
		spec, version = splitModuleVersion(spec)
	}
	fs := &ast.FetchStmt{Token: tok, Path: spec, Alias: alias, Go: isGo, Version: version}
	if alias == "" && isGo && fs.Name() == "" {
		// The name Go knows the package by may be a meow keyword, which the
		// shared AST refuses to derive; in Whisker it is an ordinary name.
		if name := goPackageName(spec); name != "" {
			fs.Alias = name
		}
	}
	// The name the package is known by is a name the program bound, so it
	// takes over a predeclared one: `import go true "strings"` makes true the
	// package, and so does a package whose path ends in nil.
	p.bind(fs.Name())
	return fs
}

// splitModuleVersion separates a pinned version from a Go import path, as meow
// does: "github.com/x/y@v1.2.3".
func splitModuleVersion(spec string) (path, version string) {
	at := strings.LastIndex(spec, "@")
	if at <= 0 || at == len(spec)-1 {
		return spec, ""
	}
	return spec[:at], spec[at+1:]
}

// --- type declarations ---

func (p *Parser) parseTypeDecl() ast.Stmt {
	tok := p.advance() // type
	nameTok := p.expect(token.IDENT)
	typeParams := p.parseTypeParams()
	switch {
	case p.cur.Type == token.ASSIGN:
		p.advance()
		original := p.parseType()
		p.consumeTerminator()
		return &ast.BreedStmt{Token: tok, Name: nameTok.Literal, TypeParams: typeParams, Original: original}
	case p.curWord("struct") && p.peekPastNewlines(1) == token.LBRACE:
		p.advance()
		stmt := p.parseStructBody(tok, nameTok.Literal)
		if ks, ok := stmt.(*ast.KittyStmt); ok {
			ks.TypeParams = typeParams
		}
		return stmt
	case p.curWord("interface") && p.peekPastNewlines(1) == token.LBRACE:
		p.advance()
		p.errorf(tok.Pos, "%s", parser.RetiredInterfaceMessage("fn(T) R"))
		p.skipBraces()
		return nil
	default:
		wrapped := p.parseType()
		p.consumeTerminator()
		return &ast.CollarStmt{Token: tok, Name: nameTok.Literal, Wrapped: wrapped}
	}
}

// peekPastNewlines answers the type of the first token from n places on that
// is not a line break.
func (p *Parser) peekPastNewlines(n int) token.TokenType {
	for ; ; n++ {
		if t := p.peekAt(n).Type; t != token.NEWLINE {
			return t
		}
	}
}

// parseStructBody reads a struct's fields — `name type`, separated by commas
// or line breaks — or, when the first entry is a name with no type after it,
// the variants of a sum type.
func (p *Parser) parseStructBody(tok token.Token, typeName string) ast.Stmt {
	p.skipNewlines()
	p.expect(token.LBRACE)
	p.skipNewlines()
	// A lowercase name followed by a parenthesis is a field of a tuple type;
	// variants are capitalised.
	tupleField := p.peek().Type == token.LPAREN && !isCapitalised(p.cur.Literal)
	if p.cur.Type == token.IDENT && !startsType(p.peek().Type) && p.peek().Type != token.STAR && !tupleField {
		return &ast.KittyStmt{Token: tok, Name: typeName, Variants: p.parseVariants()}
	}
	var fields []ast.KittyField
	for p.cur.Type != token.RBRACE && p.cur.Type != token.EOF {
		fieldName := p.expect(token.IDENT)
		fields = append(fields, ast.KittyField{Name: fieldName.Literal, TypeAnn: p.parseValueType()})
		p.skipNewlines()
		if p.cur.Type == token.COMMA {
			p.advance()
			p.skipNewlines()
		}
	}
	p.expect(token.RBRACE)
	return &ast.KittyStmt{Token: tok, Name: typeName, Fields: fields}
}

// atPointerBinding reports whether `name *Type :=` is ahead: a binding whose
// type is written as a pointer, which is said to be refused. A * between two
// names is otherwise a product, so the := is what tells the two apart.
func (p *Parser) atPointerBinding() bool {
	return p.peek().Type == token.STAR && p.peekAt(2).Type == token.IDENT && p.peekAt(3).Type == token.DEFINE
}

// startsType reports whether a token can open a type.
func startsType(t token.TokenType) bool {
	return t == token.IDENT || t == token.FUNC
}

func (p *Parser) parseVariants() []ast.KittyVariant {
	var variants []ast.KittyVariant
	for p.cur.Type != token.RBRACE && p.cur.Type != token.EOF {
		vname := p.expect(token.IDENT)
		v := ast.KittyVariant{Token: vname, Name: vname.Literal}
		if p.cur.Type == token.LPAREN {
			p.advance()
			p.skipNewlines()
			for p.cur.Type != token.RPAREN && p.cur.Type != token.EOF {
				fieldName := p.expect(token.IDENT)
				var typeAnn ast.TypeExpr
				if !p.curIs(token.COMMA, token.RPAREN, token.NEWLINE) {
					typeAnn = p.parseValueType()
				}
				v.Fields = append(v.Fields, ast.KittyField{Name: fieldName.Literal, TypeAnn: typeAnn})
				p.skipNewlines()
				if p.cur.Type != token.COMMA {
					break
				}
				p.advance()
				p.skipNewlines()
			}
			p.expect(token.RPAREN)
		}
		variants = append(variants, v)
		p.skipNewlines()
		if p.cur.Type == token.COMMA {
			p.advance()
			p.skipNewlines()
		}
	}
	p.expect(token.RBRACE)
	return variants
}

// skipBraces reads a braced body and drops it, so that the error the parser
// has given for the construct it belongs to is the only one.
func (p *Parser) skipBraces() {
	p.skipNewlines()
	p.expect(token.LBRACE)
	for depth := 1; depth > 0 && p.cur.Type != token.EOF; p.advance() {
		switch p.cur.Type {
		case token.LBRACE:
			depth++
		case token.RBRACE:
			depth--
		}
	}
}

// --- types ---

// basicTypes are the predeclared type names, by the name the shared AST gives
// each: Whisker's List and Dict are meow's litter and basket.
// There is one integer type and one floating-point type: int8, uint64, byte,
// rune, float32, float64 and the like are not names of anything, and the
// checker says what to write instead.
var basicTypes = map[string]string{
	"Int":    "int",
	"Float":  "float",
	"UInt":   "uint",
	"String": "string",
	"Bool":   "bool",
	"List":   "litter",
	"Dict":   "basket",
	"Unit":   "unit",
}

// lowercaseTypes are the spellings the built-in types had before they were
// PascalCase, each with the name to write now. They are refused, not read.
var lowercaseTypes = map[string]string{
	"int":    "Int",
	"float":  "Float",
	"uint":   "UInt",
	"string": "String",
	"bool":   "Bool",
	"list":   "List",
	"dict":   "Dict",
	"unit":   "Unit",
}

// parseType reads a type: a name, or a function type.
func (p *Parser) parseType() ast.TypeExpr {
	if p.cur.Type == token.STAR {
		// Said once, then the type after the * is read as if it stood alone, so
		// the rest of the declaration is still checked.
		p.errorf(p.cur.Pos, "%s", parser.PointerTypeGone)
		p.advance()
		return p.parseType()
	}
	if p.cur.Type == token.FUNC {
		return p.parseFuncType(false)
	}
	if p.atEffectMarker() {
		p.advance() // effect
		return p.parseFuncType(true)
	}
	if p.cur.Type == token.LPAREN {
		return p.parseTupleType()
	}
	tok := p.advance()
	if tok.Type != token.IDENT {
		p.errorf(tok.Pos, "expected a type but got %s", describe(tok))
		return &ast.BasicType{Token: tok, Name: tok.Literal}
	}
	return p.typeOfWord(tok, func() (string, string) {
		if p.cur.Type == token.DOT && p.peek().Type == token.IDENT {
			return p.parseTypeQualifier(tok)
		}
		return "", ""
	}, p.parseTypeArgs)
}

// typeOfWord settles the type that a word names, whether it was read as a
// type (parseType) or read as an expression and taken for a type afterwards.
// qualify reads the `.Name` parts of a Go package's type and returns what
// stands before the last dot and the last word, or empty strings when there
// are none; it is asked only where a built-in name does not decide the type.
// args reads the type arguments. Either may be nil.
func (p *Parser) typeOfWord(tok token.Token, qualify func() (string, string), args func() []ast.TypeExpr) ast.TypeExpr {
	typeArgs := func() []ast.TypeExpr {
		if args == nil {
			return nil
		}
		return args()
	}
	if basic, ok := basicTypes[tok.Literal]; ok && !p.declaredTypes[tok.Literal] {
		return &ast.BasicType{Token: tok, Name: basic, Args: typeArgs()}
	}
	if tok.Literal == "Error" && !p.declaredTypes["Error"] {
		p.errorf(tok.Pos, "%s", ErrorGone)
		return &ast.BasicType{Token: tok, Name: "any"}
	}
	if renamed, ok := lowercaseTypes[tok.Literal]; ok && !p.declaredTypes[tok.Literal] {
		p.errorf(tok.Pos, "%s is not a type: the built-in types are capitalised, so write %s", tok.Literal, renamed)
		return &ast.BasicType{Token: tok, Name: basicTypes[renamed], Args: typeArgs()}
	}
	nt := &ast.NamedType{Token: tok, Name: tok.Literal}
	if qualify != nil {
		if pkg, name := qualify(); name != "" {
			// A type a Go package declares, url.URL. It is never one of the
			// built-in or surface names, whatever its last word is.
			nt.Pkg, nt.Name = pkg, name
			nt.Args = typeArgs()
			return nt
		}
	}
	p.noteSurface(&nt.Name)
	nt.Args = typeArgs()
	return nt
}

// parseTypeQualifier reads the `.Name` parts that follow the first word of a
// type name. It returns what stands before the last dot, joined by dots, and
// the last word.
func (p *Parser) parseTypeQualifier(first token.Token) (pkg, name string) {
	name = first.Literal
	for p.cur.Type == token.DOT && p.peek().Type == token.IDENT {
		p.advance() // .
		if pkg != "" {
			pkg += "."
		}
		pkg += name
		name = p.advance().Literal
	}
	return pkg, name
}

// parseTupleType reads a tuple type, (Int, String): two or more types in
// parentheses.
func (p *Parser) parseTupleType() ast.TypeExpr {
	open := p.advance() // (
	tt := &ast.TupleTypeExpr{Token: open}
	for p.cur.Type != token.RPAREN && p.cur.Type != token.EOF {
		tt.Elems = append(tt.Elems, p.parseType())
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
	}
	p.expect(token.RPAREN)
	if len(tt.Elems) < 2 {
		p.errorf(open.Pos, "a tuple type has two or more types: Unit is the type of no value, and (T) is only T")
	}
	return tt
}

// ErrorGone is the message for the built-in error type, which no longer
// exists: a failure is a value of a type the program chooses.
const ErrorGone = "Error is gone: there is no built-in error type. Use a type of your own with a variant for each way it can fail, String for a message (Result[T, String]), or Option[T] when no reason is needed"

// noteSurface remembers a name that may be a built-in one, to be settled when
// the whole program is read.
func (p *Parser) noteSurface(name *string) {
	if slices.Contains(prelude.Surface, *name) {
		p.surface = append(p.surface, name)
	}
}

// resolveSurface gives the built-in sum types and constructors their internal
// names wherever the program wrote one without declaring a type or variant of
// that name itself.
func (p *Parser) resolveSurface(prog *ast.Program) {
	if len(p.surface) == 0 {
		return
	}
	declared := map[string]bool{}
	for _, stmt := range prog.Stmts {
		switch s := stmt.(type) {
		case *ast.KittyStmt:
			declared[s.Name] = true
			for _, v := range s.Variants {
				declared[v.Name] = true
			}
		case *ast.BreedStmt:
			declared[s.Name] = true
		case *ast.CollarStmt:
			declared[s.Name] = true
		}
	}
	for _, name := range p.surface {
		if !declared[*name] {
			*name = prelude.Internal(*name)
		}
	}
}

// parseFuncType reads `fn(T1, T2) R`; the result may be left out. effect is
// set when the `effect` marker was read before it.
func (p *Parser) parseFuncType(effect bool) ast.TypeExpr {
	tok := p.advance() // fn
	p.expect(token.LPAREN)
	var params []ast.TypeExpr
	for p.cur.Type != token.RPAREN && p.cur.Type != token.EOF {
		params = append(params, p.parseType())
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
	}
	p.expect(token.RPAREN)
	var ret ast.TypeExpr
	if startsType(p.cur.Type) || p.cur.Type == token.STAR {
		ret = p.parseResultUnion()
	}
	return &ast.FuncTypeExpr{Token: tok, Params: params, Return: ret, Effect: effect}
}

// --- expression statements ---

func (p *Parser) parseExprStmtOrAssign() ast.Stmt {
	start := p.cur
	expr := p.parseExpr(precNone)
	if p.cur.Type == token.DEFINE {
		if stmt, ok := p.coverBinding(start, expr); ok {
			return stmt
		}
	}
	if ident, ok := expr.(*ast.Ident); ok && p.cur.Type == token.ASSIGN {
		return p.parseAssign(ident.Token)
	}
	if !p.curIs(token.NEWLINE, token.EOF, token.RBRACE, token.COMMENT) {
		p.errorf(p.cur.Pos, "unexpected %s after a statement", describe(p.cur))
		p.advance()
	}
	p.consumeTerminator()
	return &ast.ExprStmt{Token: expr.(ast.Node).Pos().AsToken(), Expr: expr}
}

// --- expressions (Pratt) ---

const (
	precNone    = iota
	precCatch   // ~>
	precOr      // ||
	precAnd     // &&
	precEq      // == !=
	precCmp     // < > <= >=
	precCompose // >> <<
	precPipe    // |>
	precAdd     // + -
	precMul     // * / %
	precUnary   // ! -
)

func infixPrec(typ token.TokenType) int {
	switch typ {
	case token.TILDEARROW:
		return precCatch
	case token.OR:
		return precOr
	case token.AND:
		return precAnd
	case token.EQ, token.NEQ:
		return precEq
	case token.LT, token.GT, token.LTE, token.GTE:
		return precCmp
	case token.COMPOSE_R, token.COMPOSE_L:
		return precCompose
	case token.PIPE:
		return precPipe
	case token.PLUS, token.MINUS:
		return precAdd
	case token.STAR, token.SLASH, token.PERCENT:
		return precMul
	}
	return precNone
}

func (p *Parser) parseExpr(minPrec int) ast.Expr {
	// The levels the chain below wraps are given back with the one entered.
	outer := p.nesting.Depth()
	p.nesting.Enter(p.cur.Pos, &p.errs)
	defer p.nesting.Restore(outer)
	left := p.parsePostfix(p.parsePrefix())
	for {
		// A line that opens with |> continues the expression above it.
		if precPipe > minPrec && p.cur.Type == token.NEWLINE && p.peek().Type == token.PIPE {
			p.advance()
		}
		// catch is a contextual keyword: after an operand it was the lowest
		// precedence operator, and anywhere else it is a name like any other.
		// It is gone: what follows it is read, so that the rest of the
		// program is still checked.
		if p.curWord("catch") {
			if precCatch <= minPrec {
				return left
			}
			p.refuseCatch()
			continue
		}
		prec := infixPrec(p.cur.Type)
		if prec <= minPrec {
			return left
		}
		p.nesting.Wrap(p.cur.Pos, &p.errs)
		tok := p.advance()
		right := p.parseExpr(prec)
		switch tok.Type {
		case token.PIPE:
			// A ? after a stage is for the whole pipe so far: `x |> f?` is
			// `(x |> f)?`, where a value is piped in and its result is handled.
			stage, tries := ast.SplitTries(right)
			left = ast.WrapTries(&ast.PipeExpr{Token: tok, Left: left, Right: stage}, tries)
		case token.TILDEARROW:
			p.errorf(tok.Pos, "Whisker has no ~>, and catch is gone too: use unwrapOr(x, fallback), or match on Ok/Err")
		default:
			left = &ast.BinaryExpr{Token: tok, Op: tok.Type, Left: left, Right: right}
		}
	}
}

// refuseCatch says that catch is gone and reads what follows the word: a
// handler (a name and a block) or a default value.
func (p *Parser) refuseCatch() {
	tok := p.advance() // catch
	p.errorf(tok.Pos, "catch is gone: use unwrapOr(x, fallback), or match on Ok/Err")
	if !p.inHeader && p.cur.Type == token.IDENT && p.peek().Type == token.LBRACE {
		nameTok := p.advance()
		p.pushScope()
		p.bind(nameTok.Literal)
		p.parseBlock()
		p.popScope()
		return
	}
	p.parseExpr(precCatch)
}

// parseHeaderExpr reads the expression in the header of an if, for or match,
// where a brace after a name opens the body.
func (p *Parser) parseHeaderExpr() ast.Expr {
	outer := p.inHeader
	p.inHeader = true
	defer func() { p.inHeader = outer }()
	return p.parseExpr(precNone)
}

// parseNested reads an expression inside brackets, where a header's rule no
// longer applies.
func (p *Parser) parseNested() ast.Expr {
	outer := p.inHeader
	p.inHeader = false
	defer func() { p.inHeader = outer }()
	return p.parseExpr(precNone)
}

// predeclared constants, read as literals where nothing has taken them over.
// nil is one only so that writing it can be refused with what replaced it.
var constants = map[string]bool{"true": true, "false": true, "nil": true}

func (p *Parser) parsePrefix() ast.Expr {
	switch p.cur.Type {
	case token.INT:
		return p.parseInt()
	case token.UINT:
		tok := p.advance()
		val, err := strconv.ParseUint(strings.TrimSuffix(tok.Literal, "u"), 10, 64)
		if err != nil {
			p.errorf(tok.Pos, "%s overflows uint", tok.Literal)
		}
		return &ast.UIntLit{Token: tok, Value: val}
	case token.FLOAT:
		tok := p.advance()
		val, err := strconv.ParseFloat(tok.Literal, 64)
		if err != nil {
			p.errorf(tok.Pos, "invalid float %q", tok.Literal)
		}
		return &ast.FloatLit{Token: tok, Value: val}
	case token.STRING:
		tok := p.advance()
		val, err := unescape(tok.Literal)
		if err != nil {
			p.errorf(tok.Pos, "%s", err)
		}
		return &ast.StringLit{Token: tok, Value: val}
	case token.IDENT:
		if p.atEffectMarker() {
			p.advance() // effect
			lambda := p.parseLambda()
			lambda.(*ast.LambdaExpr).Effect = true
			return lambda
		}
		return p.parseName()
	case token.LPAREN:
		open := p.advance()
		p.skipNewlines()
		if p.cur.Type == token.RPAREN {
			// () is the unit value.
			p.advance()
			return &ast.UnitLit{Token: open}
		}
		expr := p.parseNested()
		p.skipNewlines()
		if p.cur.Type == token.COMMA {
			// (a, b) is a tuple; (a) is only grouping.
			elems := []ast.Expr{expr}
			for p.cur.Type == token.COMMA {
				p.advance()
				p.skipNewlines()
				elems = append(elems, p.parseNested())
				p.skipNewlines()
			}
			p.expect(token.RPAREN)
			return &ast.TupleLit{Token: open, Elems: elems}
		}
		p.expect(token.RPAREN)
		return expr
	case token.MINUS, token.NOT:
		tok := p.advance()
		right := p.parseExpr(precUnary)
		return &ast.UnaryExpr{Token: tok, Op: tok.Type, Right: right}
	case token.FUNC:
		return p.parseLambda()
	case token.LBRACKET:
		return p.parseListLit()
	case token.LBRACE:
		return p.parseMapLit()
	case token.MATCH:
		return p.parseMatch()
	case token.IF:
		return p.parseIf(true)
	case token.RETIRED:
		if p.cur.Literal == dialect.Whisker.ReturnWord {
			// A return written as a value, as in a match arm: the same message
			// as for the statement.
			tok := p.advance()
			p.errorf(tok.Pos, "%s", parser.RetiredReturnMessage(tok.Literal, "if/else", "match", "whisker fmt"))
			p.skipRetiredReturnValue()
			return &ast.UnitLit{Token: tok}
		}
	case token.PIPE:
		tok := p.advance()
		p.errorf(tok.Pos, "|> has nothing on its left; a chain continues across lines only when |> opens the line directly below the expression it continues")
		return &ast.UnitLit{Token: tok}
	}
	tok := p.advance()
	p.errorf(tok.Pos, "unexpected %s", describe(tok))
	return &ast.UnitLit{Token: tok}
}

// parseName reads a name: a predeclared constant, or an identifier.
func (p *Parser) parseName() ast.Expr {
	tok := p.advance()
	if p.inEnsures && tok.Literal == "result" {
		return &ast.ResultExpr{Token: tok}
	}
	if constants[tok.Literal] && !p.boundFrom(tok.Literal, 0) {
		switch tok.Literal {
		case "true":
			return &ast.BoolLit{Token: tok, Value: true}
		case "false":
			return &ast.BoolLit{Token: tok, Value: false}
		default:
			p.errorf(tok.Pos, "%s", parser.RetiredNilMessage(tok.Literal, "None", "()", "an Option"))
			return &ast.UnitLit{Token: tok}
		}
	}
	id := &ast.Ident{Token: tok, Name: tok.Literal}
	p.noteSurface(&id.Name)
	return id
}

func (p *Parser) parseInt() ast.Expr {
	tok := p.advance()
	val, err := strconv.ParseInt(tok.Literal, 10, 64)
	if err == nil {
		return &ast.IntLit{Token: tok, Value: val}
	}
	// An int is 64 bits: a literal past its range is an error, not a number
	// that wraps.
	p.errorf(tok.Pos, "%s overflows int", tok.Literal)
	return &ast.IntLit{Token: tok}
}

func (p *Parser) parseListLit() ast.Expr {
	tok := p.advance() // [
	var items []ast.Expr
	p.skipNewlines()
	for p.cur.Type != token.RBRACKET && p.cur.Type != token.EOF {
		items = append(items, p.parseNested())
		p.skipNewlines()
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
		p.skipNewlines()
	}
	p.skipNewlines()
	p.expect(token.RBRACKET)
	return &ast.ListLit{Token: tok, Items: items}
}

func (p *Parser) parseMapLit() ast.Expr {
	tok := p.advance() // {
	var keys, vals []ast.Expr
	p.skipNewlines()
	for p.cur.Type != token.RBRACE && p.cur.Type != token.EOF {
		key := p.parseNested()
		if len(keys) == 0 && p.cur.Type == token.BAR {
			// `{ u | age: 21 }` is a copy of u with a field replaced; `|` has no
			// other meaning where a value is expected.
			return p.parseUpdateRest(tok, key)
		}
		keys = append(keys, key)
		p.expect(token.COLON)
		vals = append(vals, p.parseNested())
		p.skipNewlines()
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
		p.skipNewlines()
	}
	p.skipNewlines()
	p.expect(token.RBRACE)
	return &ast.MapLit{Token: tok, Keys: keys, Vals: vals}
}

// parseUpdateRest reads the rest of `{ base | field: value, ... }`, the parser
// being at the bar.
func (p *Parser) parseUpdateRest(tok token.Token, base ast.Expr) ast.Expr {
	p.advance() // |
	var fields []ast.FieldInit
	p.skipNewlines()
	for p.cur.Type != token.RBRACE && p.cur.Type != token.EOF {
		if p.cur.Type != token.IDENT {
			p.errorf(p.cur.Pos, "expected a field name in the update, found %s", describe(p.cur))
			p.advance()
			continue
		}
		name := p.advance()
		p.expect(token.COLON)
		fields = append(fields, ast.FieldInit{Name: name.Literal, Pos: name.Pos, Value: p.parseNested()})
		p.skipNewlines()
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
		p.skipNewlines()
	}
	if len(fields) == 0 {
		p.errorf(tok.Pos, "an update replaces at least one field: { value | field: new }")
	}
	p.skipNewlines()
	p.expect(token.RBRACE)
	return &ast.UpdateExpr{Token: tok, Base: base, Fields: fields}
}

// parseTry reads a `?` after an operand. A `?` that is followed, on the same
// line, by a name or a lambda is the infix `x ? f`, where f turns the error
// into the one the function returns: a function name (a dotted one such as
// errors.wrap too), a constructor, or an fn. Any other `?` is the postfix `x?`.
// Both bind like the other postfix forms, tighter than any operator, and chain
// from the left: `a ? f ? g` is `(a ? f) ? g`.
func (p *Parser) parseTry(left ast.Expr) ast.Expr {
	tok := p.advance() // consume ?
	t := &ast.TryExpr{Token: tok, X: left}
	switch p.cur.Type {
	case token.FUNC:
		t.Map = p.parseLambda()
	case token.IDENT:
		if p.atEffectMarker() {
			t.Map = p.parsePrefix()
			break
		}
		fn := p.parseName()
		for p.cur.Type == token.DOT {
			dot := p.advance()
			var member token.Token
			if p.cur.Type != token.IDENT && p.cur.Type.IsKeyword() {
				member = p.advance()
			} else {
				member = p.expect(token.IDENT)
			}
			fn = &ast.MemberExpr{Token: dot, Object: fn, Member: member.Literal}
		}
		t.Map = fn
	}
	return t
}

// parsePostfix applies calls, subscripts, members and the postfix ?, in whatever
// order they are written.
func (p *Parser) parsePostfix(left ast.Expr) ast.Expr {
	for {
		switch p.cur.Type {
		case token.LBRACKET, token.DOT, token.LPAREN, token.QUESTION:
			p.nesting.Wrap(p.cur.Pos, &p.errs)
		}
		switch p.cur.Type {
		case token.LBRACKET:
			tok := p.advance()
			index := p.parseNested()
			var multi *pendingNode
			if p.cur.Type == token.COMMA {
				// `Result[Int, String]` is read here and taken for a type by a
				// binding; anywhere else it is the error it always was.
				multi = p.later(nil, p.cur.Pos, "expected ] but got ,")
				elems := []ast.Expr{index}
				for p.cur.Type == token.COMMA {
					p.advance()
					elems = append(elems, p.parseNested())
				}
				index = &ast.TupleLit{Token: tok, Elems: elems}
			}
			p.expect(token.RBRACKET)
			ix := &ast.IndexExpr{Token: tok, Left: left, Index: index}
			if multi != nil {
				multi.node = ix
			}
			left = ix
		case token.DOT:
			dot := p.advance()
			var member token.Token
			if p.cur.Type != token.IDENT && p.cur.Type.IsKeyword() {
				member = p.advance()
			} else {
				member = p.expect(token.IDENT)
			}
			left = &ast.MemberExpr{Token: dot, Object: left, Member: member.Literal}
		case token.LPAREN:
			tok := p.advance()
			var args []ast.Expr
			p.skipNewlines()
			for p.cur.Type != token.RPAREN && p.cur.Type != token.EOF {
				args = append(args, p.parseNested())
				p.skipNewlines()
				if p.cur.Type != token.COMMA {
					break
				}
				p.advance()
				p.skipNewlines()
			}
			p.expect(token.RPAREN)
			left = &ast.CallExpr{Token: tok, Fn: left, Args: args}
		case token.QUESTION:
			left = p.parseTry(left)
		default:
			return left
		}
	}
}

// --- match ---

func (p *Parser) parseMatch() ast.Expr {
	tok := p.advance() // match
	subject := p.parseHeaderExpr()
	p.skipNewlines()
	p.expect(token.LBRACE)
	p.skipNewlines()
	var arms []ast.MatchArm
	for p.cur.Type != token.RBRACE && p.cur.Type != token.EOF {
		p.pushScope()
		pattern := p.parsePattern()
		var guard ast.Expr
		if p.cur.Type == token.IF {
			p.advance()
			guard = p.parseNested()
		}
		p.expect(token.ARROW)
		body := p.parseArmBody()
		p.popScope()
		arms = append(arms, ast.MatchArm{Pattern: pattern, Guard: guard, Body: body})
		p.skipNewlines()
		if p.cur.Type == token.COMMA {
			p.advance()
			p.skipNewlines()
		}
	}
	p.expect(token.RBRACE)
	return &ast.MatchExpr{Token: tok, Subject: subject, Arms: arms}
}

// parseArmBody reads what an arm gives: an expression, or a block whose last
// expression is its value. A `{` after the arrow opens a block, unless what
// follows it is a dict literal: `{}`, or a string and a colon, `{ "a":`.
func (p *Parser) parseArmBody() ast.Expr {
	if p.cur.Type != token.LBRACE || p.atMapLiteral() {
		return p.parseNested()
	}
	tok := p.cur
	stmts := ast.ValueBlockAlways(p.parseBlock())
	return &ast.BlockExpr{Token: tok, Stmts: stmts}
}

// atMapLiteral reports whether the brace the parser is at opens a dict literal
// rather than a block: the next token, past line breaks, is the closing brace,
// or a string followed by a colon.
func (p *Parser) atMapLiteral() bool {
	n := 1
	for {
		t := p.peekAt(n).Type
		if t != token.NEWLINE && t != token.COMMENT {
			break
		}
		n++
	}
	switch p.peekAt(n).Type {
	case token.RBRACE:
		return true
	case token.STRING:
		return p.peekAt(n+1).Type == token.COLON
	}
	return false
}

func (p *Parser) parsePattern() ast.Pattern {
	if p.cur.Type == token.LBRACKET {
		return p.parseListPattern()
	}
	if p.cur.Type == token.LPAREN && p.peek().Type != token.RPAREN {
		return p.parseTuplePattern()
	}
	if p.curWord("_") {
		return &ast.WildcardPattern{Token: p.advance()}
	}
	if p.cur.Type == token.IDENT && p.peek().Type == token.LPAREN && isCapitalised(p.cur.Literal) {
		return p.parseConstructorPattern()
	}
	expr := p.parsePostfix(p.parsePrefix())
	if p.cur.Type == token.DOTDOT {
		tok := p.advance()
		high := p.parsePostfix(p.parsePrefix())
		return &ast.RangePattern{Token: tok, Low: expr, High: high}
	}
	return &ast.LiteralPattern{Token: expr.(ast.Node).Pos().AsToken(), Value: expr}
}

func isCapitalised(name string) bool {
	return name != "" && name[0] >= 'A' && name[0] <= 'Z'
}

func (p *Parser) parseConstructorPattern() ast.Pattern {
	nameTok := p.advance()
	p.expect(token.LPAREN)
	var args []ast.Pattern
	p.skipNewlines()
	for p.cur.Type != token.RPAREN && p.cur.Type != token.EOF {
		args = append(args, p.parseSubPattern())
		p.skipNewlines()
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
		p.skipNewlines()
	}
	p.expect(token.RPAREN)
	cp := &ast.ConstructorPattern{Token: nameTok, Name: nameTok.Literal, Args: args}
	p.noteSurface(&cp.Name)
	return cp
}

// parseSubPattern reads a pattern in a field of a constructor pattern, where a
// lower-case name binds the field.
func (p *Parser) parseSubPattern() ast.Pattern {
	if p.cur.Type == token.IDENT && p.cur.Literal != "_" && !isCapitalised(p.cur.Literal) &&
		p.peek().Type != token.LPAREN && p.peek().Type != token.DOT && p.peek().Type != token.LBRACKET {
		tok := p.advance()
		p.bind(tok.Literal)
		return &ast.BindPattern{Token: tok, Name: tok.Literal}
	}
	return p.parsePattern()
}

// --- strings ---

var escapes = map[rune]rune{
	'n':  '\n',
	't':  '\t',
	'r':  '\r',
	'"':  '"',
	'\\': '\\',
}

func unescape(lit string) (string, error) {
	if !strings.ContainsRune(lit, '\\') {
		return lit, nil
	}
	var b strings.Builder
	runes := []rune(lit)
	for i := 0; i < len(runes); i++ {
		if runes[i] != '\\' {
			b.WriteRune(runes[i])
			continue
		}
		if i+1 >= len(runes) {
			return b.String(), fmt.Errorf("string ends with a lone backslash")
		}
		i++
		r, ok := escapes[runes[i]]
		if !ok {
			return b.String(), fmt.Errorf("unknown escape \\%c in string", runes[i])
		}
		b.WriteRune(r)
	}
	return b.String(), nil
}

// goPackageName reads the name a Go import path is known by — its last
// element, past a major-version suffix — when that is a name Whisker can
// write.
func goPackageName(path string) string {
	parts := strings.Split(path, "/")
	last := len(parts) - 1
	if last > 0 && len(parts[last]) > 1 && parts[last][0] == 'v' && strings.Trim(parts[last][1:], "0123456789") == "" && parts[last] != "v0" && parts[last] != "v1" {
		last--
	}
	name := parts[last]
	if name == "" || dialect.Whisker.Lookup(name) != token.IDENT {
		return ""
	}
	for i, r := range name {
		ok := r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (i > 0 && r >= '0' && r <= '9')
		if !ok {
			return ""
		}
	}
	return name
}

// parseTuplePattern reads (p1, p2, ...): a tuple taken apart element by
// element. Each element is read as a field of a constructor is, so a
// lower-case name binds it.
func (p *Parser) parseTuplePattern() ast.Pattern {
	open := p.advance() // (
	tp := &ast.TuplePattern{Token: open}
	p.skipNewlines()
	for p.cur.Type != token.RPAREN && p.cur.Type != token.EOF {
		tp.Elems = append(tp.Elems, p.parseSubPattern())
		p.skipNewlines()
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
		p.skipNewlines()
	}
	p.expect(token.RPAREN)
	if len(tp.Elems) < 2 {
		p.errorf(open.Pos, "%s", parser.TuplePatternSize)
	}
	return tp
}

// parseListPattern reads [p1, p2, ..rest]: the elements by position and, last,
// an optional rest that takes the elements after them. A rest nobody reads is
// written .._. Each element is read as a field of a constructor is, so a
// lower-case name binds it.
func (p *Parser) parseListPattern() ast.Pattern {
	open := p.advance() // [
	lp := &ast.ListPattern{Token: open}
	p.skipNewlines()
	for p.cur.Type != token.RBRACKET && p.cur.Type != token.EOF {
		if p.cur.Type == token.DOTDOT {
			dots := p.advance()
			rest := p.parseRestPattern(dots)
			if lp.Rest != nil {
				p.errorf(dots.Pos, "a list pattern can have only one rest")
			} else {
				lp.Rest = rest
			}
		} else {
			elem := p.parseSubPattern()
			if lp.Rest != nil {
				p.errorf(elem.Pos(), "the rest of a list pattern must come last: nothing can follow ..")
			} else {
				lp.Elems = append(lp.Elems, elem)
			}
		}
		p.skipNewlines()
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
		p.skipNewlines()
	}
	p.expect(token.RBRACKET)
	return lp
}

// parseRestPattern reads what follows the .. of a list pattern: a name that
// takes the remaining elements, or _ when they are not wanted.
func (p *Parser) parseRestPattern(dots token.Token) ast.Pattern {
	if p.cur.Type != token.IDENT || isCapitalised(p.cur.Literal) {
		p.errorf(dots.Pos, "expected a name or _ after .. in a list pattern")
		if p.cur.Type != token.COMMA && p.cur.Type != token.RBRACKET && p.cur.Type != token.EOF {
			p.advance() // skip what is not a name, so the pattern can go on
		}
		return &ast.WildcardPattern{Token: dots}
	}
	tok := p.advance()
	if tok.Literal == "_" {
		return &ast.WildcardPattern{Token: tok}
	}
	p.bind(tok.Literal)
	return &ast.BindPattern{Token: tok, Name: tok.Literal}
}
