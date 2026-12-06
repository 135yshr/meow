package formatter

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/whisker"
)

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
	renameCatBuiltins(m)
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
				m.funcs[n.Name] = info
			}
			for _, p := range n.Params {
				m.bound[p.Name] = true
			}
			visitAll(n.Body)
		case *ast.VarStmt:
			m.bound[n.Name] = true
			visit(n.Value, false)
		case *ast.DestructStmt:
			for _, b := range ast.PatternBindings(n.Pattern) {
				m.bound[b.Name] = true
			}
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
	case *ast.DestructStmt:
		add(n.Value)
	case *ast.TupleLit:
		for _, e := range n.Elems {
			add(e)
		}
	case *ast.TuplePattern:
		for _, a := range n.Elems {
			add(a)
		}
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
	case *ast.ListPattern:
		for _, a := range n.Elems {
			add(a)
		}
		if n.Rest != nil {
			add(n.Rest)
		}
	}
	return out
}

func (m *migration) funcDeclared(name string) bool {
	_, ok := m.funcs[name]
	return ok
}

// matching answers the index of the bracket closing the one at toks[open], or
// -1.
func matching(toks []token.Token, open int) int {
	depth := 0
	for j := open; j < len(toks); j++ {
		switch toks[j].Type {
		case token.LPAREN, token.LBRACKET, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACKET, token.RBRACE:
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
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
