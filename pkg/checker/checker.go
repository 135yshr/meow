// Package checker is the gradual type checker: it resolves what each name
// reaches and the types codegen and the interpreter build on.
package checker

import (
	"fmt"
	"slices"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/builtins"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// TypeInfo stores resolved type information for AST nodes.
type TypeInfo struct {
	ExprTypes   map[ast.Expr]types.Type
	VarTypes    map[string]types.Type
	FuncTypes   map[string]types.FuncType
	KittyTypes  map[string]types.KittyType
	AliasTypes  map[string]types.AliasType
	CollarTypes map[string]types.CollarType
	TrickTypes  map[string]types.TrickType
	LearnImpls  map[string]map[string]types.FuncType // typeName → methodName → FuncType
	ImportNames map[string]string                    // effective name → package path
	// FuncRefs holds the identifier occurrences that name a top-level function
	// rather than something written inside a body that took the name over.
	//
	// Which declaration a name reaches is settled here, in the scope it was
	// written in, and cannot be worked out again from its type: a local holding
	// a function has the same type as the function it shadows.
	FuncRefs map[*ast.Ident]bool
	// BuiltinRefs holds the identifier occurrences that name a builtin rather
	// than something a binding took the name over with. Told apart the same way
	// FuncRefs is, and for the same reason: a local holding a function of one
	// argument has the type `upper` has.
	BuiltinRefs map[*ast.Ident]bool
	// TakenByBinding holds the identifier occurrences, in call position, whose
	// name a binding has taken over from a builtin or from a kitty or collar
	// constructor.
	//
	// A backend cannot work this out from the name: `upper` is the builtin's
	// name whether or not something is bound under it, and both backends used
	// to answer a call from their own tables before looking at what the program
	// bound, which is what #154 was. Recorded here, the scope the call was
	// written in settles it once for both of them.
	TakenByBinding map[*ast.Ident]bool
	// TailCalls holds the `bring f(...)` statements of a top-level function f
	// that call f itself with every argument. Such a call is the last thing f
	// does, so both backends run it by starting f over with the new arguments
	// instead of growing the stack: a recursion written this way runs in
	// constant space however deep it goes.
	TailCalls map[*ast.ReturnStmt]bool
	// SumTypes holds the sum kitties by name. Each variant of one is also in
	// KittyTypes, under its own name, as the struct kitty it constructs.
	SumTypes map[string]types.SumType
	// VariantSum names the sum kitty each variant belongs to.
	VariantSum map[string]string
	// VariantRefs holds the identifier occurrences, in value position, that
	// reach a variant's constructor: None as a value, or Some handed on as a
	// function. A backend builds the value there instead of reading a variable.
	VariantRefs map[*ast.Ident]bool
	// Conversions holds the calls that convert a number to another numeric
	// type, as `uint8(x)` does in Whisker, by the type converted to.
	Conversions map[*ast.CallExpr]types.Type
	// FailReturns holds the `bring` statements, in a function that declares it
	// may fail (`int | error`, or `error`), whose value may be an error: one
	// received in a handler, or a result of try. Returning an error from such a
	// function fails with that error, as in Go, so a backend raises the value
	// there instead of handing it back as an ordinary value.
	FailReturns map[*ast.ReturnStmt]bool
	// Sized reports whether the program uses a sized numeric type anywhere.
	// A meow program never does, which lets a backend skip asking.
	Sized bool
}

// NewTypeInfo creates an empty TypeInfo.
func NewTypeInfo() *TypeInfo {
	return &TypeInfo{
		ExprTypes:      make(map[ast.Expr]types.Type),
		VarTypes:       make(map[string]types.Type),
		FuncTypes:      make(map[string]types.FuncType),
		KittyTypes:     make(map[string]types.KittyType),
		SumTypes:       make(map[string]types.SumType),
		VariantSum:     make(map[string]string),
		VariantRefs:    make(map[*ast.Ident]bool),
		Conversions:    make(map[*ast.CallExpr]types.Type),
		AliasTypes:     make(map[string]types.AliasType),
		CollarTypes:    make(map[string]types.CollarType),
		TrickTypes:     make(map[string]types.TrickType),
		LearnImpls:     make(map[string]map[string]types.FuncType),
		ImportNames:    make(map[string]string),
		FuncRefs:       make(map[*ast.Ident]bool),
		BuiltinRefs:    make(map[*ast.Ident]bool),
		TakenByBinding: make(map[*ast.Ident]bool),
		TailCalls:      make(map[*ast.ReturnStmt]bool),
		FailReturns:    make(map[*ast.ReturnStmt]bool),
	}
}

// TypeError represents a type checking error.
type TypeError struct {
	Pos     token.Position
	Message string
}

func (e *TypeError) Error() string {
	return fmt.Sprintf("%s: Hiss! %s, nya~", e.Pos, e.Message)
}

// Checker performs type checking on a Meow AST.
type Checker struct {
	info              *TypeInfo
	errors            []*TypeError
	scopes            []map[string]types.Type
	currentReturnType types.Type // return type of the function currently being checked
	// contractResult says what a bare `result` that nothing defines means in
	// the contract clause being read: "" outside a clause, "requires" in a
	// precondition, "void" in a postcondition of a function that returns no
	// value. It only chooses which message an undefined `result` gets.
	contractResult string
	// inContractClause is set while any contract clause is read.
	inContractClause bool
	// contractFn is the function the clause being read belongs to: a `?` in the
	// clause itself has nowhere to go, while one in a lambda or a function the
	// clause declares returns from that function.
	contractFn *fnContext
	pureFuncs  map[string]bool // names of functions declared with the trill modifier
	// learnSigs holds the method signatures each groom block gives a type,
	// gathered before any body is checked so that a pose can be tested
	// structurally wherever it is used.
	learnSigs map[string]map[string]types.FuncType
	// topLevelNames are the bindings written at the top level of the program.
	// They are nameable from a function written above them, because the binding
	// still runs before the call does.
	topLevelNames map[string]bool
	// goImports are the names of the packages written as `nab go`, which are
	// not Meow's own whatever their path says.
	goImports map[string]bool
	// loopDepth counts the purr loops enclosing the statement being checked, so
	// that bolt and slink can be refused where there is no loop to leave. It is
	// saved and cleared when a function or lambda body is entered, because a
	// loop outside is not one the body can bolt from — Go would reject the
	// generated break, and the interpreter would unwind past the loop.
	loopDepth int
	// inHandler is set while the block of `x ~> err { ... }` is checked, in
	// which bring, bolt and slink are refused for now: the block is a function
	// the expression calls, so they would leave it and not the code around it.
	// Entering a function or lambda body clears it, as it clears loopDepth.
	inHandler bool
	// lazy is above zero while a part is checked that may not run (the right of
	// and/or, the default of a catch, an arm of a match) or that runs again each
	// turn (a loop's condition); `?` is refused in it.
	lazy int
	// pipedInto holds the calls that a pipe hands its left-hand value to, and
	// that value. It is an argument the call does not write down, so counting
	// or checking a call's arguments has to know about it: `xs |=| lick(f)`
	// reaches lick with two, and `"x" |=| f(2)` hands f "x" before 2.
	pipedInto map[*ast.CallExpr]ast.Expr
	// dialect is the dialect the program is written in; nil is meow, whose
	// builtin names are the canonical ones.
	dialect *dialect.Dialect
	// builtinIdents are the identifiers that reached a builtin, rewritten to
	// its canonical name once checking is done.
	builtinIdents map[*ast.Ident]bool
	// fn is the function or lambda whose body is being checked, or nil at the
	// top level. It decides where `?` and a failing statement are allowed.
	fn *fnContext
	// callees names what each call of a function that may fail calls, so that
	// a message can say which call it is about.
	callees map[ast.Expr]string
	// noValueCalls names, for each `?` or catch of a result that holds no value
	// on success, what it was a result of: an expression with no value.
	noValueCalls map[ast.Expr]string
	// bigLits are the integer literals too large for int that no uint64
	// context has claimed yet. Whatever is left once checking is done is an
	// error.
	bigLits map[*ast.IntLit]bool
	// inferred are the functions written with no result type that may fail,
	// found before any body is checked.
	inferred map[*ast.FuncStmt]bool
	// probe is set on a checker that only looks: it leaves the tree as it
	// found it, and records in evidence which functions may fail.
	probe    bool
	evidence map[*ast.FuncStmt]bool
}

// enterLoop counts a loop for bolt and slink, returning a function that
// restores the previous count.
func (c *Checker) enterLoop() func() {
	c.loopDepth++
	return func() { c.loopDepth-- }
}

// leaveLoops forgets the enclosing loops for the duration of a function or
// lambda body, returning a function that restores them.
func (c *Checker) leaveLoops() func() {
	prev, prevHandler, prevLazy := c.loopDepth, c.inHandler, c.lazy
	c.loopDepth, c.inHandler, c.lazy = 0, false, 0
	return func() { c.loopDepth, c.inHandler, c.lazy = prev, prevHandler, prevLazy }
}

// lazily checks a part of an expression that may not run, or runs again each
// turn, so that a `?` in it can be refused: the failure it passes on is worked
// out ahead of the statement, which only a part that always runs once can be.
func (c *Checker) lazily(check func() types.Type) types.Type {
	c.lazy++
	defer func() { c.lazy-- }()
	return check()
}

// NewWithDialect creates a checker for a program written in the given dialect.
// The dialect decides which names reach which builtin: Whisker's `print` is
// meow's `nya`. Every name that reaches a builtin is rewritten to the
// builtin's canonical name once the program is checked, so codegen and the
// interpreter see canonical names whatever the dialect.
func NewWithDialect(d *dialect.Dialect) *Checker {
	c := New()
	if d != dialect.Meow {
		c.dialect = d
	}
	return c
}

// builtinOf answers which builtin a name, as the program writes it, reaches
// when nothing has taken it over — by the builtin's canonical name.
func (c *Checker) builtinOf(name string) (string, bool) {
	if c.dialect == nil {
		return name, builtins.Known(name)
	}
	return c.dialect.Builtin(name)
}

// canon is the canonical name of the builtin a name reaches, or "".
func (c *Checker) canon(name string) string {
	b, ok := c.builtinOf(name)
	if !ok {
		return ""
	}
	return b
}

// noteBuiltin records an identifier that reaches a builtin, to be rewritten to
// the builtin's canonical name once checking is done.
func (c *Checker) noteBuiltin(ident *ast.Ident) {
	if c.dialect != nil {
		c.builtinIdents[ident] = true
	}
}

// canonicalizeBuiltins rewrites every identifier that reached a builtin to the
// builtin's canonical name.
func (c *Checker) canonicalizeBuiltins() {
	for ident := range c.builtinIdents {
		if name := c.canon(ident.Name); name != "" {
			ident.Name = name
		}
	}
}

// term is the program's dialect's word for what meow calls word, for an error
// message: Whisker's for bring is return.
func (c *Checker) term(word string) string {
	if c.dialect == nil {
		return word
	}
	return c.dialect.Term(word)
}

// typeName names a type the way the program's dialect writes it: Whisker's
// fn(int) int for meow's paw(int) int. A declared type keeps its own name.
func (c *Checker) typeName(t types.Type) string {
	return types.Spell(t, c.term)
}

// New creates a new Checker for a meow program.
func New() *Checker {
	c := &Checker{
		info:          NewTypeInfo(),
		pureFuncs:     make(map[string]bool),
		topLevelNames: make(map[string]bool),
		pipedInto:     make(map[*ast.CallExpr]ast.Expr),
		builtinIdents: make(map[*ast.Ident]bool),
		bigLits:       make(map[*ast.IntLit]bool),
		callees:       make(map[ast.Expr]string),
		noValueCalls:  make(map[ast.Expr]string),
		inferred:      make(map[*ast.FuncStmt]bool),
		evidence:      make(map[*ast.FuncStmt]bool),
	}
	c.pushScope()
	return c
}

func (c *Checker) pushScope() {
	c.scopes = append(c.scopes, make(map[string]types.Type))
}

func (c *Checker) popScope() {
	c.scopes = c.scopes[:len(c.scopes)-1]
}

func (c *Checker) define(name string, t types.Type) {
	c.scopes[len(c.scopes)-1][name] = t
}

// declaredInOuterScope reports whether name is bound in any scope enclosing the
// current one.
func (c *Checker) declaredInOuterScope(name string) bool {
	for i := len(c.scopes) - 2; i >= 0; i-- {
		if _, ok := c.scopes[i][name]; ok {
			return true
		}
	}
	return false
}

// reachesTopLevelFunc reports whether a name still reaches the top-level
// function of that name here.
//
// Top-level declarations live in the outermost scope, so a name bound anywhere
// deeper has been taken over by something written inside a body — a binding, a
// parameter, a nested meow — and no longer means the function.
func (c *Checker) reachesTopLevelFunc(name string, ft types.FuncType) bool {
	for i := len(c.scopes) - 1; i >= 1; i-- {
		if _, shadowed := c.scopes[i][name]; shadowed {
			return false
		}
	}
	t, declared := c.scopes[0][name]
	if !declared {
		return false
	}
	found, isFunc := t.(types.FuncType)
	return isFunc && found.Equals(ft)
}

// reachesBuiltin reports whether a name still reaches the builtin of that name
// here.
//
// A builtin is declared in no scope at all — `known` answers for it separately
// — so anything bound under that name, at any depth, has taken it over. A
// top-level binding counts even before the statement that scopes it has been
// reached: it is hoisted to package scope, so a function written above it can
// still read it once it runs — topLevelNames is the pre-pass that already
// knows this, for the same reason reachesTopLevelFunc does not need it.
//
// This answers for a name wherever it is written. A call used to reach the
// builtin whatever was bound — both backends read their own tables first — so
// `nyan upper = paw(s) { ... }` left the lambda unreachable while the spec said
// the binding won. One rule now covers the read and the call (#154).
func (c *Checker) reachesBuiltin(name string) bool {
	_, ok := c.builtinOf(name)
	return ok && !c.bound(name) && !c.topLevelNames[name]
}

// reachesConstructor reports whether a name still reaches the kitty or collar
// constructor of that name here.
//
// A constructor is declared in no scope either — it is registered by its kitty
// or collar statement — so the same rule a builtin gets applies: anything bound
// under the name, at any depth or at the top level, has taken it over.
func (c *Checker) reachesConstructor(name string) bool {
	if _, ok := c.info.KittyTypes[name]; !ok {
		if _, ok := c.info.CollarTypes[name]; !ok {
			return false
		}
	}
	return !c.bound(name) && !c.topLevelNames[name]
}

// noteCallResolution records a call whose bare name a binding has taken over
// from a builtin or a constructor, so that neither backend answers it from its
// own table.
func (c *Checker) noteCallResolution(ident *ast.Ident) {
	// A canonical builtin name is shadowable in any dialect: in one that
	// spells the builtin another way, a binding called `nya` would otherwise
	// be taken for meow's nya once names are made canonical.
	_, isBuiltin := c.builtinOf(ident.Name)
	shadowable := isBuiltin || builtins.Known(ident.Name)
	if !shadowable {
		_, isKitty := c.info.KittyTypes[ident.Name]
		_, isCollar := c.info.CollarTypes[ident.Name]
		shadowable = isKitty || isCollar
	}
	if shadowable && !c.reachesBuiltin(ident.Name) && !c.reachesConstructor(ident.Name) {
		c.info.TakenByBinding[ident] = true
	}
}

// checkBuiltinArity reports a builtin called with the wrong number of
// arguments.
//
// The wording is the one `meowrt.BuiltinFunc` uses for a builtin held as a
// value, so a program is told the same thing wherever the count is noticed.
// Said here it also carries a position in the .nyan file, where the CLI used
// to let the Go compiler answer — `not enough arguments in call to meow.Lower`
// naming a line of generated code — and the playground answered with a Furball
// `~>` could catch. That was the same program being a build failure on one
// backend and a recoverable value on the other (#155).
func (c *Checker) checkBuiltinArity(ident *ast.Ident, got int) {
	if !c.reachesBuiltin(ident.Name) {
		return
	}
	if want, wrong := builtins.Wrong(c.canon(ident.Name), got); wrong {
		c.addError(ident.Token.Pos, "%s requires %d argument(s), got %d", ident.Name, want, got)
	}
}

// pipedArgs counts the arguments a call is handed that are not written in it:
// one, when a pipe hands it the value on the pipe's left.
func (c *Checker) pipedArgs(e *ast.CallExpr) int {
	if _, piped := c.pipedInto[e]; piped {
		return 1
	}
	return 0
}

// callArgs answers the arguments a call is handed, in order: the value a pipe
// hands it first, when there is one, then those written in it. Both backends
// call with exactly these, so a call is checked against them.
func (c *Checker) callArgs(e *ast.CallExpr) []ast.Expr {
	left, piped := c.pipedInto[e]
	if !piped {
		return e.Args
	}
	args := make([]ast.Expr, 0, len(e.Args)+1)
	args = append(args, left)
	return append(args, e.Args...)
}

func (c *Checker) lookup(name string) types.Type {
	for _, scope := range slices.Backward(c.scopes) {
		if t, ok := scope[name]; ok {
			return t
		}
	}
	return types.AnyType{}
}

// bound reports whether name is bound in any enclosing scope.
func (c *Checker) bound(name string) bool {
	for _, scope := range slices.Backward(c.scopes) {
		if _, ok := scope[name]; ok {
			return true
		}
	}
	return false
}

// spelledHint points a name the dialect spells differently at its spelling:
// a meow builtin written in another dialect, such as to_string in Whisker,
// which writes string(v). Empty for any other name.
func (c *Checker) spelledHint(name string) string {
	if hint := c.removedHint(name); hint != "" {
		return hint
	}
	if c.dialect == nil {
		return ""
	}
	// What is left of a recover the parser could not read as one.
	if name == "recover" {
		return "; recover is gone: write x catch fallback, or x catch err { ... } to handle the error"
	}
	if !builtins.Known(name) {
		return ""
	}
	if spelled, ok := c.dialect.BuiltinName(name); ok && spelled != name {
		return fmt.Sprintf("; use %s", spelled)
	}
	return ""
}

// removedHint answers, for a name that stood for a builtin until #253 and is
// now nothing, what to write instead, in the dialect's own words: Whisker's
// fail, try and is_error, meow's gag and is_furball. Each is the name of
// nothing now, so a program that defines its own is unaffected; the hint is
// only for the one that did not. Empty for any other name, and for a word
// that never was a builtin of the dialect (meow never had try).
func (c *Checker) removedHint(name string) string {
	whisker := c.catchWord() == "catch"
	handle := "x ~> fallback, or x ~> err { ... }"
	if whisker {
		handle = "x catch fallback, or x catch err { ... }"
	}
	switch {
	case whisker && name == "reduce":
		return "; reduce is now fold: write fold(list, init, fn)"
	case whisker && name == "fail":
		return "; fail is gone: write `return err(...)` to fail the function"
	case whisker && (name == "try" || name == "is_error"),
		!whisker && (name == "gag" || name == "is_furball"):
		return fmt.Sprintf("; %s is gone: a call that may fail is a result already, so handle it where it is called with %s", name, handle)
	}
	return ""
}

// known reports whether name refers to something the program can name: a
// binding, a function, a type constructor, an imported package, or a builtin.
//
// Names that are none of these used to reach the Go compiler untouched, so a
// misspelled builtin surfaced as `undefined: keys` — generated Go leaking
// through the abstraction, with no Meow source position. The playground
// interpreter has always answered "undefined variable", which is what this
// reports.
func (c *Checker) known(name string) bool {
	if c.bound(name) {
		return true
	}
	if _, ok := c.info.FuncTypes[name]; ok {
		return true
	}
	if _, ok := c.info.KittyTypes[name]; ok {
		return true
	}
	if _, ok := c.info.CollarTypes[name]; ok {
		return true
	}
	if _, ok := c.info.AliasTypes[name]; ok {
		return true
	}
	if _, ok := c.info.ImportNames[name]; ok {
		return true
	}
	if c.topLevelNames[name] {
		return true
	}
	_, ok := c.builtinOf(name)
	return ok
}

// BuiltinNames reports, in order, every function a program may call without a
// nab.
//
// The names themselves live in `pkg/builtins` now, alongside the arity the
// checker reports a call against. This stays because it is the question a
// backend's test asks — what does the checker accept? — and because the
// checker only decides that a name is allowed: something else has to give it a
// meaning, `pkg/codegen` for a compiled program and `pkg/interpreter` for one
// the playground runs. A name accepted here and implemented by neither
// type-checks and then dies at run time, which is what happened to judge,
// expect, refuse and seed.
func BuiltinNames() []string {
	return builtins.Names()
}

func (c *Checker) addError(pos token.Position, format string, args ...any) {
	if c.dialect != nil {
		// A type is named the way the program's dialect writes it.
		for i, a := range args {
			if t, ok := a.(types.Type); ok {
				args[i] = c.typeName(t)
			}
		}
	}
	msg := fmt.Sprintf(format, args...)
	// A signature is resolved once to record it and again to check its body, so
	// the same mistake in it would be reported twice.
	for _, e := range c.errors {
		if e.Pos == pos && e.Message == msg {
			return
		}
	}
	c.errors = append(c.errors, &TypeError{
		Pos:     pos,
		Message: msg,
	})
}

// Check type-checks a program and returns type info and any errors.
func (c *Checker) check(prog *ast.Program) (*TypeInfo, []*TypeError) {
	// Pre-pass: note every top-level binding's name. A function may be written
	// above a binding it reads and still be called after that binding runs —
	// the compiler hoists them to package scope, and the interpreter runs the
	// declarations before the later call — so the name has to be known here
	// before any function body is checked. Its type still comes from where it
	// is bound, so this records the name alone.
	for _, stmt := range prog.Stmts {
		if v, ok := stmt.(*ast.VarStmt); ok {
			c.topLevelNames[v.Name] = true
		}
	}

	// Pre-pass: register import names and check for import-import collisions
	for _, stmt := range prog.Stmts {
		if fs, ok := stmt.(*ast.FetchStmt); ok {
			effectiveName := fs.Name()
			if effectiveName == "" {
				// A Go import path can end in something that is not a name a
				// program can write. Rather than invent one, ask for the tag
				// that names it.
				if c.dialect != nil {
					c.addError(fs.Token.Pos,
						"Cannot tell what to call package %q, so give it a name (e.g., import name %q)", fs.Path, fs.Path)
				} else {
					c.addError(fs.Token.Pos,
						"Cannot tell what to call package %q, so name it with tag", fs.Path)
				}
				continue
			}
			if prevPath, exists := c.info.ImportNames[effectiveName]; exists {
				c.addError(fs.Token.Pos,
					"import name '%s' already used for package %q", effectiveName, prevPath)
			} else {
				c.info.ImportNames[effectiveName] = fs.Path
				if fs.Go {
					if c.goImports == nil {
						c.goImports = make(map[string]bool)
					}
					c.goImports[effectiveName] = true
				}
			}
		}
	}

	// First pass: register type/function names as placeholders
	declaredTypes := map[string]bool{}
	for _, stmt := range prog.Stmts {
		var typeName string
		var typePos token.Position
		switch s := stmt.(type) {
		case *ast.BreedStmt:
			typeName, typePos = s.Name, s.Token.Pos
		case *ast.CollarStmt:
			typeName, typePos = s.Name, s.Token.Pos
		case *ast.KittyStmt:
			typeName, typePos = s.Name, s.Token.Pos
		case *ast.TrickStmt:
			typeName, typePos = s.Name, s.Token.Pos
		}
		if typeName != "" {
			if declaredTypes[typeName] {
				c.addError(typePos, "Type %s is already declared", typeName)
			}
			declaredTypes[typeName] = true
		}
		// A variant's name is a constructor's name, and so shares the
		// namespace types and their constructors live in.
		if ks, ok := stmt.(*ast.KittyStmt); ok {
			for _, v := range ks.Variants {
				if declaredTypes[v.Name] {
					c.addError(v.Token.Pos, "Type %s is already declared", v.Name)
				}
				declaredTypes[v.Name] = true
			}
		}
		if bs, ok := stmt.(*ast.BreedStmt); ok {
			c.info.AliasTypes[bs.Name] = types.AliasType{Name: bs.Name, Underlying: types.AnyType{}}
		}
		if cs, ok := stmt.(*ast.CollarStmt); ok {
			c.info.CollarTypes[cs.Name] = types.CollarType{Name: cs.Name, Underlying: types.AnyType{}}
		}
		if ks, ok := stmt.(*ast.KittyStmt); ok {
			if ks.IsSum() {
				c.info.SumTypes[ks.Name] = types.SumType{Name: ks.Name}
				for _, v := range ks.Variants {
					c.info.KittyTypes[v.Name] = types.KittyType{Name: v.Name}
					c.info.VariantSum[v.Name] = ks.Name
				}
			} else {
				c.info.KittyTypes[ks.Name] = types.KittyType{Name: ks.Name}
			}
		}
		if ts, ok := stmt.(*ast.TrickStmt); ok {
			c.info.TrickTypes[ts.Name] = types.TrickType{Name: ts.Name}
		}
	}

	// Check for collisions between import names and top-level definitions
	for _, stmt := range prog.Stmts {
		var defName string
		var pos token.Position
		switch s := stmt.(type) {
		case *ast.VarStmt:
			defName = s.Name
			pos = s.Token.Pos
		case *ast.FuncStmt:
			defName = s.Name
			pos = s.Token.Pos
		case *ast.KittyStmt:
			defName = s.Name
			pos = s.Token.Pos
		case *ast.BreedStmt:
			defName = s.Name
			pos = s.Token.Pos
		case *ast.CollarStmt:
			defName = s.Name
			pos = s.Token.Pos
		case *ast.TrickStmt:
			defName = s.Name
			pos = s.Token.Pos
		}
		if defName == "" {
			continue
		}
		if pkgPath, exists := c.info.ImportNames[defName]; exists {
			if c.dialect != nil {
				c.addError(pos,
					"'%s' shadows imported package %q; use an alias to rename the import (e.g., import %s %q)",
					defName, pkgPath, defName[:1], pkgPath)
			} else {
				c.addError(pos,
					"'%s' shadows imported package %q; use tag to rename the import (e.g., nab %q tag %s)",
					defName, pkgPath, pkgPath, defName[:1])
			}
		}
	}

	// Second pass: resolve underlying types (forward references now work)
	for _, stmt := range prog.Stmts {
		if bs, ok := stmt.(*ast.BreedStmt); ok {
			at := c.info.AliasTypes[bs.Name]
			at.Underlying = c.resolveTypeExpr(bs.Original)
			c.info.AliasTypes[bs.Name] = at
		}
		if cs, ok := stmt.(*ast.CollarStmt); ok {
			ct := c.info.CollarTypes[cs.Name]
			ct.Underlying = c.resolveTypeExpr(cs.Wrapped)
			c.info.CollarTypes[cs.Name] = ct
		}
		if ks, ok := stmt.(*ast.KittyStmt); ok && ks.IsSum() {
			st := c.info.SumTypes[ks.Name]
			st.Variants = make([]types.VariantType, len(ks.Variants))
			for i, v := range ks.Variants {
				fields := make([]types.KittyFieldType, len(v.Fields))
				for j, f := range v.Fields {
					fields[j] = types.KittyFieldType{Name: f.Name, Type: c.resolveTypeExpr(f.TypeAnn)}
				}
				st.Variants[i] = types.VariantType{Name: v.Name, Fields: fields}
				c.info.KittyTypes[v.Name] = types.KittyType{Name: v.Name, Fields: fields}
			}
			c.info.SumTypes[ks.Name] = st
		} else if ks, ok := stmt.(*ast.KittyStmt); ok {
			fields := make([]types.KittyFieldType, len(ks.Fields))
			for i, f := range ks.Fields {
				fields[i] = types.KittyFieldType{Name: f.Name, Type: c.resolveTypeExpr(f.TypeAnn)}
			}
			kt := c.info.KittyTypes[ks.Name]
			kt.Fields = fields
			c.info.KittyTypes[ks.Name] = kt
		}
		if ts, ok := stmt.(*ast.TrickStmt); ok {
			methods := make([]types.TrickMethodSig, len(ts.Methods))
			for i, m := range ts.Methods {
				paramTypes := make([]types.Type, len(m.Params))
				for j, p := range m.Params {
					paramTypes[j] = c.resolveTypeExpr(p.TypeAnn)
				}
				ret, mayFail := c.resolveResult(m.ReturnType)
				methods[i] = types.TrickMethodSig{
					Name:       m.Name,
					ParamTypes: paramTypes,
					ReturnType: ret,
					MayFail:    mayFail,
					NoValue:    isBareError(m.ReturnType),
				}
			}
			tt := c.info.TrickTypes[ts.Name]
			tt.Methods = methods
			c.info.TrickTypes[ts.Name] = tt
		}
	}

	// Fixup: refresh stale alias/collar references from forward declarations.
	// When breed A = B was resolved before breed B = int, A's underlying holds
	// a stale copy of B. Replace it with the latest from the map.
	// Both AliasType and CollarType snapshots can become stale, so we check
	// both wrapper kinds in each entry.
	maxIter := len(c.info.AliasTypes) + len(c.info.CollarTypes)
	for range maxIter {
		changed := false
		for name, at := range c.info.AliasTypes {
			if refreshed, ok := c.refreshUnderlying(at.Underlying); ok {
				at.Underlying = refreshed
				c.info.AliasTypes[name] = at
				changed = true
			}
		}
		for name, ct := range c.info.CollarTypes {
			if refreshed, ok := c.refreshUnderlying(ct.Underlying); ok {
				ct.Underlying = refreshed
				c.info.CollarTypes[name] = ct
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	// Function signatures are recorded only now: a parameter or return type
	// that names a breed would otherwise capture the placeholder it had in the
	// first pass, before its underlying type was resolved, and the alias would
	// stop being interchangeable with the type it stands for.
	c.learnSigs = map[string]map[string]types.FuncType{}
	for _, stmt := range prog.Stmts {
		ls, ok := stmt.(*ast.LearnStmt)
		if !ok {
			continue
		}
		if c.learnSigs[ls.TypeName] == nil {
			c.learnSigs[ls.TypeName] = map[string]types.FuncType{}
		}
		for i := range ls.Methods {
			m := &ls.Methods[i]
			c.learnSigs[ls.TypeName][m.Name] = c.signatureOf(m.Params, m.ReturnType)
		}
	}

	declaredFuncs := map[string]bool{}
	for _, stmt := range prog.Stmts {
		fn, ok := stmt.(*ast.FuncStmt)
		if !ok {
			continue
		}
		if declaredFuncs[fn.Name] {
			c.addError(fn.Token.Pos, "Function %s is already declared", fn.Name)
		}
		declaredFuncs[fn.Name] = true
		ft := c.funcSignatureType(fn)
		c.info.FuncTypes[fn.Name] = ft
		c.define(fn.Name, ft)
		if fn.Pure {
			c.pureFuncs[fn.Name] = true
		}
	}

	// Third pass: check all statements
	for _, stmt := range prog.Stmts {
		c.checkStmt(stmt)
		if fn, ok := stmt.(*ast.FuncStmt); ok {
			c.markTailCalls(fn, fn.Body)
		}
	}

	if !c.probe {
		c.canonicalizeBuiltins()
	}
	c.reportBigLiterals()

	if len(c.errors) > 0 {
		return c.info, c.errors
	}
	return c.info, nil
}

// refreshUnderlying checks if t is a stale AliasType or CollarType snapshot
// and returns the latest version from the map. Returns (latest, true) if
// refreshed, or (nil, false) if no update is needed.
func (c *Checker) refreshUnderlying(t types.Type) (types.Type, bool) {
	switch inner := t.(type) {
	case types.AliasType:
		if latest, found := c.info.AliasTypes[inner.Name]; found {
			if !inner.Underlying.Equals(latest.Underlying) {
				return latest, true
			}
		}
	case types.CollarType:
		if latest, found := c.info.CollarTypes[inner.Name]; found {
			if !inner.Underlying.Equals(latest.Underlying) {
				return latest, true
			}
		}
	}
	return nil, false
}

func (c *Checker) funcSignatureType(fn *ast.FuncStmt) types.FuncType {
	ft := c.signatureOf(fn.Params, fn.ReturnType)
	if c.inferred[fn] {
		// Nothing was written, but the body fails or passes a failure on.
		ft.MayFail = true
		ft.Return = types.AnyType{}
	}
	return ft
}

// signatureOf is the function type a parameter list and a declared result type
// make.
func (c *Checker) signatureOf(params []ast.Param, result ast.TypeExpr) types.FuncType {
	ps := make([]types.Type, len(params))
	for i, p := range params {
		ps[i] = c.resolveTypeExpr(p.TypeAnn)
	}
	ret, mayFail := c.resolveResult(result)
	return types.FuncType{Params: ps, Return: ret, MayFail: mayFail, NoValue: isBareError(result)}
}

// resolveResult splits a declared result type into what a function returns and
// whether it may fail. `int | error` is an int and may fail; a result of
// `error` alone is a function that returns no value on success and may fail.
// Anything else is just a returned type, and the function cannot fail.
func (c *Checker) resolveResult(te ast.TypeExpr) (ret types.Type, mayFail bool) {
	switch t := te.(type) {
	case *ast.ResultType:
		if bt, ok := t.Value.(*ast.BasicType); ok && bt.Name == "furball" {
			c.addError(t.Token.Pos, "the left of | is the type returned on success, and cannot be %s; write %s alone for a function that returns no value and may fail",
				c.term("furball"), c.term("furball"))
		}
		c.checkErrorType(t.Err)
		return c.resolveTypeExpr(t.Value), true
	case *ast.BasicType:
		if t.Name == "furball" {
			return types.AnyType{}, true
		}
	}
	return c.resolveTypeExpr(te), false
}

// checkErrorType checks the type on the right of a |, which can only be error:
// whatever kind of failure a function makes, the type says only that it may
// fail. A kind of error written there (`| ParseError`) was the type of v0.41.0
// and is refused with the spelling that replaces it.
func (c *Checker) checkErrorType(te ast.TypeExpr) {
	if bt, ok := te.(*ast.BasicType); ok && bt.Name == "furball" {
		return
	}
	t := c.resolveTypeExpr(te)
	// A name that did not resolve has been reported already.
	if _, isNamed := te.(*ast.NamedType); isNamed && types.IsAny(t) {
		return
	}
	switch types.Unwrap(t).(type) {
	case types.SumType, types.KittyType, types.CollarType:
		c.addError(te.Pos(), "the right of | can only be %s, and %s is not: a result is written T | %s whatever kind of failure it holds; make one with %s(...) and any kind of failure is passed on with ?",
			c.term("furball"), c.typeNameOfExpr(te, t), c.term("furball"), c.term("hiss"))
	default:
		c.addError(te.Pos(), "the right of | can only be %s, and %s is not an error type: write T | %s",
			c.term("furball"), c.typeNameOfExpr(te, t), c.term("furball"))
	}
}

// typeNameOfExpr names a written type in the program's words, falling back to
// what it resolved to when it was not written as a name.
func (c *Checker) typeNameOfExpr(te ast.TypeExpr, t types.Type) string {
	switch te := te.(type) {
	case *ast.NamedType:
		return te.Name
	case *ast.BasicType:
		return te.Name
	}
	return c.typeName(t)
}

func (c *Checker) resolveTypeExpr(te ast.TypeExpr) types.Type {
	if te == nil {
		return types.AnyType{}
	}
	switch t := te.(type) {
	case *ast.BasicType:
		switch t.Name {
		case "int":
			return types.IntType{}
		case "byte":
			return types.ByteType{}
		case "float":
			return types.FloatType{}
		case "string":
			return types.StringType{}
		case "bool":
			return types.BoolType{}
		case "furball":
			return types.FurballType{}
		case "litter":
			return types.ListType{Elem: types.AnyType{}}
		case "basket":
			return types.MapType{Val: types.AnyType{}}
		default:
			// The sized numeric types. Only Whisker's parser writes these
			// names as basic types; in meow they are names like any other.
			if nt, ok := types.NumericByName(t.Name); ok {
				c.info.Sized = true
				return nt
			}
			return types.AnyType{}
		}
	case *ast.NamedType:
		if at, ok := c.info.AliasTypes[t.Name]; ok {
			return at
		}
		if ct, ok := c.info.CollarTypes[t.Name]; ok {
			return ct
		}
		if st, ok := c.info.SumTypes[t.Name]; ok {
			return st
		}
		if _, ok := c.info.VariantSum[t.Name]; ok {
			c.addError(t.Token.Pos, "%s is a variant of %s, not a type; write %s", t.Name, c.info.VariantSum[t.Name], c.info.VariantSum[t.Name])
			return types.AnyType{}
		}
		if kt, ok := c.info.KittyTypes[t.Name]; ok {
			return kt
		}
		if tt, ok := c.info.TrickTypes[t.Name]; ok {
			return tt
		}
		c.addError(t.Token.Pos, "Unknown type %s", t.Name)
		return types.AnyType{}
	case *ast.FuncTypeExpr:
		params := make([]types.Type, len(t.Params))
		for i, p := range t.Params {
			params[i] = c.resolveTypeExpr(p)
		}
		ret, mayFail := c.resolveResult(t.Return)
		return types.FuncType{Params: params, Return: ret, MayFail: mayFail, NoValue: isBareError(t.Return), NoResult: t.Return == nil}
	case *ast.ResultType:
		ret, _ := c.resolveResult(t)
		return ret
	default:
		return types.AnyType{}
	}
}

// completeType answers a kitty or collar type with its full definition.
//
// A type written in a signature is resolved in the first pass, when a kitty is
// only a name: `meow make() Cat` records a Cat with no fields, because Cat's
// fields are filled in by the second pass, into the table rather than into the
// copies already handed out. Reading a member off such a value then said `Cat
// has no field or method name` about a Cat that plainly had one. It was there
// for `nyan m = make()` followed by `m.name`, and #153 made it the first thing
// anyone would write: `make().name`. The table has the whole definition by the
// time any expression is inferred, so it is asked again here.
func (c *Checker) completeType(t types.Type) types.Type {
	switch tt := t.(type) {
	case types.KittyType:
		if full, ok := c.info.KittyTypes[tt.Name]; ok {
			return full
		}
	case types.CollarType:
		if full, ok := c.info.CollarTypes[tt.Name]; ok {
			return full
		}
	case types.SumType:
		if full, ok := c.info.SumTypes[tt.Name]; ok {
			return full
		}
	}
	return t
}

func (c *Checker) checkStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.VarStmt:
		c.checkVarStmt(s)
	case *ast.FuncStmt:
		c.checkFuncStmt(s)
	case *ast.ReturnStmt:
		c.checkReturnStmt(s)
	case *ast.IfStmt:
		c.checkIfStmt(s)
	case *ast.RangeStmt:
		c.checkRangeStmt(s)
	case *ast.WhileStmt:
		c.checkWhileStmt(s)
	case *ast.BoltStmt:
		c.checkLoopJump(s.Token.Pos, "bolt")
	case *ast.SlinkStmt:
		c.checkLoopJump(s.Token.Pos, "slink")
	case *ast.ExprStmt:
		c.rejectDiscarded(s.Expr, c.inferExpr(s.Expr))
		if c.isFailingCall(s.Expr) {
			c.refuseFailureStatement(s.Expr)
		}
	case *ast.FetchStmt:
		c.checkFetchStmt(s)
	case *ast.KittyStmt:
		// already registered in first pass
	case *ast.BreedStmt:
		// already registered in first pass
	case *ast.CollarStmt:
		// already registered in first pass
	case *ast.TrickStmt:
		// already registered in first/second pass
	case *ast.LearnStmt:
		c.checkLearnStmt(s)
	}
}

// checkFetchStmt refuses one of meow's own packages in a dialect that has
// none (Whisker), saying what to write instead.
func (c *Checker) checkFetchStmt(s *ast.FetchStmt) {
	if s.Go || c.dialect == nil || c.dialect.GoInstead == nil {
		return
	}
	if instead, ok := c.dialect.GoInstead[s.Path]; ok {
		c.addError(s.Token.Pos, "%q is not a %s package; use %s", s.Path, title(c.dialect.Name), instead)
		return
	}
	c.addError(s.Token.Pos, "%q is not a %s package; a Go package is imported by its path, as import go \"net/url\"", s.Path, title(c.dialect.Name))
}

// title is name with its first letter capitalised: whisker is Whisker.
func title(name string) string {
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

func (c *Checker) checkLearnStmt(s *ast.LearnStmt) {
	// Verify the target type exists
	_, isKitty := c.info.KittyTypes[s.TypeName]
	_, isCollar := c.info.CollarTypes[s.TypeName]
	_, isSum := c.info.SumTypes[s.TypeName]
	if sum, isVariant := c.info.VariantSum[s.TypeName]; isVariant {
		if c.dialect != nil {
			c.addError(s.Token.Pos, "method receiver %s is a variant of %s; declare the method on %s instead", s.TypeName, sum, sum)
		} else {
			c.addError(s.Token.Pos, "groom target %s is a variant of %s; groom %s instead", s.TypeName, sum, sum)
		}
		return
	}
	if !isKitty && !isCollar && !isSum {
		if c.dialect != nil {
			c.addError(s.Token.Pos, "method receiver %s is not a known struct or new type", s.TypeName)
		} else {
			c.addError(s.Token.Pos, "groom target %s is not a known kitty or collar type", s.TypeName)
		}
		return
	}

	if c.info.LearnImpls[s.TypeName] == nil {
		c.info.LearnImpls[s.TypeName] = make(map[string]types.FuncType)
	}

	// A groom written inside a function was not seen by the pass over the top
	// level, so a pose needs its signatures from here on, visible exactly as
	// far as LearnImpls is.
	if c.learnSigs[s.TypeName] == nil {
		c.learnSigs[s.TypeName] = map[string]types.FuncType{}
	}
	for i := range s.Methods {
		m := &s.Methods[i]
		c.learnSigs[s.TypeName][m.Name] = c.signatureOf(m.Params, m.ReturnType)
	}

	for i := range s.Methods {
		m := &s.Methods[i]

		// Mirror function-level signature checks
		for _, p := range m.Params {
			if p.TypeAnn == nil {
				c.addError(m.Token.Pos, "Parameter %q of method %s must have a type annotation", p.Name, m.Name)
			}
		}
		if m.ReturnType == nil && hasReturnStmt(m.Body) {
			c.addError(m.Token.Pos, "Method %s has %s statements but no return type annotation", m.Name, c.term("bring"))
		}
		methodReturnType, methodMayFail := c.resolveResult(m.ReturnType)
		if !types.IsAny(methodReturnType) && !blockAlwaysReturns(m.Body) {
			c.addError(m.Token.Pos, "Method %s declares return type %s but does not return on all paths",
				m.Name, methodReturnType)
		}

		// Check for duplicate method names
		if _, exists := c.info.LearnImpls[s.TypeName][m.Name]; exists {
			c.addError(m.Token.Pos, "duplicate method %s for type %s", m.Name, s.TypeName)
			continue
		}

		// Type check the method body with self in scope
		prevReturnType := c.currentReturnType
		c.currentReturnType = methodReturnType
		leaveFn := c.enterFunc(m.Name, m.ReturnType != nil, methodReturnType, methodMayFail, isBareError(m.ReturnType))

		c.pushScope()
		// Register self as the target type
		switch {
		case isSum:
			c.define("self", c.info.SumTypes[s.TypeName])
		case isKitty:
			c.define("self", c.info.KittyTypes[s.TypeName])
		default:
			c.define("self", c.info.CollarTypes[s.TypeName])
		}
		for _, p := range m.Params {
			pt := c.resolveTypeExpr(p.TypeAnn)
			c.define(p.Name, pt)
		}
		c.checkContracts(m)
		for _, stmt := range m.Body {
			c.checkStmt(stmt)
		}
		c.popScope()
		c.currentReturnType = prevReturnType
		leaveFn()

		// Register the method signature
		paramTypes := make([]types.Type, len(m.Params))
		for j, p := range m.Params {
			paramTypes[j] = c.resolveTypeExpr(p.TypeAnn)
		}
		ft := types.FuncType{
			Params:  paramTypes,
			Return:  methodReturnType,
			MayFail: methodMayFail,
			NoValue: isBareError(m.ReturnType),
		}
		c.info.LearnImpls[s.TypeName][m.Name] = ft
	}
}

func (c *Checker) checkVarStmt(s *ast.VarStmt) {
	valType := c.inferExpr(s.Value)
	c.rejectNoValue(s.Token.Pos, s.Value)
	declType := c.resolveTypeExpr(s.TypeAnn)

	// Reject same-scope redeclaration (shadowing in inner scopes is allowed)
	if s.Name != "_" {
		currentScope := c.scopes[len(c.scopes)-1]
		if _, exists := currentScope[s.Name]; exists {
			c.addError(s.Token.Pos, "Variable %s already declared in this scope", s.Name)
		} else if s.Implicit && c.declaredInOuterScope(s.Name) {
			// `x = ...` looks like an assignment, but bindings in meow are
			// immutable: it declares a new variable that shadows the outer one
			// for the rest of the block, leaving the outer value untouched.
			// Reporting it beats silently doing nothing useful.
			if c.dialect != nil && c.dialect.ShortBinding {
				c.addError(s.Token.Pos,
					"Variable %s is already bound and cannot be reassigned — bindings are immutable, so use %s := ... to declare a new one",
					s.Name, s.Name)
			} else {
				c.addError(s.Token.Pos,
					"Variable %s is already bound and cannot be reassigned — bindings are immutable, so use %s %s to declare a new one",
					s.Name, c.term("nyan"), s.Name)
			}
		}
	}

	valType = c.adaptConst(s.Value, valType, declType)
	if !types.IsAny(declType) && !types.IsAny(valType) {
		if !c.assignable(declType, valType) {
			c.addError(s.Token.Pos, "Variable %s declared as %s but assigned %s%s", s.Name, declType, valType, c.poseNote(declType, valType))
		}
	}

	if !types.IsAny(declType) {
		c.define(s.Name, declType)
		c.info.VarTypes[s.Name] = declType
	} else {
		c.define(s.Name, valType)
		c.info.VarTypes[s.Name] = valType
	}
}

func (c *Checker) checkFuncStmt(fn *ast.FuncStmt) {
	// A loop outside this function is not one its body can bolt from: the body
	// runs when it is called, wherever that is.
	defer c.leaveLoops()()
	// A function written inside another one has to be nameable by the body that
	// contains it, and by itself so it can recurse. Top-level functions are
	// registered before checking begins; this covers the nested ones.
	if _, topLevel := c.info.FuncTypes[fn.Name]; !topLevel {
		c.define(fn.Name, c.funcSignatureType(fn))
	}

	// Enforce type annotations on all parameters
	for _, p := range fn.Params {
		if p.TypeAnn == nil {
			c.addError(fn.Token.Pos, "Parameter %q of function %s must have a type annotation", p.Name, fn.Name)
		}
	}

	// Enforce return type when function has bring statements
	if fn.ReturnType == nil && hasReturnStmt(fn.Body) {
		c.addError(fn.Token.Pos, "Function %s has %s statements but no return type annotation", fn.Name, c.term("bring"))
	}

	prevReturnType := c.currentReturnType
	retType, mayFail := c.resolveResult(fn.ReturnType)
	c.currentReturnType = retType
	restore := c.enterFunc(fn.Name, fn.ReturnType != nil, retType, mayFail || c.inferred[fn], isBareError(fn.ReturnType))
	c.fn.decl = fn
	defer restore()
	if fn.Pure && mayFail {
		c.addError(fn.Token.Pos, "pure function %s cannot be declared to fail: a pure function cannot call %s, so state what it needs with %s, or return a sum type that says what went wrong",
			fn.Name, c.term("hiss"), c.term("beg"))
	}

	// Typed functions must return on all paths
	if !types.IsAny(c.currentReturnType) && !blockAlwaysReturns(fn.Body) {
		c.addError(fn.Token.Pos, "Function %s declares return type %s but does not return on all paths",
			fn.Name, c.currentReturnType)
	}

	c.pushScope()
	for _, p := range fn.Params {
		pt := c.resolveTypeExpr(p.TypeAnn)
		c.define(p.Name, pt)
	}
	// The contract is read where only the parameters and what encloses the
	// function are in scope: a local of the body is not, so a clause that names
	// one is an undefined name.
	c.checkContracts(fn)
	// Functions written side by side in this body can call each other in either
	// order, so all their names are registered before any of their bodies is
	// checked. Registering each one as it is reached would report a call to a
	// sibling written further down as an undefined name.
	for _, stmt := range fn.Body {
		if nested, ok := stmt.(*ast.FuncStmt); ok {
			c.define(nested.Name, c.funcSignatureType(nested))
		}
	}
	for _, stmt := range fn.Body {
		c.checkStmt(stmt)
	}
	c.popScope()

	c.currentReturnType = prevReturnType

	// Purity check for trill functions: the body may only call other trill
	// functions and side-effect-free builtins.
	if fn.Pure {
		c.checkPurity(fn)
	}
}

// resultScopeName is where the returned value is kept while the ensures clauses
// are checked: a name no program can write, so that a parameter or a binding of
// the program's own, whatever it is called, is never taken for it.
const resultScopeName = "\x00result"

// checkContracts checks the clauses between a signature and its body. Each is
// a condition, so it must be a bool, and each is held to the rules of a pure
// function's body, since it is evaluated for its value alone: it may call a
// pure function and a side-effect-free builtin, and nothing else. In an
// ensures clause, `result` is the value the function returns. A function that
// is not pure may carry a contract; it is checked as it runs.
func (c *Checker) checkContracts(fn *ast.FuncStmt) {
	if len(fn.Requires) == 0 && len(fn.Ensures) == 0 {
		return
	}
	for _, e := range fn.Requires {
		c.contractResult = "requires"
		c.checkContractExpr(fn, e, "beg")
	}
	if len(fn.Ensures) == 0 {
		c.contractResult = ""
		return
	}
	for _, p := range fn.Params {
		if p.Name == "result" {
			c.addError(p.Pos, "parameter result clashes with %s in the %s clause of %s; rename the parameter", c.term("prey"), c.term("vow"), fn.Name)
		}
	}
	c.pushScope()
	defer c.popScope()
	c.contractResult = "void"
	if fn.ReturnType != nil {
		c.contractResult = ""
		c.define(resultScopeName, c.currentReturnType)
	}
	for _, e := range fn.Ensures {
		c.checkContractExpr(fn, e, "vow")
	}
	c.contractResult = ""
}

func (c *Checker) checkContractExpr(fn *ast.FuncStmt, e ast.Expr, kind string) {
	prevIn, prevFn := c.inContractClause, c.contractFn
	c.inContractClause, c.contractFn = true, c.fn
	defer func() { c.inContractClause, c.contractFn = prevIn, prevFn }()
	t := types.Unwrap(c.inferExpr(e))
	if !types.IsAny(t) {
		if _, ok := t.(types.BoolType); !ok {
			c.addError(e.Pos(), "A contract must be a bool, got %s in the %s clause of %s", t, c.term(kind), fn.Name)
		}
	}
	c.checkPurityExpr(fn.Name+"'s "+c.term(kind)+" clause", e)
}

// impureBuiltins are builtins that perform I/O or control-flow side effects
// and are therefore forbidden inside a trill (pure) function body.
var impureBuiltins = builtinsRated(builtins.Impure)

// pureBuiltins are builtins with no side effects, allowed inside trill bodies.
// Arithmetic/comparison operators are expressions, not calls, so they are
// always allowed and need not be listed here.
var pureBuiltins = builtinsRated(builtins.Pure)

// builtinsRated reads the builtins of one purity off the one table in
// pkg/builtins.
func builtinsRated(p builtins.Purity) map[string]bool {
	m := make(map[string]bool)
	for _, name := range builtins.Names() {
		if b, _ := builtins.Lookup(name); b.Purity == p {
			m[name] = true
		}
	}
	return m
}

// checkPurity walks the body of a trill function and reports any call that
// would introduce a side effect. See §1 of the design notes for the rules:
// only other trill functions and side-effect-free builtins may be called.
func (c *Checker) checkPurity(fn *ast.FuncStmt) {
	for _, stmt := range fn.Body {
		c.checkPurityStmt(fn.Name, stmt)
	}
}

func (c *Checker) checkPurityStmt(fnName string, stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.VarStmt:
		c.checkPurityExpr(fnName, s.Value)
	case *ast.ReturnStmt:
		if s.Value != nil {
			c.checkPurityExpr(fnName, s.Value)
		}
	case *ast.IfStmt:
		c.checkPurityExpr(fnName, s.Condition)
		for _, b := range s.Body {
			c.checkPurityStmt(fnName, b)
		}
		for _, b := range s.ElseBody {
			c.checkPurityStmt(fnName, b)
		}
	case *ast.RangeStmt:
		if s.Start != nil {
			c.checkPurityExpr(fnName, s.Start)
		}
		if s.End != nil {
			c.checkPurityExpr(fnName, s.End)
		}
		for _, b := range s.Body {
			c.checkPurityStmt(fnName, b)
		}
	case *ast.WhileStmt:
		c.checkPurityExpr(fnName, s.Cond)
		for _, b := range s.Body {
			c.checkPurityStmt(fnName, b)
		}
	case *ast.ExprStmt:
		c.checkPurityExpr(fnName, s.Expr)
	case *ast.FuncStmt:
		// A function defined inside a trill body must itself be pure — its
		// calls are not tracked as top-level functions, so walk its body
		// directly rather than trusting it.
		for _, b := range s.Body {
			c.checkPurityStmt(fnName, b)
		}
	case *ast.LearnStmt:
		// A groom block nested in a trill body: walk every method body so an
		// impure method (nya/hiss/...) defined there is caught, mirroring the
		// nested-function case above.
		for i := range s.Methods {
			for _, b := range s.Methods[i].Body {
				c.checkPurityStmt(fnName, b)
			}
		}
	case *ast.FetchStmt, *ast.KittyStmt, *ast.BreedStmt, *ast.CollarStmt, *ast.TrickStmt,
		*ast.BoltStmt, *ast.SlinkStmt:
		// Declaration statements carry no runtime value expressions, and bolt
		// and slink only steer the loop around them, so there is nothing to
		// walk. Listed explicitly so a newly added statement kind is not
		// silently skipped without consideration.
	}
}

func (c *Checker) checkPurityExpr(fnName string, expr ast.Expr) {
	switch e := expr.(type) {
	case *ast.IntLit, *ast.FloatLit, *ast.StringLit, *ast.BoolLit, *ast.NilLit, *ast.SelfExpr, *ast.ResultExpr:
		// leaves: nothing to walk
	case *ast.Ident:
		// Step 2: a bare reference to a non-pure user function (passing it as a
		// value rather than calling it) still lets an impure function escape the
		// pure body, so reject it. Call targets are handled by checkPurityCall
		// and never reach here, so this fires only for genuine value references.
		// Idents naming pure functions, constructors, or in-scope locals are
		// fine — which is what the recorded resolution says, a name a local took
		// over having nothing to do with the function it shadows.
		if c.info.FuncRefs[e] && !c.pureFuncs[e.Name] {
			c.addError(e.Token.Pos, "pure function %s must not reference non-pure function %s", fnName, e.Name)
		}
		// The same escape exists for a builtin: lick(xs, nya) hands nya out as
		// a value rather than calling it directly, and whatever receives that
		// value can call it well outside this body. BuiltinRefs is the same
		// kind of recorded resolution FuncRefs is, so it gets the same check.
		if c.info.BuiltinRefs[e] && impureBuiltins[c.canon(e.Name)] {
			c.addError(e.Token.Pos, "pure function %s must not reference non-pure function %s", fnName, e.Name)
		}
	case *ast.UnaryExpr:
		c.checkPurityExpr(fnName, e.Right)
	case *ast.BinaryExpr:
		c.checkPurityExpr(fnName, e.Left)
		c.checkPurityExpr(fnName, e.Right)
	case *ast.CallExpr:
		c.checkPurityCall(fnName, e)
	case *ast.LambdaExpr:
		if e.Body != nil {
			c.checkPurityExpr(fnName, e.Body)
		}
		for _, stmt := range e.Block {
			c.checkPurityStmt(fnName, stmt)
		}
	case *ast.ListLit:
		for _, item := range e.Items {
			c.checkPurityExpr(fnName, item)
		}
	case *ast.IndexExpr:
		c.checkPurityExpr(fnName, e.Left)
		c.checkPurityExpr(fnName, e.Index)
	case *ast.PipeExpr:
		c.checkPurityExpr(fnName, e.Left)
		c.checkPurityExpr(fnName, e.Right)
	case *ast.TryExpr:
		c.checkPurityExpr(fnName, e.X)
	case *ast.CatchExpr:
		c.checkPurityExpr(fnName, e.Left)
		c.checkPurityExpr(fnName, e.Fallback())
	case *ast.MatchExpr:
		c.checkPurityExpr(fnName, e.Subject)
		for _, arm := range e.Arms {
			c.checkPurityPattern(fnName, arm.Pattern)
			if arm.Guard != nil {
				c.checkPurityExpr(fnName, arm.Guard)
			}
			c.checkPurityExpr(fnName, arm.Body)
		}
	case *ast.MapLit:
		for _, k := range e.Keys {
			c.checkPurityExpr(fnName, k)
		}
		for _, v := range e.Vals {
			c.checkPurityExpr(fnName, v)
		}
	case *ast.MemberExpr:
		// Reading a member of an imported package as a value (not a call) is
		// still an impure reference and must be rejected.
		if pkg, ok := c.importPackageMember(e); ok {
			c.addError(e.Token.Pos, "pure function %s must not use imported package %s", fnName, pkg)
		}
		c.checkPurityExpr(fnName, e.Object)
	}
}

// importPackageMember reports whether m accesses a member of an imported
// package (e.g. file.snoop), returning the package name when it does.
func (c *Checker) importPackageMember(m *ast.MemberExpr) (string, bool) {
	if obj, ok := m.Object.(*ast.Ident); ok {
		if _, isImport := c.info.ImportNames[obj.Name]; isImport {
			return obj.Name, true
		}
	}
	return "", false
}

func (c *Checker) checkPurityCall(fnName string, e *ast.CallExpr) {
	switch fn := e.Fn.(type) {
	case *ast.Ident:
		name := fn.Name
		switch {
		case c.info.FuncRefs[fn]:
			// A name reaching a top-level function is that function's to
			// answer for, whatever else is named that. A `meow len` takes the
			// builtin's name now (#154), so asking the builtin's purity about
			// this call would be asking about a declaration the call does not
			// reach — and exempting it as "taken by a binding" would ask
			// nobody at all, letting a trill body call a non-trill function
			// doing I/O.
			if !c.pureFuncs[name] {
				c.addError(e.Token.Pos, "pure function %s must not call non-pure function %s", fnName, name)
			}
		case c.info.TakenByBinding[fn]:
			// The name reaches a binding rather than the builtin or the
			// constructor it is named after, so neither of those has anything
			// to say about this call. What the binding holds is checked where
			// it is written — a lambda's body is walked there — which is the
			// same reason an in-scope function value is left alone below.
			// Judging by the name rather than by the declaration it reaches is
			// what #137 and #138 fixed for functions; a builtin gets the same
			// treatment now that a binding can take its name (#154). In a
			// contract, though, the binding was written outside any pure body,
			// so nothing has judged it there either.
			if c.holdsUncheckedFunction(name) {
				c.addError(e.Token.Pos, "pure function %s must not call %s: it is a variable, and what it holds is not checked to be pure", fnName, name)
			}
		case impureBuiltins[c.canon(name)]:
			c.addError(e.Token.Pos, "pure function %s must not call impure builtin %s", fnName, name)
		case pureBuiltins[c.canon(name)]:
			// allowed
		default:
			// Everything left is an unknown ident — a kitty or collar
			// constructor, or an in-scope function value. A function value
			// written inside a body is checked where it is written; a contract
			// has no body, so whatever a variable it calls holds was written
			// outside it and nothing has judged it.
			if c.holdsUncheckedFunction(name) {
				c.addError(e.Token.Pos, "pure function %s must not call %s: it is a variable, and what it holds is not checked to be pure", fnName, name)
			}
		}
	case *ast.MemberExpr:
		// A member call is either an imported-package call (file.snoop(...)) or
		// a groom method call (c.show()). Neither can be verified pure — groom
		// methods are plain meow functions and may perform I/O — so both are
		// rejected to preserve the transitive purity guarantee.
		if pkg, ok := c.importPackageMember(fn); ok {
			c.addError(e.Token.Pos, "pure function %s must not use imported package %s", fnName, pkg)
		} else {
			c.addError(e.Token.Pos, "pure function %s must not call method %s", fnName, fn.Member)
		}
		// walk the object expression regardless (e.g. self.field.method())
		c.checkPurityExpr(fnName, fn.Object)
	default:
		// higher-order / chained call target — walk it
		c.checkPurityExpr(fnName, e.Fn)
	}
	// Always walk arguments (lambdas, nested calls) to catch impurity there.
	for _, arg := range e.Args {
		c.checkPurityExpr(fnName, arg)
	}
}

// holdsUncheckedFunction reports whether a name called in a contract clause is
// a variable, whose function nobody has checked for purity: a top-level binding
// was written outside any pure body, and a parameter's function comes from the
// caller. A constructor is not a variable.
func (c *Checker) holdsUncheckedFunction(name string) bool {
	if _, ok := c.info.KittyTypes[name]; ok {
		return false
	}
	if _, ok := c.info.CollarTypes[name]; ok {
		return false
	}
	if _, ok := c.info.VariantSum[name]; ok {
		return false
	}
	// A trill body is judged after its scope has closed, so which binding a
	// name reached there cannot be asked again; a contract is judged while its
	// scope is open, and there any variable's function came from outside.
	return c.inContractClause && c.bound(name)
}

// blockAlwaysReturns checks if all control-flow paths end with a return statement.
func blockAlwaysReturns(stmts []ast.Stmt) bool {
	if len(stmts) == 0 {
		return false
	}
	switch s := stmts[len(stmts)-1].(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.IfStmt:
		return blockAlwaysReturns(s.Body) && blockAlwaysReturns(s.ElseBody)
	default:
		return false
	}
}

// hasReturnStmt checks whether a slice of statements contains any ReturnStmt (bring).
func hasReturnStmt(stmts []ast.Stmt) bool {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ast.ReturnStmt:
			return true
		case *ast.IfStmt:
			if hasReturnStmt(s.Body) || hasReturnStmt(s.ElseBody) {
				return true
			}
		case *ast.RangeStmt:
			if hasReturnStmt(s.Body) {
				return true
			}
		case *ast.WhileStmt:
			if hasReturnStmt(s.Body) {
				return true
			}
		}
	}
	return false
}

func (c *Checker) checkReturnStmt(s *ast.ReturnStmt) {
	if c.inHandler {
		c.addError(s.Token.Pos, "%s is not allowed in the block of %s for now; make the block's last expression its value", c.term("bring"), c.catchHandlerForm())
		return
	}
	if c.currentReturnType == nil {
		c.addError(s.Token.Pos, "%s used outside function", c.term("bring"))
		return
	}
	if s.Value == nil {
		if !types.IsAny(c.currentReturnType) {
			c.addError(s.Token.Pos, "Function requires a return value of type %s", c.currentReturnType)
		}
		return
	}
	nErrs := len(c.errors)
	rawType := c.inferExpr(s.Value)
	if _, isResult := types.Unwrap(rawType).(types.ResultType); isResult && len(c.errors) == nErrs {
		c.noteMayFail()
	}
	ctx := c.fn
	if c.isFailingCall(s.Value) {
		c.requireMayFail(s.Value.Pos())
		// A lambda that returns a failure may fail, as one that passes a
		// failure on with ? does.
		if ctx != nil && ctx.lambda {
			ctx.tried = true
		}
	}
	if ctx != nil && !ctx.noValue {
		c.rejectNoValue(s.Token.Pos, s.Value)
	}
	if ctx != nil && ctx.mayFail && !ctx.lambda {
		if c.checkFailingReturn(s, ctx, rawType) {
			return
		}
	}
	valType := c.adaptConst(s.Value, rawType, c.currentReturnType)
	if !types.IsAny(c.currentReturnType) && !types.IsAny(valType) {
		if !c.assignable(c.currentReturnType, valType) {
			note := c.poseNote(c.currentReturnType, valType)
			if ctx != nil && ctx.mayFail && !ctx.lambda {
				note += c.errorNote(valType)
			}
			c.addError(s.Token.Pos, "Return type mismatch: expected %s but got %s%s", c.currentReturnType, valType, note)
		}
	}
}

// checkFailingReturn checks a value returned from a function that may fail,
// and reports whether it has dealt with the statement. Such a function returns
// its success value as it is, and fails by returning an error: one made by
// err(...), one held as an error value, or a value of a type that gives itself
// the words of an error (a method message in Whisker, mew in meow), which
// needs no err(...) around it.
func (c *Checker) checkFailingReturn(s *ast.ReturnStmt, ctx *fnContext, valType types.Type) bool {
	switch uv := types.Unwrap(valType).(type) {
	case types.FurballType:
		c.info.FailReturns[s] = true
		return true
	case types.AnyType:
		// Nothing is known about it: err(...) answers with this, and so can an
		// error that came from somewhere untyped.
		c.info.FailReturns[s] = true
		return true
	case types.NilType:
		if ctx.noValue {
			return true
		}
	case types.ResultType:
		// The result of another call, handed on: the failure it holds is this
		// function's too. What it holds on success has to fit.
		if ctx.noValue {
			if uv.Value != nil {
				c.addError(s.Token.Pos, "Function %s returns no value on success, so it cannot hand on a result that holds %s",
					ctx.name, c.typeName(uv.Value))
			}
			return true
		}
		if uv.Value != nil && !types.IsAny(ctx.ret) && !types.IsAny(types.Unwrap(uv.Value)) && !c.assignable(ctx.ret, uv.Value) {
			c.addError(s.Token.Pos, "Return type mismatch: expected %s but got %s", c.typeName(ctx.ret), c.typeName(uv))
		}
		return true
	}
	if !ctx.noValue && !types.IsAny(ctx.ret) && c.assignable(ctx.ret, valType) {
		return false
	}
	if c.hasErrorMethod(valType) {
		c.failWith(s)
		return true
	}
	if ctx.noValue {
		c.addError(s.Token.Pos, "Function %s returns no value on success, so it can only return an error to fail with it; it returns %s%s",
			ctx.name, c.typeName(valType), c.errorNote(valType))
		return true
	}
	return false
}

// hasErrorMethod reports whether a type has the method that gives it the words
// of an error — message() string, spelled mew() in meow — which is what lets a
// value of it be returned as a failure with nothing around it.
func (c *Checker) hasErrorMethod(t types.Type) bool {
	var name string
	switch ut := c.completeType(types.Unwrap(t)).(type) {
	case types.KittyType:
		name = ut.Name
	case types.SumType:
		name = ut.Name
	case types.CollarType:
		name = ut.Name
	default:
		return false
	}
	ft, ok := c.learnSigs[name][c.errorMethod()]
	if !ok || len(ft.Params) != 0 {
		return false
	}
	ret := types.Unwrap(ft.Return)
	_, isString := ret.(types.StringType)
	return isString || types.IsAny(ret)
}

// errorMethod is the name of the method that gives an error its words, as the
// program's dialect writes it.
func (c *Checker) errorMethod() string {
	if c.dialect == nil {
		return dialect.Meow.ErrorMethod
	}
	return c.dialect.ErrorMethod
}

// errorNote says how a value of a type of the program's own may be returned as
// a failure, for a message about returning one that is not one.
func (c *Checker) errorNote(t types.Type) string {
	switch types.Unwrap(t).(type) {
	case types.KittyType, types.SumType, types.CollarType:
		return fmt.Sprintf("; to fail with it write %s(...), or give its type a method %s() %s so that it can be returned as it is",
			c.term("hiss"), c.errorMethod(), c.term("string"))
	}
	return ""
}

// failWith turns a returned value that is an error by its type into the same
// failure err(value) makes: the statement returns err(value). The checker
// rewrites the tree so that codegen and the interpreter need not know the
// difference.
func (c *Checker) failWith(s *ast.ReturnStmt) {
	if c.probe {
		c.info.FailReturns[s] = true
		return
	}
	value := s.Value
	pos := value.Pos().AsToken()
	fn := &ast.Ident{Token: pos, Name: "hiss"}
	call := &ast.CallExpr{Token: pos, Fn: fn, Args: []ast.Expr{value}}
	c.info.BuiltinRefs[fn] = true
	c.info.ExprTypes[fn] = types.AnyType{}
	c.info.ExprTypes[call] = types.AnyType{}
	s.Value = call
	c.info.FailReturns[s] = true
}

func (c *Checker) checkIfStmt(s *ast.IfStmt) {
	condType := types.Unwrap(c.inferValue(s.Condition))
	c.rejectNoValue(s.Token.Pos, s.Condition)
	if !types.IsAny(condType) {
		if _, ok := condType.(types.BoolType); !ok {
			c.addError(s.Token.Pos, "Condition must be bool, got %s", condType)
		}
	}
	c.pushScope()
	for _, stmt := range s.Body {
		c.checkStmt(stmt)
	}
	c.popScope()
	if len(s.ElseBody) > 0 {
		c.pushScope()
		for _, stmt := range s.ElseBody {
			c.checkStmt(stmt)
		}
		c.popScope()
	}
}

func (c *Checker) checkRangeStmt(s *ast.RangeStmt) {
	defer c.enterLoop()()
	if s.Start != nil {
		startType := types.Unwrap(c.inferValue(s.Start))
		if !types.IsAny(startType) {
			if _, ok := startType.(types.IntType); !ok {
				c.addError(s.Token.Pos, "Range start must be int, got %s", startType)
			}
		}
	}
	endType := types.Unwrap(c.inferValue(s.End))
	elementwise := s.Start == nil && !s.Inclusive
	var listType types.ListType
	var mapType types.MapType
	isListRange, isMapRange := false, false
	if !types.IsAny(endType) {
		switch t := endType.(type) {
		case types.ListType, types.MapType:
			// A collection is walkable, but only in the elementwise form. As the
			// end of `purr i (a..b)` it is a count, and there is no counting to
			// a litter — that used to be caught here and would otherwise fail at
			// run time with a positionless "expected int but got List".
			if !elementwise {
				c.addError(s.Token.Pos, "Range end must be int, got %s", endType)
				break
			}
			if lt, ok := t.(types.ListType); ok {
				isListRange, listType = true, lt
			} else {
				isMapRange, mapType = true, t.(types.MapType)
			}
		case types.StringType:
			if elementwise {
				c.addError(s.Token.Pos, "Cannot iterate over string directly, use to_runes() to convert first")
			} else {
				c.addError(s.Token.Pos, "Range end must be int, got %s", endType)
			}
		case types.IntType:
			// counted
		default:
			c.addError(s.Token.Pos, "Range end must be int, %s or %s, got %s", c.term("litter"), c.term("basket"), endType)
		}
	}
	// The two-variable form needs something to put in the first variable: a
	// litter's index or a basket's key. Counting has only the one number, so it
	// is rejected even where the subject's type is unknown — accepting it there
	// would leave a program that binds two variables when it turns out to be a
	// litter and one when it turns out to be a number.
	if s.IndexVar != "" && !isListRange && !isMapRange {
		c.addError(s.Token.Pos, "Two-variable form is only allowed for %s or %s iteration", c.term("litter"), c.term("basket"))
	}
	c.pushScope()
	switch {
	case isListRange:
		c.define(s.Var, listType.Elem)
		c.info.VarTypes[s.Var] = listType.Elem
		if s.IndexVar != "" {
			c.define(s.IndexVar, types.IntType{})
			c.info.VarTypes[s.IndexVar] = types.IntType{}
		}
	case isMapRange:
		// The one-variable form binds a key, which is always a string; the
		// two-variable form binds key then value.
		if s.IndexVar != "" {
			c.define(s.IndexVar, types.StringType{})
			c.info.VarTypes[s.IndexVar] = types.StringType{}
			c.define(s.Var, mapType.Val)
			c.info.VarTypes[s.Var] = mapType.Val
		} else {
			c.define(s.Var, types.StringType{})
			c.info.VarTypes[s.Var] = types.StringType{}
		}
	case types.IsAny(endType):
		// Nothing is known about the subject, so nothing is known about what
		// the loop binds either.
		c.define(s.Var, types.AnyType{})
		c.info.VarTypes[s.Var] = types.AnyType{}
		if s.IndexVar != "" {
			c.define(s.IndexVar, types.AnyType{})
			c.info.VarTypes[s.IndexVar] = types.AnyType{}
		}
	default:
		c.define(s.Var, types.IntType{})
		c.info.VarTypes[s.Var] = types.IntType{}
	}
	for _, stmt := range s.Body {
		c.checkStmt(stmt)
	}
	c.popScope()
}

func (c *Checker) inferExpr(expr ast.Expr) types.Type {
	t := c.inferExprInner(expr)
	c.info.ExprTypes[expr] = t
	return t
}

func (c *Checker) inferExprInner(expr ast.Expr) types.Type {
	switch e := expr.(type) {
	case *ast.IntLit:
		if e.Big {
			c.bigLits[e] = true
		}
		return types.IntType{}
	case *ast.FloatLit:
		return types.FloatType{}
	case *ast.StringLit:
		return types.StringType{}
	case *ast.BoolLit:
		return types.BoolType{}
	case *ast.NilLit:
		return types.NilType{}
	case *ast.Ident:
		if !c.known(e.Name) {
			switch {
			case e.Name == "result" && c.contractResult == "requires":
				c.addError(e.Token.Pos, "%s can only be used in an %s clause, where it is the value the function returns", c.term("prey"), c.term("vow"))
			case e.Name == "result" && c.contractResult == "void":
				c.addError(e.Token.Pos, "%s cannot be used in the %s clause of a function that returns no value", c.term("prey"), c.term("vow"))
			default:
				c.addError(e.Token.Pos, "undefined variable %s%s", e.Name, c.spelledHint(e.Name))
			}
		}
		if ft, isFunc := c.info.FuncTypes[e.Name]; isFunc && c.reachesTopLevelFunc(e.Name, ft) {
			c.info.FuncRefs[e] = true
		}
		if c.reachesBuiltin(e.Name) {
			c.info.BuiltinRefs[e] = true
			c.noteBuiltin(e)
		}
		if sum, ok := c.info.VariantSum[e.Name]; ok && c.reachesConstructor(e.Name) {
			// A variant named rather than called: None is the value itself,
			// and Some is the function that builds one.
			c.info.VariantRefs[e] = true
			st := c.info.SumTypes[sum]
			fields := c.info.KittyTypes[e.Name].Fields
			if len(fields) == 0 {
				return st
			}
			ps := make([]types.Type, len(fields))
			for i, f := range fields {
				ps[i] = f.Type
			}
			return types.FuncType{Params: ps, Return: st}
		}
		return c.lookup(e.Name)
	case *ast.UnaryExpr:
		return c.inferUnary(e)
	case *ast.BinaryExpr:
		return c.inferBinary(e)
	case *ast.CallExpr:
		return c.inferCall(e)
	case *ast.LambdaExpr:
		return c.inferLambda(e)
	case *ast.ListLit:
		return c.inferList(e)
	case *ast.TryExpr:
		return c.inferTry(e)
	case *ast.IndexExpr:
		leftType := c.inferValue(e.Left)
		c.inferValue(e.Index)
		if lt, ok := leftType.(types.ListType); ok {
			return lt.Elem
		}
		return types.AnyType{}
	case *ast.PipeExpr:
		leftType := c.inferExpr(e.Left)
		if b := c.builtinOfPipeStage(e.Right); b != "" && !takesResults[b] {
			c.requireValue(e.Left, leftType)
		}
		c.rejectNoValue(e.Token.Pos, e.Left)
		// The value on the left is handed to whatever stands on the right, so
		// a call written there reaches its function with one argument more
		// than it writes down, and a bare name there is a call of it with
		// exactly that one.
		switch right := e.Right.(type) {
		case *ast.CallExpr:
			c.pipedInto[right] = e.Left
		case *ast.Ident:
			// A bare name piped into is called, so it resolves the way a call
			// does — the binding wins if it has taken the name.
			c.noteCallResolution(right)
			c.checkBuiltinArity(right, 1)
		}
		rightType := c.inferExpr(e.Right)
		if id, isIdent := e.Right.(*ast.Ident); isIdent && c.reachesBuiltin(id.Name) && c.canon(id.Name) == "hiss" {
			n := len(c.errors)
			c.checkFailureOf(e.Token.Pos, []ast.Expr{e.Left})
			if len(c.errors) == n {
				c.noteMayFail()
			}
		}
		if ft, ok := rightType.(types.FuncType); ok {
			if id, isIdent := e.Right.(*ast.Ident); isIdent && !c.reachesBuiltin(id.Name) && len(ft.Params) > 0 {
				// A bare name piped into is called with the value on the left,
				// which has to be what the function takes first.
				c.checkPipedArg(e, ft, leftType)
			}
			if name, isIdent := e.Right.(*ast.Ident); isIdent && ft.MayFail && len(ft.Params) <= 1 {
				// A bare name piped into is a call of it with the one value,
				// so it gives the result a call of it gives.
				c.callees[e] = name.Name
				return ft.Result()
			}
			if ft.MayFail {
				c.callees[e] = c.callees[e.Right]
			}
			return types.FuncType{Params: ft.Params, Return: ft.Return, MayFail: ft.MayFail, NoValue: ft.NoValue}.Result()
		}
		if _, isCall := e.Right.(*ast.CallExpr); isCall {
			if name, ok := c.callees[e.Right]; ok {
				c.callees[e] = name
			}
		}
		return rightType
	case *ast.CatchExpr:
		return c.inferCatch(e)
	case *ast.MapLit:
		for _, k := range e.Keys {
			// A basket is keyed by string literals. Anything else was accepted
			// here and then dropped while generating code, so `{1: "a"}` built
			// an empty basket rather than saying it could not be built.
			if _, ok := k.(*ast.StringLit); !ok {
				c.addError(e.Token.Pos, "Basket keys must be string literals")
			}
			c.inferExpr(k)
		}
		for _, v := range e.Vals {
			// A basket holds values: a result has to be handled first.
			c.inferValue(v)
			c.rejectNoValue(e.Token.Pos, v)
		}
		// The value type is left open: a basket routinely holds a mixture, as
		// an HTTP response does with its status, body and headers.
		return types.MapType{Val: types.AnyType{}}
	case *ast.MatchExpr:
		return c.inferMatch(e)
	case *ast.MemberExpr:
		objType := c.completeType(types.Unwrap(c.inferValue(e.Object)))
		if ct, ok := objType.(types.CollarType); ok {
			if e.Member == "value" {
				return ct.Underlying
			}
			// A method read rather than called is that method, bound to what it
			// was reached through, so it has the method's own type.
			if methods, ok := c.info.LearnImpls[ct.Name]; ok {
				if ft, ok := methods[e.Member]; ok {
					return ft
				}
			}
			c.addError(e.Token.Pos, "%s has no field or method %s", ct.Name, e.Member)
			return types.AnyType{}
		}
		if st, ok := objType.(types.SumType); ok {
			return c.inferSumMember(e, st)
		}
		if kt, ok := objType.(types.KittyType); ok {
			for _, f := range kt.Fields {
				if f.Name == e.Member {
					return f.Type
				}
			}
			// A method read rather than called is that method, bound to what it
			// was reached through, so it has the method's own type.
			if methods, ok := c.info.LearnImpls[kt.Name]; ok {
				if ft, ok := methods[e.Member]; ok {
					return ft
				}
			}
			c.addError(e.Token.Pos, "%s has no field or method %s", kt.Name, e.Member)
		}
		return types.AnyType{}
	case *ast.ResultExpr:
		// The returned value is bound under a name no program can write, so a
		// binding of the program's own called result is never taken for it.
		if c.bound(resultScopeName) {
			return c.lookup(resultScopeName)
		}
		c.addError(e.Token.Pos, "%s cannot be used in the %s clause of a function that returns no value", c.term("prey"), c.term("vow"))
		return types.AnyType{}
	case *ast.SelfExpr:
		for _, scope := range slices.Backward(c.scopes) {
			if t, ok := scope["self"]; ok {
				return t
			}
		}
		c.addError(e.Token.Pos, "self can only be used inside groom methods")
		return types.AnyType{}
	default:
		return types.AnyType{}
	}
}

func (c *Checker) inferUnary(e *ast.UnaryExpr) types.Type {
	operand := c.inferValue(e.Right)
	switch e.Op {
	case token.MINUS:
		if types.IsAny(operand) {
			return types.AnyType{}
		}
		if types.IsNumeric(types.Unwrap(operand)) {
			return operand
		}
		c.addError(e.Token.Pos, "Cannot negate %s", operand)
		return types.AnyType{}
	case token.NOT:
		// NOT operates on truthiness, so it accepts any type.
		return types.BoolType{}
	}
	return types.AnyType{}
}

func (c *Checker) inferBinary(e *ast.BinaryExpr) types.Type {
	left := c.inferValue(e.Left)
	var right types.Type
	if e.Op == token.AND || e.Op == token.OR {
		right = c.lazily(func() types.Type { return c.inferValue(e.Right) })
	} else {
		right = c.inferValue(e.Right)
	}
	c.rejectNoValue(e.Token.Pos, e.Left)
	c.rejectNoValue(e.Token.Pos, e.Right)

	// A constant beside a sized number takes that number's type, as an
	// untyped constant does in Go: in `x + 1` with x a uint8, 1 is a uint8.
	right = c.adaptConst(e.Right, right, left)
	left = c.adaptConst(e.Left, left, right)

	// Unwrap aliases for transparent type checking
	uleft := types.Unwrap(left)
	uright := types.Unwrap(right)

	if mismatchedNumbers(uleft, uright) && e.Op != token.AND && e.Op != token.OR {
		c.addError(e.Token.Pos, "mismatched types %s and %s", left, right)
		switch e.Op {
		case token.EQ, token.NEQ, token.LT, token.GT, token.LTE, token.GTE:
			return types.BoolType{}
		}
		return types.AnyType{}
	}

	// If either side is AnyType, skip checking
	if types.IsAny(uleft) || types.IsAny(uright) {
		switch e.Op {
		case token.EQ, token.NEQ, token.LT, token.GT, token.LTE, token.GTE, token.AND, token.OR:
			return types.BoolType{}
		default:
			return types.AnyType{}
		}
	}

	switch e.Op {
	case token.PLUS:
		if uleft.Equals(uright) {
			switch uleft.(type) {
			case types.IntType, types.ByteType, types.FloatType, types.StringType, types.NumType:
				return left
			}
		}
		c.addError(e.Token.Pos, "Cannot add %s and %s", left, right)
		return types.AnyType{}

	case token.MINUS, token.STAR, token.SLASH:
		if uleft.Equals(uright) && types.IsNumeric(uleft) {
			return left
		}
		op := map[token.TokenType]string{token.MINUS: "subtract", token.STAR: "multiply", token.SLASH: "divide"}
		c.addError(e.Token.Pos, "Cannot %s %s and %s", op[e.Op], left, right)
		return types.AnyType{}

	case token.PERCENT:
		if uleft.Equals(uright) {
			switch ut := uleft.(type) {
			case types.IntType, types.ByteType:
				return left
			case types.NumType:
				if !ut.Kind.IsFloat() {
					return left
				}
			}
		}
		c.addError(e.Token.Pos, "Cannot modulo %s and %s", left, right)
		return types.AnyType{}

	case token.EQ, token.NEQ:
		// Allow comparison between different collar types (runtime handles it)
		_, leftIsCollar := uleft.(types.CollarType)
		_, rightIsCollar := uright.(types.CollarType)
		// Comparing against catnap asks "is this missing?", which every type
		// may ask — env.hunt and absent map keys both answer with it.
		_, leftIsNil := uleft.(types.NilType)
		_, rightIsNil := uright.(types.NilType)
		nilCompare := leftIsNil || rightIsNil
		canCompare := nilCompare || (leftIsCollar && rightIsCollar) || uleft.Equals(uright)
		if !canCompare {
			c.addError(e.Token.Pos, "Cannot compare %s and %s", left, right)
		}
		return types.BoolType{}

	case token.LT, token.GT, token.LTE, token.GTE:
		if uleft.Equals(uright) && types.IsNumeric(uleft) {
			return types.BoolType{}
		}
		c.addError(e.Token.Pos, "Cannot compare %s and %s", left, right)
		return types.BoolType{}

	case token.AND, token.OR:
		_, lok := uleft.(types.BoolType)
		_, rok := uright.(types.BoolType)
		if !lok || !rok {
			c.addError(e.Token.Pos, "Logical operator requires bool operands, got %s and %s", left, right)
		}
		return types.BoolType{}
	}

	return types.AnyType{}
}

func (c *Checker) inferCall(e *ast.CallExpr) types.Type {
	builtin := c.builtinCallee(e)
	for _, arg := range e.Args {
		// A builtin takes values: a result is refused where it is passed, unless
		// the builtin is one that exists to look at whatever it is given.
		if builtin != "" && !takesResults[builtin] {
			// Said once, here: what is checked of the argument from now on is
			// the value it would hold.
			c.info.ExprTypes[arg] = c.inferValue(arg)
		} else {
			c.inferExpr(arg)
		}
		c.rejectNoValue(e.Token.Pos, arg)
	}
	args := c.callArgs(e)
	var callbackResult types.Type
	if builtin != "" && !takesResults[builtin] {
		callbackResult = c.checkCallbacks(e, builtin)
	}

	if ident, ok := e.Fn.(*ast.Ident); ok {
		if target, ok := c.conversionTarget(ident); ok {
			return c.inferConversion(e, ident, target)
		}
		c.noteCallResolution(ident)
		c.checkBuiltinArity(ident, len(e.Args)+c.pipedArgs(e))

		// Check built-in functions, when the name still reaches one here.
		if c.reachesBuiltin(ident.Name) {
			c.noteBuiltin(ident)
			if callbackResult != nil {
				return types.ListType{Elem: callbackResult}
			}
			if c.canon(ident.Name) == "hiss" {
				n := len(c.errors)
				c.checkFailureOf(e.Token.Pos, args)
				if len(c.errors) == n {
					c.noteMayFail()
				}
			}
			switch c.canon(ident.Name) {
			case "to_int":
				return c.convertedFrom(e, args, types.IntType{})
			case "to_float":
				return c.convertedFrom(e, args, types.FloatType{})
			case "to_string":
				return types.StringType{}
			case "to_bytes":
				return types.ListType{Elem: types.ByteType{}}
			case "to_runes":
				return types.ListType{Elem: types.StringType{}}
			case "len":
				return types.IntType{}
			case "whiff":
				return types.BoolType{}
			case "track":
				return types.IntType{}
			case "shred":
				return types.ListType{Elem: types.StringType{}}
			case "tangle", "nibble":
				return types.StringType{}
			case "upper", "lower", "trim", "replace", "pad":
				return types.StringType{}
			case "sort", "reverse":
				return types.ListType{Elem: types.AnyType{}}
			case "keys":
				return types.ListType{Elem: types.StringType{}}
			// round answers with the same kind of number it was handed, so that
			// round(42, 2) still prints as 42 rather than 42.0. That leaves it
			// without one static type to promise: calling it float made a typed
			// function unbox an Int as a float and stop with "expected float but
			// got Int".
			case "round":
				return types.AnyType{}
			case "nya", "hiss":
				return types.AnyType{}
			// scram does not come back, so it has no result worth a type. It still
			// answers with a Furball when the status it was given is not one a
			// process can report.
			case "scram":
				return types.AnyType{}
			case "head":
				return types.AnyType{}
			// These build a litter out of a litter. Reporting `any` for them made
			// `purr` over their result compile to a counting loop, so say what they
			// actually return. The element type is left open because none of them
			// promises to preserve it — lick maps to whatever its lambda returns.
			case "tail", "append", "lick", "picky", "flat_map":
				return types.ListType{Elem: types.AnyType{}}
			// range counts: a half-open run of integers.
			case "range":
				return types.ListType{Elem: types.IntType{}}
			// each runs a function for what it does, and has nothing to give back.
			case "each":
				return types.AnyType{}
			// curl folds a litter down to a single value of the caller's choosing.
			case "curl":
				return types.AnyType{}
			case "judge", "expect", "refuse", "betray":
				return types.AnyType{}
			}
		}

		// Check collar constructors, when the name still reaches one.
		if ct, ok := c.info.CollarTypes[ident.Name]; ok && c.reachesConstructor(ident.Name) {
			if len(args) != 1 {
				c.addError(e.Token.Pos, "%s expects 1 argument but got %d",
					ident.Name, len(args))
			} else {
				argType := c.adaptConst(args[0], c.info.ExprTypes[args[0]], ct.Underlying)
				if argType != nil && !types.IsAny(argType) && !types.IsAny(ct.Underlying) {
					if !c.assignable(ct.Underlying, argType) {
						c.addError(e.Token.Pos, "%s expects %s but got %s",
							ident.Name, ct.Underlying, argType)
					}
				}
			}
			return ct
		}

		// Check kitty constructors, when the name still reaches one.
		if kt, ok := c.info.KittyTypes[ident.Name]; ok && c.reachesConstructor(ident.Name) {
			if len(args) != len(kt.Fields) {
				c.addError(e.Token.Pos, "%s expects %d fields but got %d",
					ident.Name, len(kt.Fields), len(args))
			} else {
				for i, a := range args {
					ft := kt.Fields[i].Type
					argType := c.adaptConst(a, c.info.ExprTypes[a], ft)
					if argType != nil && !types.IsAny(argType) && !types.IsAny(types.Unwrap(ft)) && !c.assignable(ft, argType) {
						c.addError(e.Token.Pos, "Field %s of %s expects %s but got %s%s",
							kt.Fields[i].Name, ident.Name, ft, argType, c.poseNote(ft, argType))
					}
				}
			}
			if sum, ok := c.info.VariantSum[ident.Name]; ok {
				return c.info.SumTypes[sum]
			}
			return kt
		}

		// Check user-defined functions, when the name still reaches one here.
		// Which declaration a call goes to is settled in the scope it was
		// written in, the same as a name read rather than called, and is
		// recorded so that codegen does not have to work it out again.
		if ft, ok := c.info.FuncTypes[ident.Name]; ok && c.reachesTopLevelFunc(ident.Name, ft) {
			c.info.FuncRefs[ident] = true
			return c.checkFuncCall(e, ft, ident.Name)
		}

		// Check function-typed variables (partials/lambdas in scope), which is
		// also where a name a local took over from a top-level function lands.
		if ft, ok := types.Unwrap(c.lookup(ident.Name)).(types.FuncType); ok {
			return c.checkFuncCall(e, ft, ident.Name)
		}
		// A binding whose type is known and is not a function cannot be
		// called. This used to be left to the running program, which said
		// "not callable" there — and a parameter written `f furball` or
		// `f litter` to stand for a function went unremarked until then.
		if c.bound(ident.Name) {
			if t := c.lookup(ident.Name); !types.IsAny(types.Unwrap(t)) {
				c.addError(e.Token.Pos, "%s is %s, not a function, and cannot be called", ident.Name, t)
				return types.AnyType{}
			}
		}
	}

	// Handle member call (e.g. c.show())
	if member, ok := e.Fn.(*ast.MemberExpr); ok {
		objType := types.Unwrap(c.inferValue(member.Object))
		typeName := ""
		switch tt := objType.(type) {
		case types.KittyType:
			typeName = tt.Name
		case types.SumType:
			typeName = tt.Name
		case types.CollarType:
			typeName = tt.Name
		case types.TrickType:
			// A value known only as a pose has the methods the pose declares.
			full := c.info.TrickTypes[tt.Name]
			for _, m := range full.Methods {
				if m.Name != e.Fn.(*ast.MemberExpr).Member {
					continue
				}
				if len(args) != len(m.ParamTypes) {
					c.addError(e.Token.Pos, "Method %s.%s expects %d arguments but got %d",
						tt.Name, m.Name, len(m.ParamTypes), len(args))
				} else {
					for i, arg := range args {
						argType := c.adaptConst(arg, c.info.ExprTypes[arg], m.ParamTypes[i])
						if argType != nil && !types.IsAny(argType) && !types.IsAny(m.ParamTypes[i]) && !c.assignable(m.ParamTypes[i], argType) {
							c.addError(e.Token.Pos, "Argument %d for %s.%s: expected %s but got %s%s",
								i+1, tt.Name, m.Name, m.ParamTypes[i], argType, c.poseNote(m.ParamTypes[i], argType))
						}
					}
				}
				return c.callResult(e, types.FuncType{Params: m.ParamTypes, Return: m.ReturnType, MayFail: m.MayFail, NoValue: m.NoValue}, tt.Name+"."+m.Name)
			}
			c.addError(e.Token.Pos, "%s has no method %s", tt.Name, e.Fn.(*ast.MemberExpr).Member)
			return types.AnyType{}
		}
		if typeName != "" {
			methods := c.info.LearnImpls[typeName]
			ft, ok := methods[member.Member]
			if !ok {
				// A field holding a function is called the way a method is —
				// on a sum too, when every variant carries it.
				if st, isSum := c.completeType(objType).(types.SumType); isSum {
					// Every variant's field has to hold a function. Where they
					// disagree, inferSumMember answers the field as unknown,
					// which must not let a variant holding an int through.
					for _, v := range st.Variants {
						for _, f := range v.Fields {
							if f.Name != member.Member {
								continue
							}
							switch types.Unwrap(f.Type).(type) {
							case types.FuncType, types.AnyType:
							default:
								c.addError(e.Token.Pos, "%s.%s is %s in %s, not a function, and cannot be called",
									typeName, member.Member, f.Type, v.Name)
								return types.AnyType{}
							}
						}
					}
					ft := c.inferSumMember(member, st)
					switch callee := types.Unwrap(ft).(type) {
					case types.FuncType:
						return c.checkFuncCall(e, callee, typeName+"."+member.Member)
					case types.AnyType:
						// Either nothing is known about the field, or
						// inferSumMember has already said why it cannot be read.
						return types.AnyType{}
					}
					c.addError(e.Token.Pos, "%s.%s is %s, not a function, and cannot be called", typeName, member.Member, ft)
					return types.AnyType{}
				}
				if kt, isKitty := c.completeType(objType).(types.KittyType); isKitty {
					for _, f := range kt.Fields {
						if f.Name != member.Member {
							continue
						}
						switch ft := types.Unwrap(f.Type).(type) {
						case types.FuncType:
							return c.checkFuncCall(e, ft, typeName+"."+member.Member)
						case types.AnyType:
							return types.AnyType{}
						}
						c.addError(e.Token.Pos, "%s.%s is %s, not a function, and cannot be called", typeName, member.Member, f.Type)
						return types.AnyType{}
					}
				}
				c.addError(e.Token.Pos, "%s has no method %s", typeName, member.Member)
				return types.AnyType{}
			}
			if len(args) != len(ft.Params) {
				c.addError(e.Token.Pos, "Method %s.%s expects %d arguments but got %d",
					typeName, member.Member, len(ft.Params), len(args))
				return ft.Return
			}
			for i, arg := range args {
				argType := c.adaptConst(arg, c.info.ExprTypes[arg], ft.Params[i])
				if argType != nil && !types.IsAny(argType) && !types.IsAny(ft.Params[i]) && !c.assignable(ft.Params[i], argType) {
					c.addError(e.Token.Pos, "Argument %d for %s.%s: expected %s but got %s%s",
						i+1, typeName, member.Member, ft.Params[i], argType, c.poseNote(ft.Params[i], argType))
				}
			}
			return c.callResult(e, ft, typeName+"."+member.Member)
		}
		if res, ok := c.stdPackageResult(member); ok {
			c.callees[e] = member.Object.(*ast.Ident).Name + "." + member.Member
			return res
		}
		return types.AnyType{}
	}

	// Handle chained calls (e.g. add(1)(2)) — check if callee returns a FuncType.
	fnType := c.inferExpr(e.Fn)
	if ft, ok := types.Unwrap(fnType).(types.FuncType); ok {
		return c.checkFuncCall(e, ft, "")
	}
	if _, isIdent := e.Fn.(*ast.Ident); !isIdent && !types.IsAny(types.Unwrap(fnType)) {
		c.addError(e.Token.Pos, "cannot call a value of type %s: it is not a function", fnType)
	}
	return types.AnyType{}
}

// checkFuncCall validates arguments against a FuncType and returns the result type.
// For partial application (fewer args), it returns a FuncType with the remaining params.
func (c *Checker) checkFuncCall(e *ast.CallExpr, ft types.FuncType, calleeName string) types.Type {
	args := c.callArgs(e)
	if len(args) > len(ft.Params) {
		if calleeName != "" {
			c.addError(e.Token.Pos, "Function %s expects at most %d arguments but got %d",
				calleeName, len(ft.Params), len(args))
		} else {
			c.addError(e.Token.Pos, "Function expects at most %d arguments but got %d",
				len(ft.Params), len(args))
		}
		return ft.Return
	}
	for i, arg := range args {
		argType := c.adaptConst(arg, c.info.ExprTypes[arg], ft.Params[i])
		if argType != nil && !types.IsAny(argType) && !types.IsAny(ft.Params[i]) && !c.assignable(ft.Params[i], argType) {
			c.addError(e.Token.Pos, "Argument %d: expected %s but got %s%s", i+1, ft.Params[i], argType, c.poseNote(ft.Params[i], argType))
		}
	}
	if len(args) < len(ft.Params) {
		remainingParams := make([]types.Type, len(ft.Params)-len(args))
		copy(remainingParams, ft.Params[len(args):])
		return types.FuncType{Params: remainingParams, Return: ft.Return, MayFail: ft.MayFail, NoValue: ft.NoValue}
	}
	return c.callResult(e, ft, calleeName)
}

// callResult is the type of a call that has every argument it needs: what the
// function returns, or, for one that may fail, the result that holds either
// that or the failure. The call is remembered by its callee's name, for the
// messages about a result that is not handled.
func (c *Checker) callResult(e *ast.CallExpr, ft types.FuncType, calleeName string) types.Type {
	if len(c.callArgs(e)) < len(ft.Params) {
		return ft.Return
	}
	if ft.MayFail {
		c.callees[e] = calleeName
	}
	return ft.Result()
}

// catchHandlerForm is how a program of this dialect writes the handler form.
func (c *Checker) catchForms() string {
	if c.dialect != nil && c.dialect.ShortBinding {
		return "x catch fallback or x catch err { ... }"
	}
	return "x ~> fallback or x ~> err { ... }"
}

func (c *Checker) catchHandlerForm() string {
	if c.dialect != nil && c.dialect.ShortBinding {
		return "x catch err { ... }"
	}
	return "x ~> err { ... }"
}

// functionFallback reports the name of a fallback that is a bare name holding
// a function, which the old recover called with the error.
func (c *Checker) functionFallback(e ast.Expr) (string, bool) {
	id, ok := e.(*ast.Ident)
	if !ok {
		return "", false
	}
	_, isFn := c.lookup(id.Name).(types.FuncType)
	return id.Name, isFn
}

// inferCatch checks `x ~> value` and `x ~> err { ... }` (Whisker: catch).
//
// A value on the right is the result as it stands, so a function there is a
// function the expression yields, never one it calls. Two older spellings are
// refused with a pointer to the handler form: Whisker's recover, and a lambda
// written where the value goes.
func (c *Checker) inferCatch(e *ast.CatchExpr) types.Type {
	switch {
	case e.Recover:
		if _, isLambda := e.Right.(*ast.LambdaExpr); isLambda {
			c.addError(e.Token.Pos, "recover is gone; write x catch err { ... } to handle the error")
		} else {
			if name, isFn := c.functionFallback(e.Right); isFn {
				c.addError(e.Token.Pos, "recover is gone; %s is a function, and x catch %s would return it without calling it: write x catch err { %s(err) } to call it with the error", name, name, name)
			} else {
				c.addError(e.Token.Pos, "recover is gone; write x catch fallback, or x |> f() catch fallback")
			}
		}
	default:
		if _, isLambda := e.Right.(*ast.LambdaExpr); isLambda {
			if c.dialect != nil && c.dialect.ShortBinding {
				c.addError(e.Token.Pos, "x catch fn(err) { ... } is no longer a handler: a function after catch is a value that is not called; write x catch err { ... }")
			} else {
				c.addError(e.Token.Pos, "x ~> paw(err) { ... } is no longer a handler: a function after ~> is a value that is not called; write x ~> err { ... }")
			}
		}
	}
	leftType := c.inferExpr(e.Left)
	c.rejectCatchOfNonFailing(e, leftType)
	// What `catch` hands on is what its left side holds when it succeeds. A
	// result that holds nothing then leaves no value to hand on.
	success := types.Success(leftType)
	_, isResult := types.Unwrap(leftType).(types.ResultType)
	none := false
	if r, ok := types.Unwrap(leftType).(types.ResultType); ok && r.Value == nil {
		none = true
		c.noValueCalls[e] = c.calleeOf(e.Left)
	}
	if e.Handler != nil {
		handlerType := c.inferHandler(e.Handler)
		if ft, ok := handlerType.(types.FuncType); ok && ft.MayFail {
			if rt, ok := c.catchResult(e, success, ft.Result()); ok {
				return rt
			}
		}
		if none {
			// Nothing on success, so what the catch gives is not the handler's.
			return types.AnyType{}
		}
		if !types.IsAny(success) && (isResult || !types.IsAny(leftType)) {
			return success
		}
		if ft, ok := handlerType.(types.FuncType); ok {
			return ft.Return
		}
		return handlerType
	}
	rightType := c.lazily(func() types.Type { return c.inferExpr(e.Right) })
	if rt, ok := c.catchResult(e, success, rightType); ok {
		return rt
	}
	if none {
		return types.AnyType{}
	}
	if !types.IsAny(success) {
		return success
	}
	return rightType
}

// rejectCatchOfNonFailing refuses a catch whose left side cannot fail: a
// literal, or anything else the checker knows is not a result, such as a number
// read from a typed variable. There is nothing to catch, so the fallback could
// never be used and would only hide a mistake. What is not known is left alone:
// it may be a result when it runs.
func (c *Checker) rejectCatchOfNonFailing(e *ast.CatchExpr, leftType types.Type) {
	switch e.Left.(type) {
	case *ast.IntLit, *ast.FloatLit, *ast.StringLit, *ast.BoolLit, *ast.NilLit, *ast.ListLit, *ast.MapLit:
		c.addError(e.Token.Pos, "%s cannot fail, so there is nothing to catch; remove the %s", ast.ExprString(e.Left), c.catchWord())
		return
	}
	t := types.Unwrap(leftType)
	if t == nil || types.IsAny(t) {
		return
	}
	if _, isResult := t.(types.ResultType); !isResult {
		c.addError(e.Token.Pos, "%s cannot fail (it is %s), so there is nothing to catch; remove the %s", ast.ExprString(e.Left), t, c.catchWord())
	}
}

// catchWord is the word that spells the catch operator in the program's
// dialect.
func (c *Checker) catchWord() string {
	if c.dialect != nil && c.dialect.ShortBinding {
		return "catch"
	}
	return "~>"
}

// inferHandler checks the block of a handler, a lambda of one parameter, with
// bring, bolt and slink refused in it.
func (c *Checker) inferHandler(e *ast.LambdaExpr) types.Type {
	return c.inferLambdaIn(e, true)
}

func (c *Checker) inferLambda(e *ast.LambdaExpr) types.Type {
	return c.inferLambdaIn(e, false)
}

func (c *Checker) inferLambdaIn(e *ast.LambdaExpr, handler bool) types.Type {
	// As for a named function: a lambda passed to lick runs per element, and a
	// bolt inside it has no loop of its own to leave.
	defer c.leaveLoops()()
	// A lambda is a function of its own, and `?` in it returns from it. A
	// handler's block is not: it runs as part of the function around it.
	var lam *fnContext
	if !handler {
		lam = &fnContext{lambda: true}
		defer func(prev *fnContext) { c.fn = prev }(c.fn)
		c.fn = lam
	}
	c.inHandler = handler
	c.pushScope()
	paramTypes := make([]types.Type, len(e.Params))
	for i, p := range e.Params {
		pt := c.resolveTypeExpr(p.TypeAnn)
		if handler && p.TypeAnn == nil {
			// The error a handler is given, so that match can take apart
			// the value it carries.
			pt = types.FurballType{}
		}
		paramTypes[i] = pt
		c.define(p.Name, pt)
	}
	retType := c.inferLambdaBody(e)
	c.popScope()
	ft := types.FuncType{Params: paramTypes, Return: retType}
	// A lambda whose body is a result gives a result, and one that passes a
	// failure on with ? may fail whatever it returns.
	if r, ok := types.Unwrap(retType).(types.ResultType); ok {
		ft.Return = types.Success(r)
		ft.MayFail = true
		ft.NoValue = r.Value == nil
	}
	if lam != nil && lam.tried {
		ft.MayFail = true
	}
	return ft
}

// requireMayFailInHandler holds the value a handler's block ends with to what
// the function around it declares, when that value is a failure: the block
// runs as part of the function, so a failure it makes is the function's.
func (c *Checker) requireMayFailInHandler(e ast.Expr) {
	if c.inHandler && c.isFailingCall(e) {
		c.requireMayFail(e.Pos())
	}
}

// inferLambdaBody infers the result type of a lambda. A block body is checked
// statement by statement; its type comes from a trailing expression statement,
// and is otherwise left open, since `bring` may return from anywhere in it.
func (c *Checker) inferLambdaBody(e *ast.LambdaExpr) types.Type {
	if e.Block == nil {
		t := c.inferExpr(e.Body)
		c.requireMayFailInHandler(e.Body)
		return t
	}

	// `bring` inside a block body returns from the lambda, not from any
	// enclosing function. A lambda declares no return type, so anything goes.
	prevReturnType := c.currentReturnType
	c.currentReturnType = types.AnyType{}
	defer func() { c.currentReturnType = prevReturnType }()

	var retType types.Type = types.AnyType{}
	for i, stmt := range e.Block {
		if exprStmt, ok := stmt.(*ast.ExprStmt); ok && i == len(e.Block)-1 {
			retType = c.inferExpr(exprStmt.Expr)
			c.requireMayFailInHandler(exprStmt.Expr)
			continue
		}
		c.checkStmt(stmt)
	}
	return retType
}

func (c *Checker) inferList(e *ast.ListLit) types.Type {
	if len(e.Items) == 0 {
		return types.ListType{Elem: types.AnyType{}}
	}
	items := make([]types.Type, len(e.Items))
	for i, item := range e.Items {
		items[i] = c.inferExpr(item)
		c.rejectNoValue(e.Token.Pos, item)
	}
	return c.listOf(e, items)
}

// checkWhileStmt checks the conditional form of purr.
//
// The condition must be a bool, the same as `sniff`: a loop that ran on
// whatever `to_int(line)` happened to return would be asking a different
// question than the one written down.
func (c *Checker) checkWhileStmt(s *ast.WhileStmt) {
	condType := types.Unwrap(c.lazily(func() types.Type { return c.inferValue(s.Cond) }))
	c.rejectNoValue(s.Token.Pos, s.Cond)
	if !types.IsAny(condType) {
		if _, ok := condType.(types.BoolType); !ok {
			c.addError(s.Token.Pos, "Condition must be bool, got %s", condType)
		}
	}
	defer c.enterLoop()()
	c.pushScope()
	for _, stmt := range s.Body {
		c.checkStmt(stmt)
	}
	c.popScope()
}

// checkLoopJump reports bolt or slink written where there is no loop to leave.
//
// Without this the compiler passed the break straight to Go, which rejected it
// with a message about generated code the reader never wrote.
func (c *Checker) checkLoopJump(pos token.Position, keyword string) {
	if c.loopDepth == 0 && c.inHandler {
		c.addError(pos, "%s is not allowed in the block of %s for now; it has no loop of its own to leave", c.term(keyword), c.catchHandlerForm())
	} else if c.loopDepth == 0 {
		c.addError(pos, "%s used outside a %s loop", c.term(keyword), c.term("purr"))
	}
}

// assignable reports whether a value of type src may be used where dst is
// wanted. It is Equals, except that a pose is satisfied structurally: a kitty
// or collar with every method the pose requires, with matching signatures, is
// accepted wherever the pose is.
func (c *Checker) assignable(dst, src types.Type) bool {
	if dst.Equals(src) {
		df, dok := types.Unwrap(dst).(types.FuncType)
		sf, sok := types.Unwrap(src).(types.FuncType)
		return !dok || !sok || types.FailFits(df, sf)
	}
	trick, ok := types.Unwrap(dst).(types.TrickType)
	if !ok {
		return false
	}
	return c.missingForPose(trick, src) == ""
}

// missingForPose answers what stops src from satisfying the pose, or "" if it
// does (or cannot be told apart from something that does).
func (c *Checker) missingForPose(trick types.TrickType, src types.Type) string {
	src = types.Unwrap(src)
	if types.IsAny(src) {
		return ""
	}
	var have map[string]types.FuncType
	var name string
	switch st := src.(type) {
	case types.KittyType:
		name, have = st.Name, c.learnSigs[st.Name]
	case types.SumType:
		name, have = st.Name, c.learnSigs[st.Name]
	case types.CollarType:
		name, have = st.Name, c.learnSigs[st.Name]
	case types.TrickType:
		// A pose satisfies another when it declares everything the other does.
		name, have = st.Name, map[string]types.FuncType{}
		for _, m := range c.info.TrickTypes[st.Name].Methods {
			have[m.Name] = types.FuncType{Params: m.ParamTypes, Return: m.ReturnType, MayFail: m.MayFail, NoValue: m.NoValue}
		}
	default:
		return fmt.Sprintf("%s has no methods", src)
	}
	full := c.info.TrickTypes[trick.Name]
	for _, m := range full.Methods {
		ft, ok := have[m.Name]
		if !ok {
			return fmt.Sprintf("%s does not satisfy %s: missing method %s", name, trick.Name, m.Name)
		}
		if len(ft.Params) != len(m.ParamTypes) {
			return fmt.Sprintf("%s does not satisfy %s: method %s takes %d arguments, not %d",
				name, trick.Name, m.Name, len(ft.Params), len(m.ParamTypes))
		}
		for i := range ft.Params {
			if !types.IsAny(ft.Params[i]) && !types.IsAny(m.ParamTypes[i]) && !ft.Params[i].Equals(m.ParamTypes[i]) {
				return fmt.Sprintf("%s does not satisfy %s: method %s takes %s as argument %d, not %s",
					name, trick.Name, m.Name, ft.Params[i], i+1, m.ParamTypes[i])
			}
		}
		if !types.IsAny(ft.Return) && !types.IsAny(m.ReturnType) && !ft.Return.Equals(m.ReturnType) {
			return fmt.Sprintf("%s does not satisfy %s: method %s returns %s, not %s",
				name, trick.Name, m.Name, ft.Return, m.ReturnType)
		}
		want := types.FuncType{Params: m.ParamTypes, Return: m.ReturnType, MayFail: m.MayFail}
		if !types.FailFits(want, ft) {
			return fmt.Sprintf("%s does not satisfy %s: method %s may fail, which %s does not allow; declare it as %s",
				name, trick.Name, m.Name, trick.Name, c.methodSig(m.Name, types.FuncType{Params: m.ParamTypes, Return: m.ReturnType, MayFail: ft.MayFail}))
		}
	}
	return ""
}

// methodSig writes a method's signature as a trick declares it.
func (c *Checker) methodSig(name string, ft types.FuncType) string {
	return name + strings.TrimPrefix(c.typeName(ft), c.term("paw"))
}

// poseNote explains, for an error message, why a type does not satisfy a pose
// or a function type.
func (c *Checker) poseNote(dst, src types.Type) string {
	if df, ok := types.Unwrap(dst).(types.FuncType); ok {
		if sf, ok := types.Unwrap(src).(types.FuncType); ok && !types.FailFits(df, sf) {
			return fmt.Sprintf(" (the function may fail, which %s does not allow; declare the type as %s)",
				c.typeName(df), c.typeName(types.FuncType{Params: df.Params, Return: df.Return, MayFail: sf.MayFail}))
		}
	}
	// A result is not the value it may hold: it has to be handled first.
	if _, isResult := types.Unwrap(src).(types.ResultType); isResult {
		if _, wantsResult := types.Unwrap(dst).(types.ResultType); !wantsResult && !types.IsAny(types.Unwrap(dst)) {
			return fmt.Sprintf(" (it may fail, so it is %s and not %s: add ? to pass the failure on, or handle it with %s)",
				c.typeName(src), c.typeName(dst), c.catchForms())
		}
	}
	if trick, ok := types.Unwrap(dst).(types.TrickType); ok {
		if why := c.missingForPose(trick, src); why != "" {
			return " (" + why + ")"
		}
	}
	return ""
}

// markTailCalls records the statements of fn's body that call fn itself in
// tail position: `bring fn(a, b)`, with every argument supplied and the name
// still reaching fn where it is written.
//
// Only the body's own statements are looked at, through the blocks of sniff
// and purr. A lambda or a nested meow is a function of its own, whose bring
// returns from it rather than from fn, so neither is entered.
func (c *Checker) markTailCalls(fn *ast.FuncStmt, stmts []ast.Stmt) {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ast.ReturnStmt:
			if c.isSelfTailCall(fn, s) {
				c.info.TailCalls[s] = true
			}
		case *ast.IfStmt:
			c.markTailCalls(fn, s.Body)
			c.markTailCalls(fn, s.ElseBody)
		case *ast.RangeStmt:
			c.markTailCalls(fn, s.Body)
		case *ast.WhileStmt:
			c.markTailCalls(fn, s.Body)
		}
	}
}

func (c *Checker) isSelfTailCall(fn *ast.FuncStmt, s *ast.ReturnStmt) bool {
	// A call that jumps back to the top would skip the contract's checks on the
	// way in and out, so a function with a contract is called like any other.
	if len(fn.Requires) > 0 || len(fn.Ensures) > 0 {
		return false
	}
	call, ok := s.Value.(*ast.CallExpr)
	if !ok {
		return false
	}
	ident, ok := call.Fn.(*ast.Ident)
	if !ok || ident.Name != fn.Name || !c.info.FuncRefs[ident] {
		return false
	}
	return len(call.Args) == len(fn.Params)
}

// checkPurityPattern walks the expressions a pattern evaluates — the values a
// literal or range pattern compares against, at any depth.
func (c *Checker) checkPurityPattern(fnName string, pat ast.Pattern) {
	switch p := pat.(type) {
	case *ast.LiteralPattern:
		c.checkPurityExpr(fnName, p.Value)
	case *ast.RangePattern:
		c.checkPurityExpr(fnName, p.Low)
		c.checkPurityExpr(fnName, p.High)
	case *ast.ConstructorPattern:
		for _, a := range p.Args {
			c.checkPurityPattern(fnName, a)
		}
	}
}

// fnContext is what the body being checked is: a function, or a lambda. It
// decides where `?` and a failing statement are allowed.
type fnContext struct {
	// name is the function's name, for messages.
	name string
	// declared is set when the function writes a return type. One that does
	// not is not checked for failing: it is the older, looser kind.
	declared bool
	// ret is the type it returns on success, when it declares one.
	ret types.Type
	// mayFail is set when it declares that it may fail: `int | error`, or
	// `error`.
	mayFail bool
	// noValue is set for a result of `error` alone: it returns no value on
	// success.
	noValue bool
	// test is set for a test or example function, where a failure fails the
	// test and so `?` is always allowed.
	test bool
	// lambda is set for a lambda: `?` in it returns from it.
	lambda bool
	// decl is the declaration of a named function.
	decl *ast.FuncStmt
	// tried is set once `?` is used in a lambda: it may fail, whatever its
	// body gives.
	tried bool
}

// enterFunc starts checking a function body, returning a function that
// restores what was there.
func (c *Checker) enterFunc(name string, declared bool, ret types.Type, mayFail, noValue bool) func() {
	prev := c.fn
	c.fn = &fnContext{name: name, declared: declared, ret: ret, mayFail: mayFail, noValue: noValue, test: c.isTestName(name)}
	return func() { c.fn = prev }
}

// isTestName reports whether a function's name marks it as a test or an
// example, in the program's dialect.
func (c *Checker) isTestName(name string) bool {
	d := dialect.Meow
	if c.dialect != nil {
		d = c.dialect
	}
	return strings.HasPrefix(name, d.Prefixes.Test) || strings.HasPrefix(name, d.Prefixes.Output)
}

// canTry reports whether the code being checked may pass a failure on: the top
// level, a test, a lambda, a function that declares it may fail, and one that
// declares no return type at all. A function declared to return something that
// cannot fail has nowhere to send it.
func (c *Checker) canTry() bool {
	f := c.fn
	return f == nil || f.lambda || f.test || !f.declared || f.mayFail
}

// mayFailWrite is what a function that may fail should have written: its
// result type with `| error` after it.
func (c *Checker) mayFailWrite(f *fnContext) string {
	if f.ret == nil || types.IsAny(f.ret) {
		return c.term("furball")
	}
	return c.typeName(f.ret) + " | " + c.term("furball")
}

// inferTry checks `x?`: the value x holds when it succeeds, and when it is a
// failure, the enclosing function returns it.
func (c *Checker) inferTry(e *ast.TryExpr) types.Type {
	n := len(c.errors)
	t := c.inferExpr(e.X)
	switch {
	case c.inContractClause && c.fn == c.contractFn:
		c.addError(e.Token.Pos, "? cannot be used in a contract clause: a clause states what is true and does not leave the function; work the value out in the body and state a fact about it")
	case c.lazy > 0:
		c.addError(e.Token.Pos, "? cannot be used in a part that may not run or that runs again each turn (the right side of a logical operator, the default of a catch, an arm of a match, a loop's condition): work it out on a line of its own first, and use that")
	case c.inHandler:
		c.addError(e.Token.Pos, "? is not allowed in the block of %s for now: the block is a function the expression calls, so it would leave the block and not the code around it", c.catchHandlerForm())
	case !c.canTry():
		c.addError(e.Token.Pos, "? passes a failure on from function %s, which cannot fail: declare that it may fail by writing %s, or handle the failure here with %s",
			c.fn.name, c.mayFailWrite(c.fn), c.catchForms())
	}
	if c.fn != nil && c.fn.lambda {
		c.fn.tried = true
	}
	r, ok := types.Unwrap(t).(types.ResultType)
	if len(c.errors) == n && (ok || types.IsAny(types.Unwrap(t))) {
		c.noteMayFail()
	}
	if !ok {
		// An unknown type may be a result: that is left to the running
		// program. One that is known and is not, cannot fail.
		if !types.IsAny(types.Unwrap(t)) {
			c.addError(e.Token.Pos, "%s cannot fail, so there is nothing to pass on; remove the ?", ast.ExprString(e.X))
		}
		return t
	}
	if r.Value == nil {
		c.noValueCalls[e] = c.calleeOf(e.X)
		return types.AnyType{}
	}
	return r.Value
}

// calleeOf names what an expression that gives a result called, for a message.
func (c *Checker) calleeOf(e ast.Expr) string {
	if name, ok := c.callees[e]; ok && name != "" {
		return name
	}
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return "the function"
}

// inferValue infers an expression that is used as a value: operated on,
// indexed, tested. A result is not one until `?` or `catch` has handled it, so
// it is reported there, and the value it would hold stands in so that nothing
// else is said about it.
func (c *Checker) inferValue(e ast.Expr) types.Type {
	return c.requireValue(e, c.inferExpr(e))
}

// describeValue names what a result would be used as, for a message.
func (c *Checker) describeValue(r types.ResultType) string {
	if r.Value == nil {
		return "a value"
	}
	return c.typeName(r.Value)
}

// describeResult names the expression that gives a result, for a message.
func (c *Checker) describeResult(e ast.Expr) string {
	if name, ok := c.callees[e]; ok && name != "" {
		return name
	}
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return "this call"
}

// rejectDiscarded reports a statement that is a result and nothing else: its
// value, or its failure, would be dropped without a word.
func (c *Checker) rejectDiscarded(e ast.Expr, t types.Type) {
	if _, ok := types.Unwrap(t).(types.ResultType); !ok {
		return
	}
	c.addError(e.Pos(), "%s may fail, and its result is thrown away here: add ? to pass the failure on, or handle it with %s",
		c.describeResult(e), c.catchForms())
}

// requireMayFail checks a statement that fails the function — hiss (Whisker:
// err) written as a statement or returned — against what the function declares:
// a function written to return something that cannot fail has nowhere to send
// the failure.
func (c *Checker) requireMayFail(pos token.Position) {
	f := c.fn
	if f == nil || f.lambda || f.test || !f.declared || f.mayFail {
		return
	}
	c.addError(pos, "Function %s declares return type %s but calls %s, so it may fail; declare it may fail by writing %s",
		f.name, c.typeName(f.ret), c.term("hiss"), c.mayFailWrite(f))
}

// refuseFailureStatement refuses hiss (Whisker: err) written as a statement.
// A failure is a value now, and a statement throws its value away; the function
// is left with one by returning it (#253). The advice carries the argument
// that was written.
func (c *Checker) refuseFailureStatement(e ast.Expr) {
	var args []ast.Expr
	switch e := e.(type) {
	case *ast.CallExpr:
		args = c.callArgs(e)
	case *ast.PipeExpr:
		args = []ast.Expr{e.Left}
		if call, ok := e.Right.(*ast.CallExpr); ok {
			args = append(args, call.Args...)
		}
	}
	text := make([]string, len(args))
	for i, a := range args {
		text[i] = ast.ExprStringIn(a, c.dialect)
	}
	hiss := fmt.Sprintf("%s(%s)", c.term("hiss"), strings.Join(text, ", "))
	if c.fn == nil {
		c.addError(e.Pos(), "%s as a statement fails nothing: a failure is a value, and a statement discards it; at the top of the program, make it a value and handle it with %s, or end the program with %s",
			hiss, c.catchForms(), c.term("scram"))
		return
	}
	c.addError(e.Pos(), "%s as a statement fails nothing: a failure is a value, and a statement discards it; write `%s %s` to fail the function with it",
		hiss, c.term("bring"), hiss)
}

// isFailingCall reports whether an expression is a call of hiss (Whisker: err),
// written directly or after a pipe.
func (c *Checker) isFailingCall(e ast.Expr) bool {
	isHiss := func(fn ast.Expr) bool {
		id, ok := fn.(*ast.Ident)
		return ok && c.reachesBuiltin(id.Name) && c.canon(id.Name) == "hiss"
	}
	switch e := e.(type) {
	case *ast.CallExpr:
		return isHiss(e.Fn)
	case *ast.PipeExpr:
		if call, ok := e.Right.(*ast.CallExpr); ok {
			return isHiss(call.Fn)
		}
		return isHiss(e.Right)
	}
	return false
}

// checkFailureOf checks what a failure is made from: a message, or a value of a
// type the program defined — a sum type, a struct or a new type — or an error
// that is already one. A number, a bool or a list is not a failure.
func (c *Checker) checkFailureOf(pos token.Position, args []ast.Expr) {
	if len(args) != 1 {
		return
	}
	t := c.info.ExprTypes[args[0]]
	switch types.Unwrap(t).(type) {
	case types.IntType, types.ByteType, types.FloatType, types.NumType, types.BoolType,
		types.NilType, types.ListType, types.MapType, types.FuncType, types.ResultType:
		c.addError(pos, "%s cannot make a failure from %s: give it a message, or a value of a type you defined (a %s with variants, a %s or a %s)",
			c.term("hiss"), c.typeName(t), c.term("kitty"), c.term("kitty"), c.term("collar"))
	}
}

// isBareError reports whether a declared result type is `error` alone.
func isBareError(te ast.TypeExpr) bool {
	bt, ok := te.(*ast.BasicType)
	return ok && bt.Name == "furball"
}

// rejectNoValue reports an expression that holds no value on success — a `?`
// or a catch of a result that is `error` alone — where a value is wanted:
// bound, passed, computed with or returned. It is a statement.
func (c *Checker) rejectNoValue(pos token.Position, e ast.Expr) {
	callee, ok := c.noValueCalls[e]
	if !ok {
		return
	}
	if callee == "" {
		callee = "the function"
	}
	c.addError(pos, "%s returns no value on success, so what is left once it is handled is not a value; write it as a statement",
		callee)
}

// stdPackageResult is the type of a call to a function of Meow's own `file` or
// `http` package. What those read comes from outside the program, so each call
// is a result: the value, or the failure that reading it met. They are named
// for what they hand back, where it is known.
func (c *Checker) stdPackageResult(m *ast.MemberExpr) (types.Type, bool) {
	obj, ok := m.Object.(*ast.Ident)
	if !ok || c.bound(obj.Name) {
		return nil, false
	}
	path, ok := c.info.ImportNames[obj.Name]
	if !ok || c.goImports[obj.Name] {
		return nil, false
	}
	switch path {
	case "file":
		switch m.Member {
		case "snoop":
			return types.ResultType{Value: types.StringType{}}, true
		case "stalk":
			return types.ResultType{Value: types.ListType{Elem: types.StringType{}}}, true
		}
	case "http":
		return types.ResultType{Value: types.AnyType{}}, true
	}
	return nil, false
}

// convertedFrom is the type of to_int or to_float given args: text may not be a
// number, so converting it gives a result; a number or a bool always converts,
// so it gives the number. What is not known to be either is left unknown,
// which neither promises a number nor refuses `?` and `catch`.
func (c *Checker) convertedFrom(e *ast.CallExpr, args []ast.Expr, target types.Type) types.Type {
	if len(args) != 1 {
		return target
	}
	switch at := types.Unwrap(c.info.ExprTypes[args[0]]).(type) {
	case types.StringType:
		c.callees[e] = c.canon(e.Fn.(*ast.Ident).Name)
		return types.ResultType{Value: target}
	case types.AnyType, nil:
		return types.AnyType{}
	default:
		_ = at
		return target
	}
}
