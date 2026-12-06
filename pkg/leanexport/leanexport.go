// Package leanexport writes the pure functions of a program as Lean 4.
//
// Only what has a plain meaning in Lean is translated: ints (as Int64), uints (as Nat), bools,
// floats and strings, lists (as List) and tuples (as products), arithmetic and
// comparison, `if`, `peek` (a list or a tuple taken apart included), `let`, a
// tuple binding and early `return`, and calls of other pure functions. The
// result is a definition per function, ordered so that each comes after those
// it calls, with mutually recursive ones in a `mutual` block. A function that
// uses anything else (baskets, kitties, a parameter with no type) is left out,
// with the reason, and so is any function that calls one.
//
// The file is a starting point for a proof, not a proof: what Lean checks of it
// is that it is well-typed, and where Meow and Lean differ the file says so.
// One difference it does not say yet: Lean's Int64 wraps around, where an
// overflow of Meow's int is a defect, so a theorem speaks of the inputs for
// which nothing overflows. A uint is a Nat, not Lean's UInt64, which wraps
// around as well: a theorem about one assumes it is below 2^64, and Nat's
// subtraction stops at 0 where Meow's is a defect.
package leanexport

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// Skipped is a function that was left out, and why.
type Skipped struct {
	Func   string
	Reason string
}

// Reasons a definition is left out that do not depend on how it is written.
const (
	reasonNotPure = "has side effects"
	reasonGeneric = "is generic"
)

// Result is a Lean file and what became of each function.
type Result struct {
	// Source is the Lean file.
	Source string
	// Exported are the functions written out, in the order of the file.
	Exported []string
	// Skipped are what was left out, and why: the functions that are not pure
	// and the pure functions that cannot be
	// written, all in the order of the file; then, after those, the contracts
	// that cannot be stated.
	Skipped []Skipped
}

// Options choose what else is written beside the definitions.
type Options struct {
	// Theorems writes, for each exported function with a contract, a theorem
	// whose statement is the contract and whose proof is left as `sorry`.
	Theorems bool
	// Language is what the language of the program is called in the file's
	// comments and in its namespace: "Meow" when empty.
	Language string
	// Tool is the command that wrote the file, as the first line names it:
	// "meow" when empty.
	Tool string
}

// Export writes the pure functions of a program the checker has accepted.
func Export(prog *ast.Program, info *checker.TypeInfo, opts Options) *Result {
	e := &exporter{info: info, funcs: map[string]*ast.FuncStmt{}, opts: opts}
	var order []*ast.FuncStmt
	// declared is every definition in the file that is not exported as it
	// stands, in file order. A pure function has no reason yet: whether it can
	// be written is settled below.
	var declared []Skipped
	for _, s := range prog.Stmts {
		if s, ok := s.(*ast.FuncStmt); ok {
			e.funcs[s.Name] = s
			switch {
			case len(s.TypeParams) > 0:
				declared = append(declared, Skipped{s.Name, reasonGeneric})
			case !s.Effect:
				order = append(order, s)
				declared = append(declared, Skipped{Func: s.Name})
			default:
				declared = append(declared, Skipped{s.Name, reasonNotPure})
			}
		}
	}

	// A function is exported when its own text translates and every pure
	// function it calls is exported: settled by repeating until nothing changes.
	bodies := map[string]*body{}
	reasons := map[string]string{}
	for _, f := range order {
		b, why := e.translate(f)
		if why != "" {
			reasons[f.Name] = why
			continue
		}
		bodies[f.Name] = b
	}
	for changed := true; changed; {
		changed = false
		for name, b := range bodies {
			for callee := range b.calls {
				if _, ok := bodies[callee]; !ok {
					reasons[name] = fmt.Sprintf("it calls %s, which cannot be exported", callee)
					delete(bodies, name)
					changed = true
					break
				}
			}
		}
	}

	res := &Result{}
	for _, sk := range declared {
		if sk.Reason == "" {
			sk.Reason = reasons[sk.Func]
		}
		if sk.Reason != "" {
			res.Skipped = append(res.Skipped, sk)
		}
	}

	groups := e.groups(order, bodies)

	// The theorems come after every definition, so that a function a contract
	// calls is defined before the statement that uses it. They are worked out
	// first, because a clause that divides changes what the header says.
	var thms []string
	theoremsDivide := false
	if opts.Theorems {
		taken := map[string]bool{}
		for n := range bodies {
			taken[n] = true
		}
		for _, f := range order {
			if _, ok := bodies[f.Name]; !ok {
				continue
			}
			ts, divides, why := e.theorems(f, bodies, taken)
			if why != "" {
				res.Skipped = append(res.Skipped, Skipped{f.Name + "'s contract", why})
				continue
			}
			thms = append(thms, ts...)
			theoremsDivide = theoremsDivide || divides
		}
	}

	var b strings.Builder
	lang, tool := opts.Language, opts.Tool
	if lang == "" {
		lang = "Meow"
	}
	if tool == "" {
		tool = "meow"
	}
	fmt.Fprintf(&b, "-- Generated by `%s export lean`; written from a %s program, to be proved about in Lean.\n", tool, lang)
	var notes []string
	for _, g := range groups {
		for _, f := range g {
			bd := bodies[f.Name]
			// Functions that call each other are recursive too, though neither
			// calls itself.
			if (bd.recursive || len(g) > 1) && !contains(notes, noteRecursion) {
				notes = append(notes, noteRecursion)
			}
			if bd.divides && !contains(notes, noteDivision) {
				notes = append(notes, noteDivision)
			}
		}
	}
	if theoremsDivide && !contains(notes, noteDivision) {
		notes = append(notes, noteDivision)
	}
	for _, n := range notes {
		b.WriteString(strings.ReplaceAll(n, "Meow", lang) + "\n")
	}
	b.WriteString("\nnamespace " + lang + "\n")
	for _, g := range groups {
		b.WriteString("\n")
		if len(g) > 1 {
			b.WriteString("mutual\n")
		}
		for i, f := range g {
			if i > 0 {
				b.WriteString("\n")
			}
			b.WriteString(e.def(f, bodies[f.Name]))
			res.Exported = append(res.Exported, f.Name)
		}
		if len(g) > 1 {
			b.WriteString("end\n")
		}
	}
	if len(thms) > 0 {
		b.WriteString("\n-- Each theorem states a contract: the requires clauses are its hypotheses and the\n")
		b.WriteString("-- ensures clause its conclusion. Replace each `sorry` with a proof.\n")
		for _, th := range thms {
			b.WriteString("\n" + th)
		}
	}
	b.WriteString("\nend " + lang + "\n")
	res.Source = b.String()
	return res
}

const (
	noteRecursion = "-- Some functions are recursive. Lean must be shown that they terminate: supply the termination proof on the Lean side."
	noteDivision  = "-- Lean's fixed-width division returns 0 when it divides by zero, where Meow ends the program with a defect. A proof here does not cover a zero divisor."
)

func contains(xs []string, x string) bool {
	return slices.Contains(xs, x)
}

type exporter struct {
	info  *checker.TypeInfo
	funcs map[string]*ast.FuncStmt
	opts  Options
}

// body is a translated function: its term, and what it calls.
type body struct {
	term      string // a Lean term, possibly over several lines
	params    []param
	ret       string
	calls     map[string]bool
	recursive bool
	divides   bool
}

type param struct {
	name string
	typ  string
	src  types.Type // the type as the checker has it, which says where a uint is
}

// leanType writes a type as Lean's: a list is a List, a tuple a product.
func leanType(t types.Type) (lean, reason string) {
	switch tt := types.Unwrap(t).(type) {
	case types.IntType:
		return "Int64", ""
	case types.UIntType:
		// Not Lean's UInt64, which wraps around where an overflow of Meow's
		// uint is a defect: a Nat, with each parameter bounded by 2^64 in a
		// theorem.
		return "Nat", ""
	case types.BoolType:
		return "Bool", ""
	case types.FloatType:
		return "Float", ""
	case types.StringType:
		return "String", ""
	case nil:
		return "", "a type is unknown"
	case types.ListType:
		el, why := leanType(tt.Elem)
		if why != "" {
			return "", "it uses a list whose elements Lean cannot say: " + why
		}
		if strings.ContainsAny(el, " ") {
			el = "(" + el + ")"
		}
		return "List " + el, ""
	case types.TupleType:
		parts := make([]string, len(tt.Elems))
		for i, et := range tt.Elems {
			el, why := leanType(et)
			if why != "" {
				return "", fmt.Sprintf("it uses a tuple %s whose elements Lean cannot say: %s", t, why)
			}
			// × groups to the right, so a tuple inside a tuple is parenthesised.
			if strings.Contains(el, "×") {
				el = "(" + el + ")"
			}
			parts[i] = el
		}
		return strings.Join(parts, " × "), ""
	case types.MapType:
		return "", "it uses a basket (dict)"
	case types.KittyType, types.SumType, types.CollarType:
		return "", "it uses a struct (kitty) or a type of its own"
	}
	return "", fmt.Sprintf("the type %s is not supported", t)
}

// leanString writes a string as a Lean literal: the escapes Lean has, and \x for
// the other control characters, which are not Go's (`\a` is not one of them).
func leanString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

var leanReserved = map[string]bool{}

func init() {
	for w := range strings.FieldsSeq(`def theorem lemma fun let if then else match with where do end in mutual namespace
		open import instance structure inductive class example at from have show by return for while break continue
		variable universe section abbrev axiom partial unsafe private protected noncomputable macro syntax deriving
		attribute local set_option suffices calc this Type Prop Sort fun λ forall exists termination_by decreasing_by
		extends sorry opaque elab notation infix infixl infixr prefix postfix rec nomatch nofun using`) {
		leanReserved[w] = true
	}
}

// name writes an identifier, in «guillemets» when Lean reserves it.
func name(n string) string {
	if leanReserved[n] {
		return "«" + n + "»"
	}
	return n
}

// translator state for one function.
type fnTranslator struct {
	e    *exporter
	fn   *ast.FuncStmt
	ret  string
	b    *body
	vars map[string]string // a name in scope → its Lean type
	// result, when set, is what the name `result` stands for: the application
	// of the function to its parameters, inside an ensures clause.
	result string
	// joins counts the functions made for what follows an `if`.
	joins int
	// locals are the names the function binds anywhere in its body.
	locals map[string]bool
}

type unsupported struct{ reason string }

func (u *unsupported) Error() string { return u.reason }

func unsup(format string, args ...any) *unsupported {
	return &unsupported{fmt.Sprintf(format, args...)}
}

func (e *exporter) translate(fn *ast.FuncStmt) (b *body, why string) {
	ft, ok := e.info.FuncTypes[fn.Name]
	if !ok {
		return nil, "its type is unknown"
	}
	t := &fnTranslator{e: e, fn: fn, vars: map[string]string{}, b: &body{calls: map[string]bool{}}, locals: map[string]bool{}}
	boundNames(fn.Body, t.locals)
	for i, p := range fn.Params {
		if p.TypeAnn == nil {
			return nil, fmt.Sprintf("parameter %s has no type", p.Name)
		}
		lt, reason := leanType(ft.Params[i])
		if reason != "" {
			return nil, fmt.Sprintf("parameter %s: %s", p.Name, reason)
		}
		t.b.params = append(t.b.params, param{p.Name, lt, ft.Params[i]})
		t.vars[p.Name] = lt
	}
	ret, why := leanType(ft.Return)
	if why != "" {
		return nil, "its result: " + why
	}
	t.ret = ret
	t.b.ret = ret
	term, err := t.block(fn.Body, "")
	if err != nil {
		return nil, err.reason
	}
	t.b.term = term
	return t.b, ""
}

func indent(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = "  " + l
		}
	}
	return strings.Join(lines, "\n")
}

// block writes statements as one term: a `let` for a binding, an `if` for a
// condition. A run of statements that ends without returning falls through to
// tail, the term for whatever comes after it; with no tail that is an error.
//
// What follows an `if` is written once, in the scope the `if` is in, as a
// function the branches that fall through call. Appended to each branch it
// would be read inside the branch, where a binding made there could hide what
// it names, and a run of `if`s would write it again for every path.
func (t *fnTranslator) block(stmts []ast.Stmt, tail string) (string, *unsupported) {
	for i, stmt := range stmts {
		rest := stmts[i+1:]
		switch s := stmt.(type) {
		case *ast.ReturnStmt:
			if s.Value == nil {
				return "", unsup("a bare return")
			}
			term, _, err := t.expr(s.Value, 0)
			return term, err
		case *ast.VarStmt:
			v, vt, err := t.expr(s.Value, 0)
			if err != nil {
				return "", err
			}
			if s.Name == "_" {
				// A discarded value binds nothing and cannot change what a
				// pure function returns; it was read for what it must warn of.
				continue
			}
			// The checker's type is the binding's, not whatever Lean would
			// infer for the expression: `1 - 2` is a Nat to Lean unless it is
			// told.
			if ty, ok := t.e.info.ExprTypes[s.Value]; ok {
				if lt, why := leanType(ty); why == "" {
					vt = lt
				}
			}
			prev, had := t.vars[s.Name]
			t.vars[s.Name] = vt
			after, err := t.block(rest, tail)
			if had {
				t.vars[s.Name] = prev
			} else {
				delete(t.vars, s.Name)
			}
			if err != nil {
				return "", err
			}
			decl := fmt.Sprintf("let %s := %s", name(s.Name), v)
			if vt != "" {
				decl = fmt.Sprintf("let %s : %s := %s", name(s.Name), vt, v)
			}
			return decl + "\n" + after, nil
		case *ast.IfStmt:
			cond, _, err := t.expr(s.Condition, 0)
			if err != nil {
				return "", err
			}
			if !ast.ContainsReturn(s.Body) && !ast.ContainsReturn(s.ElseBody) {
				// Nothing in it can change what is returned, and it has no
				// effect; but what it does still has to be something Lean can
				// say, and a division in it still has to be warned of, so it is
				// read and its text thrown away.
				for _, br := range [][]ast.Stmt{s.Body, s.ElseBody} {
					if len(br) == 0 {
						continue
					}
					if _, berr := t.block(br, "()"); berr != nil {
						return "", berr
					}
				}
				continue
			}
			thenFalls, elseFalls := !ast.AlwaysReturns(s.Body), !ast.AlwaysReturns(s.ElseBody)
			join := tail
			prefix := ""
			needJoin := len(rest) > 0 &&
				((thenFalls && elseFalls) || (thenFalls && len(s.Body) > 0) || (elseFalls && len(s.ElseBody) > 0))
			if needJoin {
				k, kerr := t.block(rest, tail)
				if kerr != nil {
					return "", kerr
				}
				kn := t.joinName()
				prefix = fmt.Sprintf("let %s : Unit \u2192 %s := fun _ =>\n%s\n", kn, t.ret, indent(k))
				join = kn + " ()"
			}
			branch := func(body []ast.Stmt, falls bool) (string, *unsupported) {
				if len(rest) > 0 && falls && !needJoin {
					return t.block(rest, tail)
				}
				return t.block(body, join)
			}
			then, err := branch(s.Body, thenFalls)
			if err != nil {
				return "", err
			}
			other, err := branch(s.ElseBody, elseFalls)
			if err != nil {
				return "", err
			}
			return prefix + fmt.Sprintf("if %s then\n%s\nelse\n%s", cond, indent(then), indent(other)), nil
		case *ast.DestructStmt:
			v, _, err := t.expr(s.Value, 0)
			if err != nil {
				return "", err
			}
			pat, binds, err := t.leanPattern(s.Pattern, t.e.info.ExprTypes[s.Value], false)
			if err != nil {
				return "", err
			}
			restore := t.bind(binds)
			after, err := t.block(rest, tail)
			restore()
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("let %s := %s\n%s", pat, v, after), nil
		default:
			return "", unsup("it has a statement (%T) that is not supported", stmt)
		}
	}
	if tail != "" {
		return tail, nil
	}
	return "", unsup("a path through it ends without returning a value")
}

// joinName chooses a name for what follows an `if` that nothing the function
// binds or calls has.
func (t *fnTranslator) joinName() string {
	for {
		t.joins++
		n := fmt.Sprintf("__k%d", t.joins)
		if !t.nameTaken(n) {
			return n
		}
	}
}

var binOps = map[token.TokenType]string{
	token.PLUS: "+", token.MINUS: "-", token.STAR: "*", token.SLASH: "/", token.PERCENT: "%",
	token.EQ: "==", token.NEQ: "!=", token.LT: "<", token.GT: ">", token.LTE: "<=", token.GTE: ">=",
	token.AND: "&&", token.OR: "||",
}

func binPrec(t token.TokenType) int {
	switch t {
	case token.OR:
		return 30
	case token.AND:
		return 35
	case token.EQ, token.NEQ, token.LT, token.GT, token.LTE, token.GTE:
		return 50
	case token.PLUS, token.MINUS:
		return 65
	}
	return 70
}

const precApp, precAtom = 1024, 1025

// expr writes an expression and answers its Lean type when that is known.
// parent is the precedence of the context, for parentheses.
func (t *fnTranslator) expr(e ast.Expr, parent int) (term, typ string, err *unsupported) {
	wrap := func(s string, prec int) string {
		if parent > prec {
			return "(" + s + ")"
		}
		return s
	}
	switch e := e.(type) {
	case *ast.IntLit:
		return strconv.FormatInt(e.Value, 10), "", nil
	case *ast.UIntLit:
		return strconv.FormatUint(e.Value, 10), "", nil
	case *ast.FloatLit:
		s := strconv.FormatFloat(e.Value, 'f', -1, 64)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return s, "Float", nil
	case *ast.StringLit:
		return leanString(e.Value), "String", nil
	case *ast.BoolLit:
		return strconv.FormatBool(e.Value), "Bool", nil
	case *ast.ResultExpr:
		if t.result == "" {
			return "", "", unsup("the returned value is used where there is none")
		}
		rt, _ := leanType(t.e.info.FuncTypes[t.fn.Name].Return)
		if parent > precApp && strings.Contains(t.result, " ") {
			return "(" + t.result + ")", rt, nil
		}
		return t.result, rt, nil
	case *ast.Ident:
		if vt, ok := t.vars[e.Name]; ok {
			return name(e.Name), vt, nil
		}
		return "", "", unsup("the name %s is not a parameter or a local", e.Name)
	case *ast.UnaryExpr:
		if e.Op == token.NOT {
			r, rt, err := t.expr(e.Right, 1000)
			if err == nil && rt != "Bool" {
				// Meow reads `!x` of an int as whether x is zero; Lean's `!`
				// takes a Bool only.
				return "", "", unsup("the operand of ! in %s is not a bool", ast.ExprString(e))
			}
			return wrap("!"+r, 1000), "Bool", err
		}
		if lit, ok := e.Right.(*ast.IntLit); ok {
			return "(-" + strconv.FormatInt(lit.Value, 10) + ")", "", nil
		}
		r, rt, err := t.expr(e.Right, 1000)
		if strings.HasPrefix(r, "-") {
			// `--x` is a comment to Lean.
			r = "(" + r + ")"
		}
		return wrap("-"+r, 1000), rt, err
	case *ast.BinaryExpr:
		op, ok := binOps[e.Op]
		if !ok {
			return "", "", unsup("the operator in %s is not supported", ast.ExprString(e))
		}
		p := binPrec(e.Op)
		l, lt, err := t.expr(e.Left, p)
		if err != nil {
			return "", "", err
		}
		r, rt, err := t.expr(e.Right, p+1)
		if err != nil {
			return "", "", err
		}
		if e.Op == token.SLASH || e.Op == token.PERCENT {
			t.b.divides = true
		}
		if lt == "String" || rt == "String" {
			switch e.Op {
			case token.PLUS:
				op = "++"
			case token.EQ, token.NEQ:
			default:
				return "", "", unsup("the operator in %s is not supported on strings", ast.ExprString(e))
			}
		}
		typ := lt
		if typ == "" {
			typ = rt
		}
		switch e.Op {
		case token.EQ, token.NEQ, token.LT, token.GT, token.LTE, token.GTE, token.AND, token.OR:
			typ = "Bool"
		}
		return wrap(l+" "+op+" "+r, p), typ, nil
	case *ast.CallExpr:
		id, ok := e.Fn.(*ast.Ident)
		if !ok {
			return "", "", unsup("a call of %s is not supported", ast.ExprString(e.Fn))
		}
		callee, ok := t.e.funcs[id.Name]
		if !ok || !t.e.info.FuncRefs[id] {
			return "", "", unsup("it calls %s, which is a builtin or not a function it can see", id.Name)
		}
		if callee.Effect {
			return "", "", unsup("it calls %s, which has side effects", id.Name)
		}
		if len(e.Args) != len(callee.Params) {
			return "", "", unsup("the call %s is not fully applied", ast.ExprString(e))
		}
		t.b.calls[id.Name] = true
		if id.Name == t.fn.Name {
			t.b.recursive = true
		}
		parts := []string{name(id.Name)}
		for _, a := range e.Args {
			s, _, err := t.expr(a, precAtom)
			if err != nil {
				return "", "", err
			}
			parts = append(parts, s)
		}
		ft := t.e.info.FuncTypes[id.Name]
		rt, _ := leanType(ft.Return)
		return wrap(strings.Join(parts, " "), precApp), rt, nil
	case *ast.MatchExpr:
		return t.match(e, parent)
	case *ast.TupleLit:
		parts := make([]string, len(e.Elems))
		for i, el := range e.Elems {
			s, _, err := t.expr(el, 0)
			if err != nil {
				return "", "", err
			}
			parts[i] = s
		}
		return "(" + strings.Join(parts, ", ") + ")", t.typeOf(e), nil
	case *ast.ListLit:
		parts := make([]string, len(e.Items))
		for i, it := range e.Items {
			s, _, err := t.expr(it, 0)
			if err != nil {
				return "", "", err
			}
			parts[i] = s
		}
		lit := "[" + strings.Join(parts, ", ") + "]"
		// Lean would read a list of numerals as a list of Nat; the checker's
		// type says which list it is. The checker leaves the elements of an
		// empty list unknown, and Lean takes them from where it stands: the
		// result of the function, or the other side of ==.
		lt := t.typeOf(e)
		if lt == "" {
			if len(parts) > 0 {
				return "", "", unsup("the type of the list %s is unknown", ast.ExprString(e))
			}
			return lit, "", nil
		}
		return fmt.Sprintf("(%s : %s)", lit, lt), lt, nil
	}
	return "", "", unsup("the expression %s is not supported", ast.ExprString(e))
}

// match writes a peek as a Lean `match` when its arms are literals and `_`,
// and as a chain of `if`s when they are ranges or have guards, which a Lean
// pattern cannot say.
func (t *fnTranslator) match(e *ast.MatchExpr, parent int) (term, typ string, bad *unsupported) {
	if takesApart(e) {
		return t.structuredMatch(e, parent)
	}
	subj, st, err := t.expr(e.Subject, 0)
	if err != nil {
		return "", "", err
	}
	if st == "" {
		// Built from literals alone, the subject has no type Lean can see and
		// would be a Nat, where `1 - 2` is 0; it is given the checker's type.
		if ty, ok := t.e.info.ExprTypes[e.Subject]; ok {
			if lt, why := leanType(ty); why == "" {
				subj = fmt.Sprintf("(%s : %s)", subj, lt)
				st = lt
			}
		}
	}
	simple := true
	for _, a := range e.Arms {
		switch p := a.Pattern.(type) {
		case *ast.LiteralPattern:
			// A name or an expression in a pattern is compared with the subject
			// in Meow, where Lean would bind it; only a literal is a pattern.
			if !isLeanLiteral(p.Value) {
				simple = false
			}
			if st != "" && !fitsLean(p.Value, st) {
				return "", "", unsup("a peek pattern %s does not fit the type %s of what is matched", ast.ExprString(p.Value), st)
			}
		case *ast.WildcardPattern:
		case *ast.RangePattern:
			simple = false
			if st != "" && (!fitsLean(p.Low, st) || !fitsLean(p.High, st)) {
				return "", "", unsup("a peek range %s..%s has a bound that does not fit the type %s of what is matched", ast.ExprString(p.Low), ast.ExprString(p.High), st)
			}
		default:
			if _, ok := a.Pattern.(*ast.TuplePattern); ok {
				return "", "", unsup("a tuple pattern is not supported: tuples are not something Lean export can say")
			}
			return "", "", unsup("a peek pattern (%T) that is not a literal, a range or _ is not supported", a.Pattern)
		}
		if a.Guard != nil {
			simple = false
		}
	}
	if simple {
		var b strings.Builder
		fmt.Fprintf(&b, "match %s with", subj)
		for _, a := range e.Arms {
			pat := "_"
			if lp, ok := a.Pattern.(*ast.LiteralPattern); ok {
				p, _, err := t.expr(lp.Value, 0)
				if err != nil {
					return "", "", err
				}
				pat = p
			}
			body, bt, err := t.expr(a.Body, 1)
			if err != nil {
				return "", "", err
			}
			if typ == "" {
				typ = bt
			}
			fmt.Fprintf(&b, "\n| %s => %s", pat, body)
		}
		s := b.String()
		if parent > 0 {
			s = "(" + s + ")"
		}
		return s, typ, nil
	}

	// The subject is named once, so that it is worked out once, under a name
	// that nothing the function binds already has.
	binder := "__s"
	for t.nameTaken(binder) {
		binder += "_"
	}
	var conds, bodies []string
	for _, a := range e.Arms {
		cond := "true"
		switch p := a.Pattern.(type) {
		case *ast.LiteralPattern:
			lit, _, err := t.expr(p.Value, 51)
			if err != nil {
				return "", "", err
			}
			cond = fmt.Sprintf("%s == %s", binder, lit)
		case *ast.RangePattern:
			lo, _, err := t.expr(p.Low, 51)
			if err != nil {
				return "", "", err
			}
			hi, _, err := t.expr(p.High, 51)
			if err != nil {
				return "", "", err
			}
			cond = fmt.Sprintf("%s <= %s && %s <= %s", lo, binder, binder, hi)
		}
		if a.Guard != nil {
			g, _, err := t.expr(a.Guard, 36)
			if err != nil {
				return "", "", err
			}
			if cond == "true" {
				cond = g
			} else {
				cond = fmt.Sprintf("(%s) && %s", cond, g)
			}
		}
		body, bt, err := t.expr(a.Body, 1)
		if err != nil {
			return "", "", err
		}
		if typ == "" {
			typ = bt
		}
		conds = append(conds, cond)
		bodies = append(bodies, body)
	}
	if len(conds) == 0 || conds[len(conds)-1] != "true" {
		return "", "", unsup("its peek must end with an arm that matches everything (_)")
	}
	out := bodies[len(bodies)-1]
	for i := len(conds) - 2; i >= 0; i-- {
		out = fmt.Sprintf("if %s then %s else %s", conds[i], bodies[i], out)
	}
	_ = st
	s := fmt.Sprintf("let %s := %s\n%s", binder, subj, out)
	if parent > 0 {
		s = "(" + s + ")"
	}
	return s, typ, nil
}

// nameTaken reports whether a name is one the function binds or calls, which a
// name made up for the translation must not hide.
func (t *fnTranslator) nameTaken(n string) bool {
	if _, bound := t.vars[n]; bound {
		return true
	}
	if t.locals[n] {
		return true
	}
	_, fn := t.e.funcs[n]
	return fn
}

// boundNames lists every name a run of statements binds, at any depth, a name
// a pattern binds included, so a name made up outside a branch is not hidden by
// one bound inside it.
func boundNames(stmts []ast.Stmt, into map[string]bool) {
	for _, stmt := range stmts {
		for n := range ast.Preorder(stmt) {
			switch s := n.(type) {
			case *ast.VarStmt:
				into[s.Name] = true
			case *ast.BindPattern:
				into[s.Name] = true
			}
		}
	}
}

// uintBound is the statement that every uint inside the value v of type t is
// below 2^64, or "" when t holds none. A tuple is bounded part by part (a
// tuple of Lean is a pair nested to the right, so the parts are v.1, v.2.1 and
// so on), and a litter by `∀ e ∈ v`, where fresh names the bound variable.
// depth keeps the variables of litters inside litters apart.
func uintBound(t types.Type, v string, fresh func() string, depth int) string {
	switch tt := types.Unwrap(t).(type) {
	case types.UIntType:
		return v + " < 2 ^ 64"
	case types.TupleType:
		var parts []string
		for i, el := range tt.Elems {
			// The last part is the whole rest of the pair, and the others its first.
			path := v + strings.Repeat(".2", i)
			if i < len(tt.Elems)-1 {
				path += ".1"
			}
			if b := uintBound(el, path, fresh, depth); b != "" {
				if strings.Contains(b, "∀") && len(tt.Elems) > 1 {
					b = "(" + b + ")"
				}
				parts = append(parts, b)
			}
		}
		return strings.Join(parts, " ∧ ")
	case types.ListType:
		x := fresh() + strings.Repeat("'", depth)
		if b := uintBound(tt.Elem, x, fresh, depth+1); b != "" {
			return fmt.Sprintf("∀ %s ∈ %s, %s", x, v, b)
		}
	}
	return ""
}

// isLeanLiteral reports whether a pattern's value is a literal Lean can match.
func isLeanLiteral(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.IntLit, *ast.UIntLit, *ast.BoolLit, *ast.StringLit:
		return true
	case *ast.UnaryExpr:
		_, ok := e.Right.(*ast.IntLit)
		return ok && e.Op == token.MINUS
	}
	return false
}

// fitsLean reports whether an integer literal in a pattern is a value the Lean
// type of what is matched can hold. Meow compares it with the subject exactly,
// and Lean would wrap it into the type's width, so one that does not fit is
// refused.
func fitsLean(e ast.Expr, typ string) bool {
	var bits int
	signed := false
	switch typ {
	case "Int8":
		bits, signed = 8, true
	case "Int16":
		bits, signed = 16, true
	case "Int32":
		bits, signed = 32, true
	case "Int64":
		bits, signed = 64, true
	case "UInt8":
		bits = 8
	case "UInt16":
		bits = 16
	case "UInt32":
		bits = 32
	case "UInt64":
		bits = 64
	default:
		return true
	}
	var v int64
	neg := false
	switch e := e.(type) {
	case *ast.IntLit:
		v = e.Value
	case *ast.UnaryExpr:
		lit, ok := e.Right.(*ast.IntLit)
		if !ok || e.Op != token.MINUS {
			return true
		}
		v, neg = lit.Value, true
	default:
		return true
	}
	switch {
	case neg && !signed:
		return v == 0
	case neg:
		return bits == 64 || v <= int64(1)<<(bits-1)
	case bits == 64:
		return !signed || v >= 0
	case signed:
		return v < int64(1)<<(bits-1)
	}
	return v < int64(1)<<bits
}

// def writes one function.
func (e *exporter) def(fn *ast.FuncStmt, b *body) string {
	var head strings.Builder
	fmt.Fprintf(&head, "def %s", name(fn.Name))
	for _, p := range b.params {
		fmt.Fprintf(&head, " (%s : %s)", name(p.name), p.typ)
	}
	fmt.Fprintf(&head, " : %s :=", b.ret)
	if !strings.Contains(b.term, "\n") {
		return head.String() + " " + b.term + "\n"
	}
	return head.String() + "\n" + indent(b.term) + "\n"
}

// theorems writes the contract of fn as theorems: one per ensures clause, with
// every requires clause a hypothesis and the clause's `result` the application
// of the function to its parameters. The reason comes back instead when a
// clause cannot be written, or calls a function that was not exported. divides
// says whether a clause divides, which the file has to warn of as it does of a
// definition that does.
//
// taken holds the names a theorem or a hypothesis must not have: the
// definitions, and the theorems written so far.
func (e *exporter) theorems(fn *ast.FuncStmt, bodies map[string]*body, taken map[string]bool) (thms []string, divides bool, reason string) {
	if len(fn.Ensures) == 0 {
		return nil, false, ""
	}
	b := bodies[fn.Name]
	var binders strings.Builder
	args := []string{name(fn.Name)}
	vars := map[string]string{}
	local := map[string]bool{}
	for _, p := range b.params {
		fmt.Fprintf(&binders, " (%s : %s)", name(p.name), p.typ)
		args = append(args, name(p.name))
		vars[p.name] = p.typ
		local[p.name] = true
	}
	call := strings.Join(args, " ")

	clause := func(x ast.Expr, result string) (string, string) {
		t := &fnTranslator{e: e, fn: fn, vars: vars, b: &body{calls: map[string]bool{}}, result: result}
		s, _, err := t.expr(x, 0)
		if err != nil {
			return "", "its contract: " + err.reason
		}
		for c := range t.b.calls {
			if _, ok := bodies[c]; !ok {
				return "", fmt.Sprintf("its contract calls %s, which cannot be exported", c)
			}
		}
		divides = divides || t.b.divides
		return s, ""
	}

	// A hypothesis is named so that it hides neither a parameter nor a function.
	hyp := func(i int) string {
		n := fmt.Sprintf("h%d", i)
		for local[n] || taken[n] {
			n += "_"
		}
		return n
	}
	var hyps strings.Builder
	// A uint is a Nat here, which has no top: the theorem is about the values
	// a uint can hold, so each uint, wherever it sits in a parameter (in a
	// tuple, in a litter), is below 2^64.
	for _, p := range b.params {
		bound := uintBound(p.src, name(p.name), func() string {
			n := "e"
			for local[n] || taken[n] || n == p.name {
				n += "_"
			}
			return n
		}, 0)
		if bound == "" {
			continue
		}
		n := p.name + "_lt"
		for local[n] || taken[n] {
			n += "_"
		}
		local[n] = true
		fmt.Fprintf(&hyps, " (%s : %s)", name(n), bound)
	}
	for i, r := range fn.Requires {
		s, why := clause(r, "")
		if why != "" {
			return nil, false, why
		}
		fmt.Fprintf(&hyps, " (%s : %s)", hyp(i+1), s)
	}
	var out []string
	for i, en := range fn.Ensures {
		s, why := clause(en, call)
		if why != "" {
			return nil, false, why
		}
		tn := fmt.Sprintf("%s_ensures_%d", fn.Name, i+1)
		for taken[tn] {
			tn += "_"
		}
		taken[tn] = true
		out = append(out, fmt.Sprintf("theorem %s%s%s : %s := by sorry\n", tn, binders.String(), hyps.String(), s))
	}
	return out, divides, ""
}

// groups orders the exported functions so that each comes after those it
// calls, and gathers mutually recursive ones into one group: the strongly
// connected components of the call graph, callees first.
func (e *exporter) groups(order []*ast.FuncStmt, bodies map[string]*body) [][]*ast.FuncStmt {
	byName := map[string]*ast.FuncStmt{}
	var names []string
	for _, f := range order {
		if _, ok := bodies[f.Name]; ok {
			byName[f.Name] = f
			names = append(names, f.Name)
		}
	}
	index := map[string]int{}
	low := map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	var out [][]*ast.FuncStmt
	counter := 0
	var visit func(n string)
	visit = func(n string) {
		counter++
		index[n], low[n] = counter, counter
		stack = append(stack, n)
		onStack[n] = true
		callees := make([]string, 0, len(bodies[n].calls))
		for c := range bodies[n].calls {
			callees = append(callees, c)
		}
		sort.Strings(callees)
		for _, c := range callees {
			if _, seen := index[c]; !seen {
				visit(c)
				low[n] = min(low[n], low[c])
			} else if onStack[c] {
				low[n] = min(low[n], index[c])
			}
		}
		if low[n] == index[n] {
			var comp []string
			for {
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[top] = false
				comp = append(comp, top)
				if top == n {
					break
				}
			}
			// Source order inside a group.
			sort.Slice(comp, func(i, j int) bool { return pos(names, comp[i]) < pos(names, comp[j]) })
			g := make([]*ast.FuncStmt, len(comp))
			for i, c := range comp {
				g[i] = byName[c]
			}
			out = append(out, g)
		}
	}
	for _, n := range names {
		if _, seen := index[n]; !seen {
			visit(n)
		}
	}
	return out
}

func pos(names []string, n string) int {
	for i, x := range names {
		if x == n {
			return i
		}
	}
	return -1
}
