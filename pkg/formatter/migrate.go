package formatter

import (
	"slices"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/whisker"
)

// migrateResults moves a program written for v0.41.0 over to the result-type
// model of #253, where that can be done without changing what it means:
//
//   - `| Kind` after a result type becomes `| error` (meow: `| furball`). The
//     kind is not part of a type any more, so this is always safe.
//   - A statement that fails the function, `fail(V)` in Whisker and `hiss(V)` in
//     meow (and `err(V)`, which is the same builtin), becomes `return err(V)` /
//     `bring hiss(V)`, in a function or lambda body at any depth of if and for.
//     A handler's block and the top level are left alone: a failure there does
//     not leave a function of its own.
//   - A call of a function declared in the same file with a `| error` or `error`
//     result, made where a failure used to pass on by itself, gets a `?`: inside
//     a function declared the same way, or at the top level, and not under `?`,
//     `catch`, `try` or `gag`, where the call is already handled.
//
// The formatter reads tokens and, for this, a tree. Whatever it cannot prove
// is left as written, and the compiler's message for it says what to write. A
// source that does not parse is left whole.
func migrateResults(d *dialect.Dialect, source, filename string, toks []token.Token) []token.Token {
	prog := parseSource(d, source, filename)
	if prog == nil {
		return toks
	}
	m := &migration{d: d, toks: toks, at: map[token.Position]int{}, funcs: map[string]funcInfo{}}
	for i, t := range toks {
		m.at[pos(t.Pos)] = i
	}
	m.survey(prog)
	m.walkStmts(prog.Stmts, scope{canTry: true})
	m.kinds()
	return m.apply()
}

// parseSource reads a source in a dialect, and is nil when it does not parse.
func parseSource(d *dialect.Dialect, source, filename string) *ast.Program {
	var prog *ast.Program
	var errs []*parser.ParseError
	if d.ShortBinding {
		prog, errs = whisker.Parse(source, filename)
	} else {
		prog, errs = parser.New(lexer.NewWithDialect(source, filename, d).Tokens()).Parse()
	}
	if len(errs) > 0 {
		return nil
	}
	return prog
}

// migrateStyle rewrites what the language has moved off but still reads: the
// `return` that can go (see dropReturns), and Whisker's reduce, now fold. A
// source that does not parse is left whole.
func migrateStyle(d *dialect.Dialect, source, filename string, toks []token.Token) []token.Token {
	prog := parseSource(d, source, filename)
	if prog == nil {
		return toks
	}
	m := &migration{d: d, toks: toks, at: map[token.Position]int{}, funcs: map[string]funcInfo{}}
	for i, t := range toks {
		m.at[pos(t.Pos)] = i
	}
	m.survey(prog)
	renameReduce(m)
	dropReturns(m, prog)
	return m.apply()
}

// pos is a token position as a key: the file name is the same for all of them.
func pos(p token.Position) token.Position {
	return token.Position{Line: p.Line, Column: p.Column}
}

// funcInfo is what a program says of a function it declares at its top level.
type funcInfo struct {
	// count is how many times a function of the name is declared, methods
	// aside.
	count int
	// fails is true when the result type is written `T | error` or `error`.
	fails bool
	// value is false when it is `error` alone.
	value bool
	// params are the declared types of the parameters, nil where unwritten.
	params []ast.TypeExpr
}

// scope is where a piece of the program stands.
type scope struct {
	// canTry is true where a `?` is the same as the failure that used to pass
	// on by itself: the top level, and a function declared to fail.
	canTry bool
	// stmtOK is true in the body of a function or a lambda: a failure written
	// as a statement there may be returned.
	stmtOK bool
	// covered is true under `catch`, `try` and `gag`, where a call is handled
	// by what holds it.
	covered bool
}

// migration is the rewrite of one source.
type migration struct {
	d    *dialect.Dialect
	toks []token.Token
	at   map[token.Position]int

	funcs map[string]funcInfo
	// bound is every name the program binds as something other than a
	// top-level function: a variable, parameter or pattern variable, an
	// import, a type. A name in it is not the builtin or the function it
	// looks like.
	bound map[string]bool

	// inserts are the tokens to put before the token at an index; replaces
	// the tokens that stand for one.
	inserts  map[int][]token.Token
	replaces map[int][]token.Token
	// after are the tokens to put after the token at an index.
	after map[int][]token.Token
}

// survey reads what the program declares, once, before anything is rewritten.
func (m *migration) survey(prog *ast.Program) {
	m.bound = map[string]bool{}
	m.inserts = map[int][]token.Token{}
	m.replaces = map[int][]token.Token{}
	m.after = map[int][]token.Token{}
	var visit func(n ast.Node, method bool)
	visitAll := func(stmts []ast.Stmt) {
		for _, s := range stmts {
			visit(s, false)
		}
	}
	visit = func(n ast.Node, method bool) {
		switch n := n.(type) {
		case nil:
		case *ast.FuncStmt:
			if !method {
				info := m.funcs[n.Name]
				info.count++
				info.params = nil
				for _, p := range n.Params {
					info.params = append(info.params, p.TypeAnn)
				}
				switch rt := n.ReturnType.(type) {
				case *ast.ResultType:
					info.fails, info.value = true, true
				case *ast.BasicType:
					if rt.Name == "furball" {
						info.fails, info.value = true, false
					}
				}
				m.funcs[n.Name] = info
			}
			for _, p := range n.Params {
				m.bound[p.Name] = true
			}
			visitAll(n.Body)
		case *ast.VarStmt:
			m.bound[n.Name] = true
			visit(n.Value, false)
		case *ast.LearnStmt:
			for i := range n.Methods {
				visit(&n.Methods[i], true)
			}
		case *ast.KittyStmt:
			m.bound[n.Name] = true
			for _, v := range n.Variants {
				m.bound[v.Name] = true
			}
		case *ast.BreedStmt:
			m.bound[n.Name] = true
		case *ast.CollarStmt:
			m.bound[n.Name] = true
		case *ast.TrickStmt:
			m.bound[n.Name] = true
		case *ast.FetchStmt:
			if n.Alias != "" {
				m.bound[n.Alias] = true
			}
			path := n.Path
			if i := lastSlash(path); i >= 0 {
				path = path[i+1:]
			}
			m.bound[path] = true
		case *ast.BindPattern:
			m.bound[n.Name] = true
		default:
			for _, c := range children(n) {
				visit(c, false)
			}
		}
	}
	visit(prog, false)
}

func lastSlash(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '/' {
			return i
		}
	}
	return -1
}

// children lists the nodes directly inside n that the migration reads. A
// pattern is read for the names it binds.
func children(n ast.Node) []ast.Node {
	var out []ast.Node
	add := func(nodes ...ast.Node) {
		for _, c := range nodes {
			if c != nil {
				out = append(out, c)
			}
		}
	}
	stmts := func(list []ast.Stmt) {
		for _, s := range list {
			add(s)
		}
	}
	switch n := n.(type) {
	case *ast.Program:
		stmts(n.Stmts)
	case *ast.VarStmt:
		add(n.Value)
	case *ast.ReturnStmt:
		add(n.Value)
	case *ast.IfStmt:
		add(n.Condition)
		stmts(n.Body)
		stmts(n.ElseBody)
	case *ast.ExprStmt:
		add(n.Expr)
	case *ast.BlockExpr:
		stmts(n.Stmts)
	case *ast.BinaryExpr:
		add(n.Left, n.Right)
	case *ast.UnaryExpr:
		add(n.Right)
	case *ast.CallExpr:
		add(n.Fn)
		for _, a := range n.Args {
			add(a)
		}
	case *ast.LambdaExpr:
		add(n.Body)
		stmts(n.Block)
	case *ast.ListLit:
		for _, i := range n.Items {
			add(i)
		}
	case *ast.MapLit:
		for i := range n.Keys {
			add(n.Keys[i])
		}
		for i := range n.Vals {
			add(n.Vals[i])
		}
	case *ast.UpdateExpr:
		add(n.Base)
		for _, f := range n.Fields {
			add(f.Value)
		}
	case *ast.IndexExpr:
		add(n.Left, n.Index)
	case *ast.PipeExpr:
		add(n.Left, n.Right)
	case *ast.CatchExpr:
		add(n.Left, n.Right)
		if n.Handler != nil {
			add(n.Handler)
		}
	case *ast.TryExpr:
		add(n.X)
	case *ast.MemberExpr:
		add(n.Object)
	case *ast.MatchExpr:
		add(n.Subject)
		for _, arm := range n.Arms {
			add(arm.Pattern, arm.Guard, arm.Body)
		}
	case *ast.ConstructorPattern:
		for _, a := range n.Args {
			add(a)
		}
	}
	return out
}

// walkStmts walks a list of statements in a scope.
func (m *migration) walkStmts(list []ast.Stmt, s scope) {
	for _, st := range list {
		m.walk(st, s)
	}
}

// failing reports whether a call is of a function declared in this file, once,
// whose name nothing else in the program takes, with a `| error` or `error`
// result; and says whether it returns a value on success.
func (m *migration) failing(call *ast.CallExpr) (value, ok bool) {
	id, isIdent := call.Fn.(*ast.Ident)
	if !isIdent || m.bound[id.Name] {
		return false, false
	}
	info, declared := m.funcs[id.Name]
	if !declared || info.count != 1 || !info.fails {
		return false, false
	}
	return info.value, true
}

// isFailureCall reports whether an expression is a call of the builtin that
// makes a failure: Whisker's fail or err, meow's hiss.
func (m *migration) isFailureCall(e ast.Expr) (*ast.CallExpr, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	id, ok := call.Fn.(*ast.Ident)
	if !ok {
		return nil, false
	}
	if m.d.ShortBinding {
		// Whisker's predeclared names are not reserved: a program that binds
		// the name has its own.
		if (id.Name == "fail" || id.Name == "err") && !m.bound[id.Name] && !m.funcDeclared(id.Name) {
			// fail is rewritten to err, which must be the builtin where it is
			// written, or the rewrite would call something else.
			if id.Name == "fail" && (m.bound["err"] || m.funcDeclared("err")) {
				return nil, false
			}
			return call, true
		}
		return nil, false
	}
	return call, id.Name == "hiss"
}

func (m *migration) funcDeclared(name string) bool {
	_, ok := m.funcs[name]
	return ok
}

// handles reports whether a call is of a builtin that takes a failure and
// looks at it, as try, is_error and gag did: the calls inside are its to
// handle.
func (m *migration) handles(call *ast.CallExpr) bool {
	id, ok := call.Fn.(*ast.Ident)
	if !ok || m.bound[id.Name] || m.funcDeclared(id.Name) {
		return false
	}
	if m.d.ShortBinding {
		return id.Name == "try" || id.Name == "is_error"
	}
	return id.Name == "gag" || id.Name == "is_furball"
}

func (m *migration) walk(n ast.Node, s scope) {
	switch n := n.(type) {
	case nil:
		return
	case *ast.FuncStmt:
		inner := scope{stmtOK: true}
		switch t := n.ReturnType.(type) {
		case *ast.ResultType:
			inner.canTry = true
		case *ast.BasicType:
			inner.canTry = t.Name == "furball"
		}
		m.walkStmts(n.Body, inner)
	case *ast.LearnStmt:
		for i := range n.Methods {
			m.walk(&n.Methods[i], s)
		}
	case *ast.VarStmt:
		// A binding declared to hold a result takes it as it is.
		if call, ok := n.Value.(*ast.CallExpr); ok && m.takesResult(n.TypeAnn) {
			m.walkCall(call, s)
			return
		}
		m.walk(n.Value, s)
	case *ast.LambdaExpr:
		inner := scope{stmtOK: true}
		if n.Body != nil {
			m.walk(n.Body, inner)
		}
		m.walkStmts(n.Block, inner)
	case *ast.CatchExpr:
		covered := s
		covered.covered = true
		m.walk(n.Left, covered)
		if n.Right != nil {
			m.walk(n.Right, covered)
		}
		if n.Handler != nil {
			// The block runs as part of the function around it.
			inner := s
			inner.stmtOK = false
			inner.canTry = false
			if n.Handler.Body != nil {
				m.walk(n.Handler.Body, inner)
			}
			m.walkStmts(n.Handler.Block, inner)
		}
	case *ast.ExprStmt:
		if call, ok := m.isFailureCall(n.Expr); ok && s.stmtOK {
			m.returnFailure(call, true)
			m.walkArgs(call, s)
			return
		}
		if call, ok := n.Expr.(*ast.CallExpr); ok {
			if _, fails := m.failing(call); fails && s.canTry && !s.covered {
				m.question(call)
			}
			m.walkCall(call, s)
			return
		}
		m.walk(n.Expr, s)
	case *ast.ReturnStmt:
		if n.Value == nil {
			return
		}
		implicit := n.Token.Type != token.RETURN
		if call, ok := m.isFailureCall(n.Value); ok && implicit && s.stmtOK {
			// A body of one expression, `fn f() int | error { fail("x") }`,
			// returns it: the name is all that moves.
			m.returnFailure(call, false)
			m.walkArgs(call, s)
			return
		}
		if call, ok := n.Value.(*ast.CallExpr); ok {
			if value, fails := m.failing(call); fails && value && s.canTry && !s.covered {
				m.question(call)
			}
			m.walkCall(call, s)
			return
		}
		m.walk(n.Value, s)
	case *ast.CallExpr:
		if value, fails := m.failing(n); fails && value && s.canTry && !s.covered {
			m.question(n)
		}
		m.walkCall(n, s)
	case *ast.TryExpr:
		// Already passed on: the call is not touched, what is inside it is.
		if call, ok := n.X.(*ast.CallExpr); ok {
			m.walkCall(call, s)
			return
		}
		m.walk(n.X, s)
	case *ast.PipeExpr:
		m.walk(n.Left, s)
		// A stage is a call with the piped value, and where the `?` goes after
		// a pipe is not this rewrite's to guess.
		if call, ok := n.Right.(*ast.CallExpr); ok {
			m.walkCall(call, s)
			return
		}
		m.walk(n.Right, s)
	default:
		for _, c := range children(n) {
			m.walk(c, s)
		}
	}
}

// walkCall walks what a call holds, its callee and its arguments, in a scope.
// What try and gag were given is theirs to handle.
func (m *migration) walkCall(call *ast.CallExpr, s scope) {
	if m.handles(call) {
		s.covered = true
	}
	m.walk(call.Fn, s)
	m.walkArgs(call, s)
}

func (m *migration) walkArgs(call *ast.CallExpr, s scope) {
	if m.handles(call) {
		s.covered = true
	}
	var params []ast.TypeExpr
	if id, ok := call.Fn.(*ast.Ident); ok && !m.bound[id.Name] {
		if info := m.funcs[id.Name]; info.count == 1 {
			params = info.params
		}
	}
	for i, a := range call.Args {
		// A parameter declared to take a result accepts one unhandled.
		if inner, ok := a.(*ast.CallExpr); ok && i < len(params) && m.takesResult(params[i]) {
			m.walkCall(inner, s)
			continue
		}
		m.walk(a, s)
	}
}

// takesResult reports whether a declared type accepts a result as it is:
// `T | error`, `error`, or the prelude's `Result[T, E]` (when the program has
// not declared a type of that name). The checker treats these as one type.
func (m *migration) takesResult(t ast.TypeExpr) bool {
	switch t := t.(type) {
	case *ast.ResultType:
		return true
	case *ast.BasicType:
		return t.Name == "furball"
	case *ast.NamedType:
		return t.Name == "Result" && len(t.Args) == 2 && !m.bound["Result"]
	}
	return false
}

// returnFailure turns the statement `fail(V)` into `return err(V)`: the callee
// is renamed where the dialect no longer spells it so, and `return` goes before
// it when the statement is not one already.
func (m *migration) returnFailure(call *ast.CallExpr, addReturn bool) {
	i, ok := m.at[pos(call.Fn.Pos())]
	if !ok || m.toks[i].Type != token.IDENT && m.toks[i].Type != token.FAIL {
		return
	}
	word, name := "return", "err"
	if !m.d.ShortBinding {
		word, name = "bring", "hiss"
	}
	ret := token.Token{Type: token.RETURN, Literal: word, Pos: m.toks[i].Pos}
	switch {
	case m.d.ShortBinding && m.toks[i].Literal == "fail":
		repl := []token.Token{{Type: token.IDENT, Literal: name, Pos: m.toks[i].Pos}}
		if addReturn {
			repl = slices.Insert(repl, 0, ret)
		}
		m.replaces[i] = repl
	case addReturn:
		m.inserts[i] = append(m.inserts[i], ret)
	}
}

// question puts a `?` after a call.
func (m *migration) question(call *ast.CallExpr) {
	open, ok := m.at[pos(call.Token.Pos)]
	if !ok || m.toks[open].Type != token.LPAREN {
		return
	}
	closeParen := matching(m.toks, open)
	if closeParen < 0 {
		return
	}
	m.after[closeParen] = append(m.after[closeParen], token.Token{Type: token.QUESTION, Literal: "?", Pos: m.toks[closeParen].Pos})
}

// notResultKind are the names a result type may be followed by that are not a
// kind of error: the predeclared types.
var notResultKind = map[string]bool{
	"error": true, "int": true, "float": true, "string": true, "bool": true,
	"list": true, "dict": true,
}

// kinds rewrites `| Kind` to `| error`.
func (m *migration) kinds() {
	for i := 0; i+1 < len(m.toks); i++ {
		if m.toks[i].Type != token.BAR || m.toks[i+1].Type != token.IDENT || notResultKind[m.toks[i+1].Literal] {
			continue
		}
		// A qualified or applied name is not a plain kind.
		if i+2 < len(m.toks) && (m.toks[i+2].Type == token.DOT || m.toks[i+2].Type == token.LBRACKET) {
			continue
		}
		// The bar of a record update, `{ u | age: 21 }`, is followed by a field
		// and a colon; a result type never is.
		if i+2 < len(m.toks) && m.toks[i+2].Type == token.COLON {
			continue
		}
		repl := token.Token{Type: token.IDENT, Literal: "error", Pos: m.toks[i+1].Pos}
		if !m.d.ShortBinding {
			repl = token.Token{Type: token.TYPE_ERROR, Literal: "furball", Pos: m.toks[i+1].Pos}
		}
		m.replaces[i+1] = []token.Token{repl}
	}
}

// apply writes the tokens out with every edit in place.
func (m *migration) apply() []token.Token {
	out := make([]token.Token, 0, len(m.toks)+len(m.inserts)+len(m.after))
	for i, t := range m.toks {
		out = append(out, m.inserts[i]...)
		if repl, ok := m.replaces[i]; ok {
			out = append(out, repl...)
		} else {
			out = append(out, t)
		}
		out = append(out, m.after[i]...)
	}
	return out
}
