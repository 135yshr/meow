package parser

import (
	"fmt"
	"iter"
	"slices"
	"strconv"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/token"
)

// tokenName is how an error names a token type: as meow has always named it.
// This parser reads the meow dialect; Whisker has a parser of its own.
func tokenName(t token.TokenType) string {
	return dialect.Meow.TokenName(t)
}

// Parser produces an AST from a token stream.
type Parser struct {
	next func() (token.Token, bool)
	stop func()
	cur  token.Token
	peek token.Token
	// ahead holds the tokens read past peek, for the few places that look
	// further than one token on.
	ahead []token.Token
	errs  []*ParseError
	// inEnsures is set while a vow clause is read: prey, the returned value,
	// means something only there.
	inEnsures bool
	// inContract is set while a beg or vow clause is read: the brace after
	// `x ~> name` there opens the function's body, so it is a default value.
	// Brackets inside the clause clear it.
	inContract bool
	// spelledOld holds the uses of Option, Result, Some, None, Ok and Err as
	// plain names, which meow no longer reads as the built-in ones (it writes
	// hunt, landing, caught, missed, landed and tumbled). Unless the program
	// declares a name of its own, each is an error that names the word to write.
	spelledOld []token.Token
	// lastRead is the type of the token read from the stream before the one
	// being read.
	lastRead token.TokenType
	// nesting is how many expressions and blocks are being read, one inside
	// another; see enterNesting.
	nesting Nesting
}

// predeclaredName is the name the shared AST gives each of the reserved words
// for the built-in sum types and their constructors.
//
// They are the internal names (prelude.Option, ...), not Option and Result:
// a program may declare a type of either name, and hunt is still the built-in
// one.
var predeclaredName = map[token.TokenType]string{
	token.TYPE_OPTION: prelude.Option,
	token.TYPE_RESULT: prelude.Result,
	token.SOME:        prelude.Some,
	token.NONE:        prelude.None,
	token.OK:          prelude.Ok,
	token.ERR:         prelude.Err,
}

// catWord is the word meow writes for a name the AST gives a built-in sum type
// or constructor.
var catWord = map[string]string{
	"Option": "hunt",
	"Result": "landing",
	"Some":   "caught",
	"None":   "missed",
	"Ok":     "landed",
	"Err":    "tumbled",
}

// New creates a parser from an iter.Seq of tokens.
func New(tokens iter.Seq[token.Token]) *Parser {
	next, stop := iter.Pull(tokens)
	p := &Parser{next: next, stop: stop}
	p.advance()
	p.advance()
	return p
}

func (p *Parser) advance() token.Token {
	prev := p.cur
	p.cur = p.peek
	if len(p.ahead) > 0 {
		p.peek = p.ahead[0]
		p.ahead = p.ahead[1:]
		return prev
	}
	p.peek = p.read()
	return prev
}

// read takes the next token from the stream, or EOF at its end.
func (p *Parser) read() token.Token {
	if tok, ok := p.next(); ok {
		// hunt, caught and the rest are the one Option, Some, ... that
		// every dialect shares: from here on they are those names.
		if name, ok := predeclaredName[tok.Type]; ok {
			tok.Type = token.IDENT
			// A member is read as it is written: env.hunt is a function of
			// the env package, not the Option.
			if p.lastRead != token.DOT {
				tok.Literal = name
			}
		} else if tok.Type == token.IDENT && p.lastRead != token.DOT {
			if _, old := catWord[tok.Literal]; old {
				p.spelledOld = append(p.spelledOld, tok)
			}
		}
		p.lastRead = tok.Type
		return tok
	}
	return token.Token{Type: token.EOF}
}

// peekAt answers the token n places past the current one, reading ahead as far
// as it must.
func (p *Parser) peekAt(n int) token.Token {
	if n <= 1 {
		return p.peek
	}
	for len(p.ahead) < n-1 {
		p.ahead = append(p.ahead, p.read())
	}
	return p.ahead[n-2]
}

func (p *Parser) curIs(types ...token.TokenType) bool {
	return slices.Contains(types, p.cur.Type)
}

func (p *Parser) expect(typ token.TokenType) token.Token {
	if p.cur.Type != typ {
		p.errs = append(p.errs, newError(p.cur.Pos, "expected %s but got %s (%q)", tokenName(typ), tokenName(p.cur.Type), p.cur.Literal))
	}
	return p.advance()
}

func (p *Parser) skipNewlines() {
	for p.cur.Type == token.NEWLINE || p.cur.Type == token.COMMENT {
		p.advance()
	}
}

// Parse parses the token stream into a Program AST.
func (p *Parser) Parse() (prog *ast.Program, errs []*ParseError) {
	defer p.stop()
	defer func() {
		if RecoverNesting(recover()) {
			prog, errs = nil, p.errs
		}
	}()
	prog = &ast.Program{}
	p.skipNewlines()
	for p.cur.Type != token.EOF {
		stmt := p.parseStmt()
		if stmt != nil {
			prog.Stmts = append(prog.Stmts, stmt)
		}
		p.skipNewlines()
	}
	p.refuseOldSumNames(prog)
	if len(p.errs) > 0 {
		return nil, p.errs
	}
	return prog, nil
}

// refuseOldSumNames refuses Option, Result, Some, None, Ok and Err written as
// the built-in ones, and names the cat word for each. A program that declares
// a type or variant of the name has its own, and keeps it.
func (p *Parser) refuseOldSumNames(prog *ast.Program) {
	if len(p.spelledOld) == 0 {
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
	for _, tok := range p.spelledOld {
		if declared[tok.Literal] {
			continue
		}
		p.errs = append(p.errs, newError(tok.Pos, "%s is gone: write %s", tok.Literal, catWord[tok.Literal]))
	}
}

func (p *Parser) parseStmt() ast.Stmt {
	switch p.cur.Type {
	case token.LET:
		return p.parseVarStmt()
	case token.FUNC:
		return p.parseFuncStmt()
	case token.EFFECT:
		// `pounce meow` declares a function; `pounce paw(...) { ... }` is a
		// lambda, which is an expression like any other.
		if p.peek.Type == token.FUNC {
			return p.parseEffectFuncStmt()
		}
		return p.parseExprStmtOrAssign()
	case token.RETURN:
		return p.parseReturnStmt()
	case token.IF:
		return p.parseIfStmt()
	case token.RETIRED:
		if p.cur.Literal == "catnap" {
			return p.parseExprStmtOrAssign()
		}
		return p.parseRetiredStmt()
	case token.IMPORT:
		return p.parseFetchStmt()
	case token.STRUCT:
		return p.parseKittyStmt()
	case token.ALIAS:
		return p.parseBreedStmt()
	case token.NEWTYPE:
		return p.parseCollarStmt()
	default:
		return p.parseExprStmtOrAssign()
	}
}

func (p *Parser) parseVarStmt() ast.Stmt {
	tok := p.advance() // consume nyan
	if p.cur.Type == token.LPAREN {
		return p.parseDestructStmt(tok)
	}
	name := p.expect(token.IDENT)
	var typeAnn ast.TypeExpr
	if p.isTypeToken() {
		typeAnn = p.parseValueTypeExpr()
	}
	p.expect(token.ASSIGN)
	value := p.parseExpr(0)
	p.consumeTerminator()
	return &ast.VarStmt{Token: tok, Name: name.Literal, TypeAnn: typeAnn, Value: value}
}

// parseDestructStmt reads the rest of `nyan (a, b) = value`, a binding that
// takes a tuple apart. Its pattern is irrefutable: names, _ and nested tuples.
func (p *Parser) parseDestructStmt(tok token.Token) ast.Stmt {
	pat := p.parseBindingPattern()
	p.expect(token.ASSIGN)
	value := p.parseExpr(0)
	p.consumeTerminator()
	tp, ok := pat.(*ast.TuplePattern)
	if !ok {
		// Already said; keep the statement a binding of something so the rest
		// of the program is still read.
		return &ast.ExprStmt{Token: tok, Expr: value}
	}
	return &ast.DestructStmt{Token: tok, Pattern: tp, Value: value}
}

// BindingPatternMessage is the error for a pattern in a binding that could
// fail to match: a binding must always succeed, so it takes names, _ and
// tuples of them only, and the rest is peek's work.
const BindingPatternMessage = "a binding takes only names, _ and tuples of them, because it has to match every value; to take any other shape apart, use peek"

// parseBindingPattern reads the pattern of a binding: a name, _, or a tuple of
// those, nested as deep as it is written. Anything else is refused with
// BindingPatternMessage and read past, so that one mistake is one error.
func (p *Parser) parseBindingPattern() ast.Pattern {
	switch {
	case p.cur.Type == token.LPAREN:
		open := p.advance()
		tp := &ast.TuplePattern{Token: open}
		p.skipNewlines()
		for p.cur.Type != token.RPAREN && p.cur.Type != token.EOF {
			tp.Elems = append(tp.Elems, p.parseBindingPattern())
			p.skipNewlines()
			if p.cur.Type != token.COMMA {
				break
			}
			p.advance()
			p.skipNewlines()
		}
		p.expect(token.RPAREN)
		if len(tp.Elems) < 2 {
			p.errs = append(p.errs, newError(open.Pos, "%s", TuplePatternSize))
		}
		return tp
	case p.cur.Type == token.IDENT && p.cur.Literal == "_":
		return &ast.WildcardPattern{Token: p.advance()}
	case p.cur.Type == token.IDENT && !isCapitalised(p.cur.Literal) && p.peek.Type != token.LPAREN && p.peek.Type != token.DOT && p.peek.Type != token.LBRACKET:
		tok := p.advance()
		return &ast.BindPattern{Token: tok, Name: tok.Literal}
	}
	pos := p.cur.Pos
	p.errs = append(p.errs, newError(pos, "%s", BindingPatternMessage))
	// Read the pattern as a match arm would, to get past it.
	return p.parsePattern()
}

// TuplePatternSize is the error for a tuple, or a tuple pattern, of fewer than
// two elements: () is unit and (a) is only grouping, so there is no tuple of
// none or of one.
const TuplePatternSize = "a tuple has two or more elements: () is unit and (a) is only grouping"

func (p *Parser) parseFuncStmt() *ast.FuncStmt {
	tok := p.advance() // consume meow
	name := p.expect(token.IDENT)
	typeParams := p.parseTypeParams()
	p.expect(token.LPAREN)
	params := p.parseTypedParamList()
	p.expect(token.RPAREN)
	var returnType ast.TypeExpr
	if p.isTypeToken() {
		returnType = p.parseResultTypeExpr()
	}
	requires, ensures := p.parseContracts()
	body := ast.ImplicitReturn(returnType, p.parseBlock())
	return &ast.FuncStmt{Token: tok, Name: name.Literal, TypeParams: typeParams, Params: params, ReturnType: returnType, Body: body,
		Requires: requires, Ensures: ensures}
}

// parseTypeParams reads the type parameters of a declaration, `[A, B]` or
// `[T ordered]`, when a bracket follows the name; none otherwise. The words
// comparable and ordered are constraints only here.
func (p *Parser) parseTypeParams() []ast.TypeParam {
	if p.cur.Type != token.LBRACKET {
		return nil
	}
	p.advance() // consume [
	var params []ast.TypeParam
	for p.cur.Type != token.RBRACKET && p.cur.Type != token.EOF {
		name := p.expect(token.IDENT)
		tp := ast.TypeParam{Name: name.Literal, Pos: name.Pos}
		if p.cur.Type == token.IDENT {
			c := p.advance()
			if c.Literal != "comparable" && c.Literal != "ordered" {
				p.errs = append(p.errs, newError(c.Pos, "unknown constraint %q: a type parameter can be comparable or ordered", c.Literal))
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
		p.errs = append(p.errs, newError(p.cur.Pos, "expected a type parameter between [ and ]"))
	}
	return params
}

// parseTypeArgs reads the type arguments after a type's name, `[int, string]`,
// when a bracket follows it.
func (p *Parser) parseTypeArgs() []ast.TypeExpr {
	if p.cur.Type != token.LBRACKET {
		return nil
	}
	p.advance() // consume [
	var args []ast.TypeExpr
	for p.cur.Type != token.RBRACKET && p.cur.Type != token.EOF {
		args = append(args, p.parseTypeExpr())
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
	}
	p.expect(token.RBRACKET)
	return args
}

// parseContracts reads the contract clauses between a signature and its body:
// any number of `beg <expr>` (a precondition) and `vow <expr>` (a
// postcondition), each on a line of its own or all on one, kept in the order
// they were written.
func (p *Parser) parseContracts() (requires, ensures []ast.Expr) {
	// The body's brace may be on a line of its own, so line breaks before the
	// first clause are skipped here; parseBlock would skip them anyway.
	p.skipNewlines()
	for p.cur.Type == token.REQUIRES || p.cur.Type == token.ENSURES {
		tok := p.advance()
		expr := p.parseContractExpr(tok)
		if expr == nil {
			continue
		}
		if tok.Type == token.REQUIRES {
			requires = append(requires, expr)
		} else {
			ensures = append(ensures, expr)
		}
		p.skipNewlines()
	}
	return requires, ensures
}

// parseContractExpr reads the expression of one clause, whose keyword has just
// been consumed. It returns nil, after saying so, when there is none.
func (p *Parser) parseContractExpr(kw token.Token) ast.Expr {
	if p.curIs(token.NEWLINE, token.LBRACE, token.EOF, token.REQUIRES, token.ENSURES) {
		p.errs = append(p.errs, newError(kw.Pos, "expected an expression after %s", tokenName(kw.Type)))
		p.skipNewlines()
		return nil
	}
	prev := p.inEnsures
	p.inEnsures = kw.Type == token.ENSURES
	outer := p.inContract
	p.inContract = true
	defer func() { p.inEnsures, p.inContract = prev, outer }()
	return p.parseExpr(0)
}

// parseEffectFuncStmt reads `pounce meow name(...) { ... }`: a function that
// may have side effects.
func (p *Parser) parseEffectFuncStmt() *ast.FuncStmt {
	p.advance() // consume pounce
	fn := p.parseFuncStmt()
	fn.Effect = true
	return fn
}

func (p *Parser) parseTypedParamList() []ast.Param {
	var params []ast.Param
	if p.cur.Type == token.RPAREN {
		return params
	}
	params = append(params, p.parseParam())
	for p.cur.Type == token.COMMA {
		p.advance()
		params = append(params, p.parseParam())
	}
	// Go-style grouped type propagation: right-to-left
	// e.g. (a, b int, c, d string) → a:int, b:int, c:string, d:string
	var lastType ast.TypeExpr
	for i := len(params) - 1; i >= 0; i-- {
		if params[i].TypeAnn != nil {
			lastType = params[i].TypeAnn
		} else if lastType != nil {
			params[i].TypeAnn = lastType
		}
	}
	return params
}

func (p *Parser) parseParam() ast.Param {
	name := p.expect(token.IDENT)
	var typeAnn ast.TypeExpr
	if p.isTypeToken() {
		typeAnn = p.parseValueTypeExpr()
	}
	return ast.Param{Name: name.Literal, TypeAnn: typeAnn, Pos: name.Pos}
}

// PointerTypeGone is said of a type written with a leading *. A Go pointer to
// a number or text reaches a program as a value of its own, which the program
// never writes the type of.
const PointerTypeGone = "a pointer type cannot be written: a Go pointer is a value, and what it points at is taken out with .deref()"

func (p *Parser) parseTypeExpr() ast.TypeExpr {
	if p.cur.Type == token.STAR {
		// Said once, then the type after the * is read as if it stood alone, so
		// the rest of the declaration is still checked.
		p.errs = append(p.errs, newError(p.cur.Pos, "%s", PointerTypeGone))
		p.advance()
		return p.parseTypeExpr()
	}
	if p.cur.Type == token.LAMBDA {
		return p.parseFuncTypeExpr(false)
	}
	if p.cur.Type == token.EFFECT {
		p.advance() // consume pounce
		if p.cur.Type != token.LAMBDA {
			p.errs = append(p.errs, newError(p.cur.Pos, "expected paw after pounce in a type but got %s", tokenName(p.cur.Type)))
			return &ast.BasicType{Token: p.cur, Name: p.cur.Literal}
		}
		return p.parseFuncTypeExpr(true)
	}
	if p.cur.Type == token.LPAREN {
		return p.parseTupleTypeExpr()
	}
	tok := p.advance()
	var name string
	switch tok.Type {
	case token.TYPE_INT:
		name = "int"
	case token.TYPE_FLOAT:
		name = "float"
	case token.TYPE_UINT:
		name = "uint"
	case token.TYPE_STRING:
		name = "string"
	case token.TYPE_BOOL:
		name = "bool"
	case token.TYPE_ERROR:
		p.errs = append(p.errs, newError(tok.Pos, "%s", FurballGone))
		return &ast.BasicType{Token: tok, Name: "any"}
	case token.TYPE_LIST:
		name = "litter"
	case token.TYPE_MAP:
		name = "basket"
	case token.TYPE_UNIT:
		name = "unit"
	case token.IDENT:
		pkg, typeName := p.parseTypeQualifier(tok)
		return &ast.NamedType{Token: tok, Pkg: pkg, Name: typeName, Args: p.parseTypeArgs()}
	default:
		p.errs = append(p.errs, newError(tok.Pos, "expected type, got %s (%q)", tokenName(tok.Type), tok.Literal))
		return &ast.BasicType{Token: tok, Name: tok.Literal}
	}
	return &ast.BasicType{Token: tok, Name: name, Args: p.parseTypeArgs()}
}

// parseTypeQualifier reads the `.Name` parts that follow the first word of a
// type name, which a type of a Go package has: `url.URL`. It returns what
// stands before the last dot, joined by dots, and the last word.
func (p *Parser) parseTypeQualifier(first token.Token) (pkg, name string) {
	name = first.Literal
	for p.cur.Type == token.DOT && p.peek.Type == token.IDENT {
		p.advance() // consume .
		if pkg != "" {
			pkg += "."
		}
		pkg += name
		name = p.advance().Literal
	}
	return pkg, name
}

// parseTupleTypeExpr reads a tuple type, (int, string): two or more types in
// parentheses.
func (p *Parser) parseTupleTypeExpr() ast.TypeExpr {
	open := p.advance() // consume (
	tt := &ast.TupleTypeExpr{Token: open}
	for p.cur.Type != token.RPAREN && p.cur.Type != token.EOF {
		tt.Elems = append(tt.Elems, p.parseTypeExpr())
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
	}
	p.expect(token.RPAREN)
	if len(tt.Elems) < 2 {
		p.errs = append(p.errs, newError(open.Pos, "a tuple type has two or more types: unit is the type of no value, and (T) is only T"))
	}
	return tt
}

// FurballGone is the message for the built-in error type, which no longer
// exists: a failure is a value of a type the program chooses.
const FurballGone = "furball is gone: there is no built-in error type. Use a kitty of your own with a variant for each way it can fail, string for a message (landing[T, string]), or hunt[T] when no reason is needed"

// parseValueTypeExpr reads the type of a binding, a parameter or a field. A |
// after it is the removed `T | furball`, which is said and read past.
func (p *Parser) parseValueTypeExpr() ast.TypeExpr {
	value := p.parseTypeExpr()
	p.refuseUnion()
	return value
}

// refuseUnion reads past a `| furball` that follows a type, saying that it is
// gone.
func (p *Parser) refuseUnion() {
	if p.cur.Type != token.BAR {
		return
	}
	bar := p.advance()
	p.errs = append(p.errs, newError(bar.Pos, "T | furball is gone: write landing[T, E] with an error type of your own (landing[unit, E] for a function with no value), or hunt[T] when no reason is needed"))
	for {
		p.parseTypeExpr()
		if p.cur.Type != token.BAR {
			break
		}
		p.advance()
	}
}

// parseResultTypeExpr reads the type a function declares as its result. The
// result type of v0.4x, `int | furball`, is gone: it is read (so that one error
// is said and the rest of the program is still checked) and refused with the
// spelling that replaces it.
func (p *Parser) parseResultTypeExpr() ast.TypeExpr {
	value := p.parseTypeExpr()
	if p.cur.Type != token.BAR {
		return value
	}
	p.refuseUnion()
	return value
}

// parseFuncTypeExpr reads a function type: paw, the parameter types in
// parentheses, and the return type when one follows.
//
//	paw(int) int
//	paw(string, paw(int) bool) litter
//	paw()
//
// A function type that may have side effects is written with pounce before
// it: pounce paw(string).
func (p *Parser) parseFuncTypeExpr(effect bool) ast.TypeExpr {
	tok := p.advance() // consume paw
	p.expect(token.LPAREN)
	var params []ast.TypeExpr
	for p.cur.Type != token.RPAREN && p.cur.Type != token.EOF {
		params = append(params, p.parseTypeExpr())
		if p.cur.Type != token.COMMA {
			break
		}
		p.advance()
	}
	p.expect(token.RPAREN)
	var ret ast.TypeExpr
	if p.isReturnTypeToken() {
		ret = p.parseResultTypeExpr()
	}
	return &ast.FuncTypeExpr{Token: tok, Params: params, Return: ret, Effect: effect}
}

// isReturnTypeToken reports whether a function type's return type follows
// its closing parenthesis. Nothing else can stand directly there: whatever
// comes after a type in a parameter list, a field or a binding is set off by a
// comma, a newline, `=` or `{`. So a type keyword, paw or a name right after
// the parenthesis is the return type, whatever follows it — including the `}`
// that closes a kitty, as in `kitty Handler { run: paw() Result }`.
func (p *Parser) isReturnTypeToken() bool {
	switch p.cur.Type {
	case token.TYPE_INT, token.TYPE_FLOAT, token.TYPE_UINT, token.TYPE_STRING, token.TYPE_BOOL,
		token.TYPE_ERROR, token.TYPE_LIST, token.TYPE_MAP, token.TYPE_UNIT, token.LAMBDA, token.EFFECT, token.IDENT, token.LPAREN:
		return true
	}
	return false
}

func (p *Parser) isTypeToken() bool {
	switch p.cur.Type {
	case token.TYPE_INT, token.TYPE_FLOAT, token.TYPE_UINT, token.TYPE_STRING, token.TYPE_BOOL,
		token.TYPE_ERROR, token.TYPE_LIST, token.TYPE_MAP, token.TYPE_UNIT, token.LAMBDA, token.EFFECT, token.LPAREN,
		token.STAR:
		return true
	case token.IDENT:
		// An IDENT is a type name only when it's followed by something that
		// indicates it's a type annotation (= for assignment, , for param list,
		// ) for closing params, { for function body).
		switch p.peek.Type {
		case token.ASSIGN, token.COMMA, token.RPAREN, token.LBRACE, token.NEWLINE, token.BAR, token.LBRACKET, token.DOT:
			return true
		}
	}
	return false
}

func (p *Parser) parseBlock() []ast.Stmt {
	p.nesting.Enter(p.cur.Pos, &p.errs)
	defer p.nesting.Leave()
	p.skipNewlines()
	p.expect(token.LBRACE)
	outer := p.inContract
	p.inContract = false
	defer func() { p.inContract = outer }()
	p.skipNewlines()
	var stmts []ast.Stmt
	for p.cur.Type != token.RBRACE && p.cur.Type != token.EOF {
		stmt := p.parseStmt()
		if stmt != nil {
			stmts = append(stmts, stmt)
		}
		p.skipNewlines()
	}
	p.expect(token.RBRACE)
	return stmts
}

func (p *Parser) parseReturnStmt() ast.Stmt {
	// Only a formatter reading an old source gets here: the dialect's own
	// tables make the word RETIRED (parseRetiredStmt).
	tok := p.advance() // consume bring
	var value ast.Expr
	if !p.curIs(token.NEWLINE, token.RBRACE, token.EOF) {
		value = p.parseExpr(0)
	}
	p.consumeTerminator()
	return ast.ReturnOfIf(&ast.ReturnStmt{Token: tok, Value: value})
}

func (p *Parser) parseIfStmt() *ast.IfStmt {
	return p.parseIf(false)
}

// parseIfExpr reads a sniff where a value is wanted. Its branches are blocks
// that give their last expression, and it takes a scratch only on the line
// the branch closes on or the next, since a line break past a value ends it.
func (p *Parser) parseIfExpr() ast.Expr {
	return p.parseIf(true)
}

func (p *Parser) parseIf(value bool) *ast.IfStmt {
	tok := p.advance() // consume sniff
	p.expect(token.LPAREN)
	cond := p.parseExpr(0)
	p.expect(token.RPAREN)
	body := p.parseBlock()
	var elseBody []ast.Stmt
	if value {
		if p.cur.Type == token.NEWLINE && p.peek.Type == token.ELSE {
			p.advance()
		}
	} else {
		p.skipNewlines()
	}
	if p.cur.Type == token.ELSE {
		p.advance()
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

// skipRetiredReturnValue reads the value written after a retired bring, a
// lambda's braces included, so that the one message is the only one. A bring
// with nothing after it, as in a peek arm's last line, reads nothing.
func (p *Parser) skipRetiredReturnValue() {
	if !p.curIs(token.NEWLINE, token.RBRACE, token.EOF, token.COMMENT, token.COMMA, token.RPAREN, token.RBRACKET) {
		p.parseExpr(0)
	}
}

// parseRetiredStmt refuses a statement that begins with a word whose construct
// was removed. The word stays reserved, so that a loop written the old way is
// told what to write now rather than failing on a name it never meant. The
// rest of the statement, a braced body included, is dropped so that the one
// message is the only one.
func (p *Parser) parseRetiredStmt() ast.Stmt {
	tok := p.advance()
	if tok.Literal == dialect.Meow.ReturnWord {
		p.errs = append(p.errs, newError(tok.Pos, "%s", RetiredReturnMessage(tok.Literal, "sniff/scratch", "peek", "meow fmt")))
		// Read the returned expression, a lambda's braces included, so that
		// the one message is the only one.
		p.skipRetiredReturnValue()
		p.consumeTerminator()
		return nil
	}
	if tok.Literal == "trill" {
		// The function itself is fine; only the modifier goes. Parse it on so
		// that the one message is the only one.
		p.errs = append(p.errs, newError(tok.Pos, "%s", RetiredPureMessage(tok.Literal, "pounce")))
		return p.parseStmt()
	}
	switch tok.Literal {
	case "groom":
		p.errs = append(p.errs, newError(tok.Pos, "%s", RetiredMethodMessage("meow area(s Shape) float", dialect.Meow.Pipe)))
	case "pose":
		p.errs = append(p.errs, newError(tok.Pos, "%s", RetiredInterfaceMessage("paw(T) R")))
	default:
		p.errs = append(p.errs, newError(tok.Pos, "%s", RetiredMessage(tok.Literal, "lick, picky, curl, prowl")))
	}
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

func (p *Parser) parseFetchStmt() *ast.FetchStmt {
	tok := p.advance() // consume nab
	// `go` says the path names a Go package rather than one of Meow's own. Like
	// `tag` below it is matched by what it says rather than reserved, so a
	// program that uses `go` as an ordinary name keeps it. Nothing else can
	// stand here, so there is nothing to be ambiguous with.
	isGo := false
	if p.cur.Type == token.IDENT && p.cur.Literal == "go" {
		p.advance() // consume go
		isGo = true
	}
	path := p.expect(token.STRING)
	var alias string
	// `tag` names the alias here and means nothing anywhere else, so it is
	// matched by what it says rather than reserved. Reserved, it took an
	// ordinary word away from every program that never writes a nab alias —
	// including the `nyan tag = Label("important")` the docs teach.
	if p.cur.Type == token.IDENT && p.cur.Literal == "tag" {
		p.advance() // consume tag
		aliasToken := p.expect(token.IDENT)
		alias = aliasToken.Literal
	}
	p.consumeTerminator()

	spec := path.Literal
	var version string
	if isGo {
		spec, version = splitModuleVersion(spec)
	}
	return &ast.FetchStmt{Token: tok, Path: spec, Alias: alias, Go: isGo, Version: version}
}

// splitModuleVersion separates a pinned version from a Go import path, as it is
// written on the command line: "github.com/x/y@v1.2.3". A path with nothing
// after an @ is left whole, so an empty pin is a path rather than a version.
func splitModuleVersion(spec string) (path, version string) {
	at := strings.LastIndex(spec, "@")
	if at <= 0 || at == len(spec)-1 {
		return spec, ""
	}
	return spec[:at], spec[at+1:]
}

func (p *Parser) parseKittyStmt() *ast.KittyStmt {
	tok := p.advance() // consume kitty
	name := p.expect(token.IDENT)
	typeParams := p.parseTypeParams()
	p.skipNewlines()
	p.expect(token.LBRACE)
	p.skipNewlines()
	// A field is a name followed by a colon. Anything else that opens the body
	// — a name alone, or a name followed by parentheses — is a variant, which
	// makes the kitty a sum type.
	if p.cur.Type == token.IDENT && p.peek.Type != token.COLON {
		variants := p.parseKittyVariants()
		return &ast.KittyStmt{Token: tok, Name: name.Literal, TypeParams: typeParams, Variants: variants}
	}
	var fields []ast.KittyField
	for p.cur.Type != token.RBRACE && p.cur.Type != token.EOF {
		fieldName := p.expect(token.IDENT)
		p.expect(token.COLON)
		typeAnn := p.parseValueTypeExpr()
		fields = append(fields, ast.KittyField{Name: fieldName.Literal, TypeAnn: typeAnn})
		p.skipNewlines()
		if p.cur.Type == token.COMMA {
			p.advance()
			p.skipNewlines()
		}
	}
	p.expect(token.RBRACE)
	return &ast.KittyStmt{Token: tok, Name: name.Literal, TypeParams: typeParams, Fields: fields}
}

// parseKittyVariants reads the variants of a sum kitty, up to and including
// the closing brace:
//
//	kitty Shape {
//	  Circle(radius: float)
//	  Rect(w: float, h: float)
//	  Dot
//	}
//
// Variants are separated by commas, newlines, or both. A field may leave its
// type out, as a paw parameter may.
func (p *Parser) parseKittyVariants() []ast.KittyVariant {
	var variants []ast.KittyVariant
	for p.cur.Type != token.RBRACE && p.cur.Type != token.EOF {
		vname := p.expect(token.IDENT)
		v := ast.KittyVariant{Token: vname, Name: vname.Literal}
		if p.cur.Type == token.LPAREN {
			p.advance() // consume (
			p.skipNewlines()
			for p.cur.Type != token.RPAREN && p.cur.Type != token.EOF {
				fieldName := p.expect(token.IDENT)
				var typeAnn ast.TypeExpr
				if p.cur.Type == token.COLON {
					p.advance()
					typeAnn = p.parseValueTypeExpr()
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

func (p *Parser) parseBreedStmt() *ast.BreedStmt {
	tok := p.advance() // consume breed
	name := p.expect(token.IDENT)
	typeParams := p.parseTypeParams()
	p.expect(token.ASSIGN)
	original := p.parseTypeExpr()
	p.consumeTerminator()
	return &ast.BreedStmt{Token: tok, Name: name.Literal, TypeParams: typeParams, Original: original}
}

func (p *Parser) parseCollarStmt() *ast.CollarStmt {
	tok := p.advance() // consume collar
	name := p.expect(token.IDENT)
	p.expect(token.ASSIGN)
	wrapped := p.parseTypeExpr()
	p.consumeTerminator()
	return &ast.CollarStmt{Token: tok, Name: name.Literal, Wrapped: wrapped}
}

// parseMember reads `.name` after an operand. What follows it — a call, a
// subscript, another member — is parsePostfix's to read, not this one's.
func (p *Parser) parseMember(object ast.Expr) ast.Expr {
	dot := p.advance() // consume .
	member := p.expectMemberName()
	return &ast.MemberExpr{Token: dot, Object: object, Member: member.Literal}
}

// expectMemberName reads the name after a dot.
//
// A keyword is a name here like any other. Nothing but a member can follow a
// dot, so there is nothing for `x.string` to be ambiguous with — and Go's most
// common method of all is String, which `.string` is how a Meow program spells.
func (p *Parser) expectMemberName() token.Token {
	if p.cur.Type != token.IDENT && p.cur.Type.IsKeyword() {
		return p.advance()
	}
	return p.expect(token.IDENT)
}

func (p *Parser) parseExprStmtOrAssign() ast.Stmt {
	expr := p.parseExpr(0)
	if ident, ok := expr.(*ast.Ident); ok && p.cur.Type == token.ASSIGN {
		p.advance() // consume =
		value := p.parseExpr(0)
		p.consumeTerminator()
		// x = 42 is equivalent to nyan x = 42 (implicit variable declaration)
		return &ast.VarStmt{Token: ident.Token, Name: ident.Name, Value: value, Implicit: true}
	}
	p.consumeTerminator()
	return &ast.ExprStmt{Token: expr.(ast.Node).Pos().AsToken(), Expr: expr}
}

func (p *Parser) consumeTerminator() {
	if p.curIs(token.NEWLINE, token.EOF, token.RBRACE) {
		if p.cur.Type == token.NEWLINE {
			p.advance()
		}
	}
}

// --- Expression Parsing (Pratt parser) ---

const (
	precNone    = iota
	precOr      // ||
	precAnd     // &&
	precEq      // == !=
	precCmp     // < > <= >=
	precCompose // >> <<
	precPipe    // |=|
	precAdd     // + -
	precMul     // * / %
	precUnary   // ! -
	precCall    // () []
)

func (p *Parser) infixPrec(typ token.TokenType) int {
	switch typ {
	case token.OR, token.TILDEARROW:
		// ~> is retired; it binds as loosely as any operator so that parseInfix
		// can report it and read what follows.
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
	default:
		return precNone
	}
}

func (p *Parser) parseExpr(minPrec int) ast.Expr {
	// The levels the chain below wraps are given back with the one entered.
	outer := p.nesting.Depth()
	p.nesting.Enter(p.cur.Pos, &p.errs)
	defer p.nesting.Restore(outer)
	left := p.parsePostfix(p.parsePrefix())
	for {
		p.continueAcrossPipeLine(minPrec)
		prec := p.infixPrec(p.cur.Type)
		if prec <= minPrec {
			break
		}
		p.nesting.Wrap(p.cur.Pos, &p.errs)
		left = p.parseInfix(left, prec)
	}
	return left
}

// parseNested reads an expression inside brackets, where a contract clause's
// rule for ~> no longer applies.
func (p *Parser) parseNested() ast.Expr {
	outer := p.inContract
	p.inContract = false
	defer func() { p.inContract = outer }()
	return p.parseExpr(0)
}

// continueAcrossPipeLine lets a chain be written down the page:
//
//	[1, 2, 3]
//	  |=| picky(even)
//	  |=| nya
//
// A statement can never begin with |=|, so a newline whose next token is one
// is a continuation of the expression above rather than the end of it, and the
// newline is dropped. Nothing that parses today changes meaning.
//
// The rule is deliberately as small as it can be. It reaches exactly one token
// past the newline — the lookahead the parser already has — so a blank line, a
// comment line or a comment at the end of the line above still ends the
// statement, and a |=| after one is the error it always was. It applies only
// where the pipe would be consumed anyway (precPipe > minPrec), so a newline is
// never eaten by a nested call that is about to hand the pipe back to its
// caller. And it is the pipe alone: no other operator is documented to lead a
// line, and a leading `-` in particular would be ambiguous with a statement
// that opens with a negation.
func (p *Parser) continueAcrossPipeLine(minPrec int) {
	if precPipe <= minPrec {
		return
	}
	if p.cur.Type == token.NEWLINE && p.peek.Type == token.PIPE {
		p.advance() // drop the newline; the pipe carries the line on
	}
}

func (p *Parser) parsePrefix() ast.Expr {
	switch p.cur.Type {
	case token.INT:
		return p.parseInt()
	case token.UINT:
		return p.parseUInt()
	case token.FLOAT:
		return p.parseFloat()
	case token.STRING:
		return p.parseString()
	case token.TRUE:
		tok := p.advance()
		return &ast.BoolLit{Token: tok, Value: true}
	case token.FALSE:
		tok := p.advance()
		return &ast.BoolLit{Token: tok, Value: false}
	case token.RETIRED:
		// catnap stays reserved so that it is told what replaced it.
		tok := p.advance()
		if tok.Literal == dialect.Meow.ReturnWord {
			p.errs = append(p.errs, newError(tok.Pos, "%s", RetiredReturnMessage(tok.Literal, "sniff/scratch", "peek", "meow fmt")))
			p.skipRetiredReturnValue()
			return &ast.UnitLit{Token: tok}
		}
		p.errs = append(p.errs, newError(tok.Pos, "%s", RetiredNilMessage(tok.Literal, "missed", "()", "a hunt")))
		return &ast.UnitLit{Token: tok}
	case token.IDENT:
		return p.parseIdent()
	case token.RESULT:
		tok := p.advance()
		if !p.inEnsures {
			p.errs = append(p.errs, newError(tok.Pos, "%s, the returned value, can only be used in a %s clause", tokenName(tok.Type), tokenName(token.ENSURES)))
		}
		return &ast.ResultExpr{Token: tok}
	case token.PRINT:
		return p.parseKeywordName("nya")
	case token.FAIL, token.MAP, token.FILTER, token.REDUCE:
		return p.parseKeywordName(p.cur.Literal)
	case token.LPAREN:
		return p.parseGrouped()
	case token.MINUS, token.NOT:
		tok := p.advance()
		right := p.parseExpr(precUnary)
		return &ast.UnaryExpr{Token: tok, Op: tok.Type, Right: right}
	case token.LAMBDA:
		return p.parseLambda(false)
	case token.EFFECT:
		p.advance() // consume pounce
		if p.cur.Type != token.LAMBDA {
			p.errs = append(p.errs, newError(p.cur.Pos, "expected paw after pounce but got %s", tokenName(p.cur.Type)))
			return &ast.UnitLit{Token: p.cur}
		}
		return p.parseLambda(true)
	case token.LBRACKET:
		return p.parseListLit()
	case token.LBRACE:
		return p.parseMapLit()
	case token.MATCH:
		return p.parseMatch()
	case token.IF:
		return p.parseIfExpr()
	case token.PIPE:
		// A pipe where a value belongs is a chain that lost its left side. It is
		// nearly always a continuation the parser could not join up: the rule
		// reaches one token past the line break, so a blank line or a comment
		// between the two stages ends the statement and leaves the |=| standing
		// at the head of one. Saying so beats "unexpected token".
		tok := p.advance()
		p.errs = append(p.errs, newError(tok.Pos,
			"|=| has nothing on its left; a chain continues across lines only when |=| opens the line directly below the expression it continues"))
		return &ast.UnitLit{Token: tok}
	default:
		p.errs = append(p.errs, newError(p.cur.Pos, "unexpected token %s (%q)", tokenName(p.cur.Type), p.cur.Literal))
		p.advance()
		return &ast.UnitLit{Token: p.cur}
	}
}

func (p *Parser) parseInfix(left ast.Expr, prec int) ast.Expr {
	tok := p.advance()
	if tok.Type == token.PIPE {
		right := p.parseExpr(prec)
		// A ? after a stage is for the whole pipe so far: `x |=| f?` is
		// `(x |=| f)?`, where a value is piped in and its result is handled.
		stage, tries := ast.SplitTries(right)
		return ast.WrapTries(&ast.PipeExpr{Token: tok, Left: left, Right: stage}, tries)
	}
	if tok.Type == token.TILDEARROW {
		// ~> is gone. What follows it is read, so that the rest of the program
		// is still checked.
		p.errs = append(p.errs, newError(tok.Pos, "~> is gone: use settle(x, fallback), or peek on landed/tumbled"))
		if p.cur.Type == token.IDENT && p.peek.Type == token.LBRACE {
			p.advance()
			p.parseBlock()
		} else {
			p.parseExpr(prec)
		}
		return left
	}
	right := p.parseExpr(prec)
	return &ast.BinaryExpr{Token: tok, Op: tok.Type, Left: left, Right: right}
}

func (p *Parser) parseInt() ast.Expr {
	tok := p.advance()
	val, err := strconv.ParseInt(tok.Literal, 10, 64)
	if err != nil {
		p.errs = append(p.errs, newError(tok.Pos, "%s overflows int", tok.Literal))
	}
	return &ast.IntLit{Token: tok, Value: val}
}

func (p *Parser) parseUInt() ast.Expr {
	tok := p.advance()
	val, err := strconv.ParseUint(strings.TrimSuffix(tok.Literal, "u"), 10, 64)
	if err != nil {
		p.errs = append(p.errs, newError(tok.Pos, "%s overflows uint", tok.Literal))
	}
	return &ast.UIntLit{Token: tok, Value: val}
}

func (p *Parser) parseFloat() ast.Expr {
	tok := p.advance()
	val, err := strconv.ParseFloat(tok.Literal, 64)
	if err != nil {
		p.errs = append(p.errs, newError(tok.Pos, "invalid float %q", tok.Literal))
	}
	return &ast.FloatLit{Token: tok, Value: val}
}

func (p *Parser) parseString() ast.Expr {
	tok := p.advance()
	val, err := unescape(tok.Literal)
	if err != nil {
		p.errs = append(p.errs, newError(tok.Pos, "%s", err))
	}
	return &ast.StringLit{Token: tok, Value: val}
}

// escapes maps an escape letter to the character it stands for.
//
// A double quote is here because the lexer needs the backslash to find the end
// of the string, so `"` cannot otherwise appear in one at all.
var escapes = map[rune]rune{
	'n':  '\n',
	't':  '\t',
	'r':  '\r',
	'"':  '"',
	'\\': '\\',
}

// unescape turns the source text of a string literal into the string it
// denotes. The lexer keeps the literal as written — that is what `meow fmt`
// writes back out — so the decoding happens here, once, on the way to the AST.
//
// An unrecognized escape is an error rather than a backslash kept as-is: the
// two readings differ, and silently choosing one turns a typo into a string
// that looks right in the source and is wrong at runtime.
func unescape(lit string) (string, error) {
	if !strings.ContainsRune(lit, '\\') {
		return lit, nil
	}
	var b strings.Builder
	b.Grow(len(lit))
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

// parseIdent reads a name. A call, a member or a subscript written after it is
// parsePostfix's to read, as it is after any other operand.
func (p *Parser) parseIdent() ast.Expr {
	tok := p.advance()
	return &ast.Ident{Token: tok, Name: tok.Literal}
}

// parseKeywordName reads a builtin spelled as a keyword — nya, hiss, lick,
// picky, curl — as the name it is. The keyword's own literal is the name for
// all of them but nya, whose token is kept for its position alone.
func (p *Parser) parseKeywordName(name string) ast.Expr {
	tok := p.advance()
	return &ast.Ident{Token: tok, Name: name}
}

func (p *Parser) finishCall(fn ast.Expr) ast.Expr {
	tok := p.expect(token.LPAREN)
	args := p.parseArgList()
	p.expect(token.RPAREN)
	return &ast.CallExpr{Token: tok, Fn: fn, Args: args}
}

func (p *Parser) parseArgList() []ast.Expr {
	var args []ast.Expr
	if p.cur.Type == token.RPAREN {
		return args
	}
	args = append(args, p.parseNested())
	for p.cur.Type == token.COMMA {
		p.advance()
		args = append(args, p.parseNested())
	}
	return args
}

func (p *Parser) parseGrouped() ast.Expr {
	open := p.advance() // consume (
	if p.cur.Type == token.RPAREN {
		// () is the unit value: what a call with nothing to say answers with.
		p.advance()
		return &ast.UnitLit{Token: open}
	}
	expr := p.parseNested()
	if p.cur.Type == token.COMMA {
		// (a, b) is a tuple; (a) is only grouping.
		elems := []ast.Expr{expr}
		for p.cur.Type == token.COMMA {
			p.advance()
			elems = append(elems, p.parseNested())
		}
		p.expect(token.RPAREN)
		return &ast.TupleLit{Token: open, Elems: elems}
	}
	p.expect(token.RPAREN)
	return expr
}

func (p *Parser) parseLambda(effect bool) ast.Expr {
	tok := p.advance() // consume paw
	p.expect(token.LPAREN)
	params := p.parseTypedParamList()
	p.expect(token.RPAREN)
	if p.curIs(token.REQUIRES, token.ENSURES) {
		p.errs = append(p.errs, newError(p.cur.Pos, "a contract (%s) can only be written on a named function, not on a lambda", tokenName(p.cur.Type)))
		p.parseContracts() // read past the clauses so one mistake is one error
	}

	// The body is parsed as a statement block so that control flow — sniff /
	// scratch, intermediate nyan bindings — is available inside a lambda.
	// The common single-expression form (paw(x) { x * 2 }) parses as a block
	// holding one expression statement, and is collapsed back to the expression
	// form so it keeps yielding that expression's value.
	stmts := ast.ValueBlock(p.parseBlock())
	if len(stmts) == 1 {
		if exprStmt, ok := stmts[0].(*ast.ExprStmt); ok {
			return &ast.LambdaExpr{Token: tok, Params: params, Body: exprStmt.Expr, Effect: effect}
		}
	}
	if stmts == nil {
		// paw() {} has no statements, but Block must stay non-nil: a nil Block
		// means "expression body", and Body is nil here. An empty block yields
		// catnap.
		stmts = []ast.Stmt{}
	}
	return &ast.LambdaExpr{Token: tok, Params: params, Block: stmts, Effect: effect}
}

func (p *Parser) parseListLit() ast.Expr {
	tok := p.advance() // consume [
	var items []ast.Expr
	p.skipNewlines()
	if p.cur.Type != token.RBRACKET {
		items = append(items, p.parseNested())
		for p.cur.Type == token.COMMA {
			p.advance()
			p.skipNewlines()
			if p.cur.Type == token.RBRACKET {
				break
			}
			items = append(items, p.parseNested())
		}
	}
	p.skipNewlines()
	p.expect(token.RBRACKET)
	return &ast.ListLit{Token: tok, Items: items}
}

func (p *Parser) parseMapLit() ast.Expr {
	tok := p.advance() // consume {
	var keys, vals []ast.Expr
	p.skipNewlines()
	if p.cur.Type != token.RBRACE {
		key := p.parseNested()
		if p.cur.Type == token.BAR {
			// `{ u | age: 21 }` is a copy of u with a field replaced; `|` has no
			// other meaning where a value is expected.
			return p.parseUpdateRest(tok, key)
		}
		p.expect(token.COLON)
		val := p.parseNested()
		keys = append(keys, key)
		vals = append(vals, val)
		for p.cur.Type == token.COMMA {
			p.advance()
			p.skipNewlines()
			if p.cur.Type == token.RBRACE {
				break
			}
			key = p.parseNested()
			p.expect(token.COLON)
			val = p.parseNested()
			keys = append(keys, key)
			vals = append(vals, val)
		}
	}
	p.skipNewlines()
	p.expect(token.RBRACE)
	return &ast.MapLit{Token: tok, Keys: keys, Vals: vals}
}

// parseUpdateRest reads the rest of `{ base | field: value, ... }`, the parser
// being at the bar.
func (p *Parser) parseUpdateRest(tok token.Token, base ast.Expr) ast.Expr {
	p.advance() // consume |
	var fields []ast.FieldInit
	p.skipNewlines()
	for p.cur.Type != token.RBRACE && p.cur.Type != token.EOF {
		if p.cur.Type != token.IDENT {
			p.errs = append(p.errs, newError(p.cur.Pos, "expected a field name in the update but got %s", tokenName(p.cur.Type)))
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
		p.errs = append(p.errs, newError(tok.Pos, "an update replaces at least one field: { value | field: new }"))
	}
	p.skipNewlines()
	p.expect(token.RBRACE)
	return &ast.UpdateExpr{Token: tok, Base: base, Fields: fields}
}

// parsePostfix applies the postfix forms to an already-parsed operand —
// `[i]`, `.name`, `(args)` and `?` — in whatever order they are written and as many
// times as they are: grid[1][0], cats[0].name, make().shout(), f(1)(2),
// (5 |=| Point).x.
//
// Subscripts were always read here, so they chained after anything. A member
// and a call were read only straight after a name, once each, so a chain could
// not get past its first link that was not a name: `(c).name`, `(f)(4)`,
// `cats[0].name` and `make().name` were all refused (#153). They are postfix
// forms like the subscript, and are read like it.
//
// A postfix only ever continues the current expression, because the lexer
// emits a NEWLINE between statements. That matters most for `(`: a line that
// opens with one starts a parenthesised expression of its own rather than
// calling whatever ended the line above, and a line that opens with `[` starts
// a list literal rather than indexing it.
func (p *Parser) parsePostfix(left ast.Expr) ast.Expr {
	for {
		switch p.cur.Type {
		case token.LBRACKET, token.DOT, token.LPAREN, token.QUESTION:
			p.nesting.Wrap(p.cur.Pos, &p.errs)
		}
		switch p.cur.Type {
		case token.LBRACKET:
			left = p.parseIndex(left)
		case token.DOT:
			left = p.parseMember(left)
		case token.LPAREN:
			left = p.finishCall(left)
		case token.QUESTION:
			left = p.parseTry(left)
		default:
			return left
		}
	}
}

// parseTry reads a `?` after an operand. A `?` that is followed, on the same
// line, by a name or a lambda is the infix `x ? f`, where f turns the error
// into the one the function returns: a function name (a dotted one such as
// errors.wrap too), a constructor, or a paw. Any other `?` is the postfix `x?`.
// Both bind like the other postfix forms, tighter than any operator, and chain
// from the left: `a ? f ? g` is `(a ? f) ? g`.
func (p *Parser) parseTry(left ast.Expr) ast.Expr {
	tok := p.advance() // consume ?
	t := &ast.TryExpr{Token: tok, X: left}
	switch p.cur.Type {
	case token.IDENT:
		fn := p.parseIdent()
		for p.cur.Type == token.DOT {
			fn = p.parseMember(fn)
		}
		t.Map = fn
	case token.LAMBDA, token.EFFECT:
		t.Map = p.parsePrefix()
	}
	return t
}

func (p *Parser) parseIndex(left ast.Expr) ast.Expr {
	tok := p.advance() // consume [
	index := p.parseNested()
	p.expect(token.RBRACKET)
	return &ast.IndexExpr{Token: tok, Left: left, Index: index}
}

func (p *Parser) parseMatch() ast.Expr {
	tok := p.advance() // consume peek
	p.expect(token.LPAREN)
	subject := p.parseNested()
	p.expect(token.RPAREN)
	p.skipNewlines()
	p.expect(token.LBRACE)
	p.skipNewlines()
	var arms []ast.MatchArm
	for p.cur.Type != token.RBRACE && p.cur.Type != token.EOF {
		pattern := p.parsePattern()
		var guard ast.Expr
		if p.cur.Type == token.IF {
			p.advance() // consume sniff
			guard = p.parseNested()
		}
		p.expect(token.ARROW)
		body := p.parseArmBody()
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
// follows it is a basket literal: `{}`, or a string and a colon, `{ "a":`.
func (p *Parser) parseArmBody() ast.Expr {
	if p.cur.Type != token.LBRACE || p.atMapLiteral() {
		return p.parseNested()
	}
	tok := p.cur
	stmts := ast.ValueBlockAlways(p.parseBlock())
	return &ast.BlockExpr{Token: tok, Stmts: stmts}
}

// atMapLiteral reports whether the brace the parser is at opens a basket
// literal rather than a block: the next token, past line breaks, is the closing
// brace, or a string followed by a colon.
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
	if p.cur.Type == token.LPAREN && p.peek.Type != token.RPAREN {
		return p.parseTuplePattern()
	}
	if p.cur.Type == token.IDENT && p.cur.Literal == "_" {
		tok := p.advance()
		return &ast.WildcardPattern{Token: tok}
	}
	if p.atConstructorPattern() {
		return p.parseConstructorPattern()
	}
	// A pattern could always be written with a member or a call after a name,
	// because the name's own parser read them. That is parsePostfix's work now,
	// so it is applied here as it is in parseExpr.
	expr := p.parsePostfix(p.parsePrefix())
	if p.cur.Type == token.DOTDOT {
		tok := p.advance()
		high := p.parsePostfix(p.parsePrefix())
		return &ast.RangePattern{Token: tok, Low: expr, High: high}
	}
	return &ast.LiteralPattern{Token: expr.(ast.Node).Pos().AsToken(), Value: expr}
}

// atConstructorPattern reports whether the pattern ahead is a constructor
// written with its fields — a capitalised name followed by parentheses, as in
// Some(x) or Circle(r). Types and their constructors are capitalised, and a
// function is not, so the case of the name is what tells `Some(x)`, which
// takes a value apart, from `limit(x)`, which computes one to compare against.
func (p *Parser) atConstructorPattern() bool {
	return p.cur.Type == token.IDENT && p.peek.Type == token.LPAREN && isCapitalised(p.cur.Literal)
}

func isCapitalised(name string) bool {
	// The built-in constructors are held under internal names (__Some).
	name = dialect.SharedWord(name)
	return name != "" && name[0] >= 'A' && name[0] <= 'Z'
}

// parseConstructorPattern reads Name(p1, p2, ...), where each pi is a
// sub-pattern.
func (p *Parser) parseConstructorPattern() ast.Pattern {
	name := p.advance()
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
	return &ast.ConstructorPattern{Token: name, Name: name.Literal, Args: args}
}

// parseSubPattern reads a pattern in a field position of a constructor
// pattern. There a lower-case name binds the field rather than naming a value
// to compare it with: taking a value apart is what the parentheses are for. A
// capitalised name is still a constructor, so None and Some(Some(x)) nest.
func (p *Parser) parseSubPattern() ast.Pattern {
	if p.cur.Type == token.IDENT && p.cur.Literal != "_" && !isCapitalised(p.cur.Literal) &&
		p.peek.Type != token.LPAREN && p.peek.Type != token.DOT && p.peek.Type != token.LBRACKET {
		tok := p.advance()
		return &ast.BindPattern{Token: tok, Name: tok.Literal}
	}
	return p.parsePattern()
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
				p.errs = append(p.errs, newError(dots.Pos, "a list pattern can have only one rest"))
			} else {
				lp.Rest = rest
			}
		} else {
			elem := p.parseSubPattern()
			if lp.Rest != nil {
				p.errs = append(p.errs, newError(elem.Pos(), "the rest of a list pattern must come last: nothing can follow .."))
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
		p.errs = append(p.errs, newError(open.Pos, "%s", TuplePatternSize))
	}
	return tp
}

// parseRestPattern reads what follows the .. of a list pattern: a name that
// takes the remaining elements, or _ when they are not wanted.
func (p *Parser) parseRestPattern(dots token.Token) ast.Pattern {
	if p.cur.Type != token.IDENT || isCapitalised(p.cur.Literal) {
		p.errs = append(p.errs, newError(dots.Pos, "expected a name or _ after .. in a list pattern"))
		if p.cur.Type != token.COMMA && p.cur.Type != token.RBRACKET && p.cur.Type != token.EOF {
			p.advance() // skip what is not a name, so the pattern can go on
		}
		return &ast.WildcardPattern{Token: dots}
	}
	tok := p.advance()
	if tok.Literal == "_" {
		return &ast.WildcardPattern{Token: tok}
	}

	return &ast.BindPattern{Token: tok, Name: tok.Literal}
}
