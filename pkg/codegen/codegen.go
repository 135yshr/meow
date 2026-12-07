package codegen

import (
	"fmt"
	"maps"
	"sort"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/builtins"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/gopkg"
	"github.com/135yshr/meow/pkg/mutation"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// Generator produces Go source code from a Meow AST.
type Generator struct {
	funcs     []string
	topLevel  []string
	imports   map[string]string // meow pkg name → Go import path
	testMode  bool
	testFuncs []string   // names of the assertion test functions
	propFuncs []propFunc // property test functions, with their examples
	// contractTargets are the functions whose contracts are tried on generated
	// inputs, and contractProps those of them that can be.
	contractTargets map[string]bool
	// contracted names the top-level functions that have a precondition, so a
	// call of one can note where it is made from.
	contracted    map[string]bool
	contractProps []contractProp
	catwalkFuncs  []string // names of the output-comparing test functions
	catwalkOutput CatwalkOutput
	// dialect is the surface language the program was written in; nil is meow.
	// Its table says which prefixes mark a test function.
	dialect           *dialect.Dialect
	mutations         map[ast.Expr][]mutation.MutationEntry
	listMutations     map[*ast.ListPattern][]mutation.MutantID
	coverEnabled      bool
	coverFilename     string
	coverBlocks       []coverBlock
	typeInfo          *checker.TypeInfo
	currentReturnType types.Type // return type of the function currently being generated
	kittyDefs         map[string]*ast.KittyStmt
	collarDefs        map[string]*ast.CollarStmt
	aliasToPackage    map[string]string // alias → real package name
	packageToAlias    map[string]string // real package name → alias
	// tailFn is the top-level function being generated when its body calls
	// itself in tail position, and nil otherwise; see genTailLoop.
	tailFn *ast.FuncStmt
	// variantSum names the sum kitty each variant constructor belongs to.
	// The variants themselves are in kittyDefs, as the kitties they build.
	variantSum map[string]string
	// goImports holds the imports written as `nab go "path"`, by the name the
	// program calls them: name → Go import path. They are kept apart from
	// Meow's own imports and emitted under their own prefix, so a Go package
	// called `testing` cannot take the place of the one the test wrapper
	// needs.
	goImports map[string]string
	// goSource reads what a Go package exports; nil spells members by rule.
	goSource gopkg.Source
	// goMembers holds the Go name settled for each member written on a Go
	// package, by import path.
	goMembers map[goMember]string
	// nativeVars holds the identifiers currently emitted as native Go values
	// (int64, string, ...) rather than as meow.Value. It is populated while
	// generating a fully-typed function body, and is what lets the untyped
	// generator box such an identifier when handing it to a runtime helper.
	nativeVars map[string]types.Type
	// globalVars names the bindings written at the top level of the program, in
	// source order. They become package-level Go variables so that functions can
	// read them; see genStmtInner's VarStmt case.
	globalVars []string
	// usedPackages records the `nab` packages a selector was actually emitted
	// for, so an import nothing calls can be left out. It is recorded where the
	// selector is written rather than read back out of the rendered source,
	// which would also match a package name appearing inside a string literal.
	usedPackages map[string]bool
	// hoistedVar is the top-level binding currently being generated, if any.
	// Holding the node itself rather than a depth counter keeps a `nyan` nested
	// inside a top-level `sniff` block a local, which is what it is.
	hoistedVar *ast.VarStmt
	// hoistedDestruct is the top-level tuple binding being generated, whose
	// names are declared at package level.
	hoistedDestruct *ast.DestructStmt
	// destructN numbers the temporaries a tuple binding makes.
	destructN int
	// nestedFuncs names the `meow`s declared inside the body being generated.
	// They are emitted as closures held in meow.Value variables rather than as
	// package-level Go functions, so that they can read the enclosing scope the
	// way the playground interpreter lets them. A call therefore dispatches
	// through meow.Call, and a name here shadows a top-level function of the
	// same name, as it does for the checker.
	nestedFuncs map[string]bool
}

// enterNestedScope starts tracking nested function names, returning a function
// that restores the previous set.
func (g *Generator) enterNestedScope() func() {
	prev := g.nestedFuncs
	g.nestedFuncs = make(map[string]bool, len(prev))
	maps.Copy(g.nestedFuncs, prev)
	return func() { g.nestedFuncs = prev }
}

// isNestedFunc reports whether name is a `meow` declared inside the body being
// generated, and so held as a value rather than emitted as a Go function.
func (g *Generator) isNestedFunc(name string) bool {
	return g.nestedFuncs[name]
}

// hoistNestedFuncs declares every `meow` written in body up front, so that one
// can call another regardless of which comes first — which is what the
// interpreter does, since it registers them all before running anything.
//
// The declaration is separate from the assignment because a closure that refers
// to itself, or to a sibling declared later, needs the name to exist before the
// function value does.
func (g *Generator) hoistNestedFuncs(body []ast.Stmt) string {
	var b strings.Builder
	for _, stmt := range body {
		fn, ok := stmt.(*ast.FuncStmt)
		if !ok {
			continue
		}
		g.nestedFuncs[fn.Name] = true
		// It starts as an unbound placeholder, so that calling one
		// before its declaration has run says so — the interpreter answers
		// "undefined function" there, where a nil meow.Value would be a bare Go
		// nil dereference. _ = name because Go rejects a variable that is only
		// ever assigned, and a nested function nothing calls is still valid.
		fmt.Fprintf(&b, "\tvar %s meow.Value = meow.NewUnbound(\"Hiss! undefined function %s, nya~\")\n\t_ = %s\n",
			goIdent(fn.Name), fn.Name, goIdent(fn.Name))
	}
	return b.String()
}

// genNestedFunc emits a `meow` written inside another as a closure bound to the
// name hoisted for it. The body is generated boxed, like a lambda's, so it
// reads an enclosing typed function's parameters through the same boxing an
// ordinary runtime call gets.
func (g *Generator) genNestedFunc(fn *ast.FuncStmt) string {
	names := make([]string, len(fn.Params))
	for i, p := range fn.Params {
		names[i] = p.Name
	}
	defer g.enterBoxedScope(names...)()
	defer g.enterNestedScope()()

	var b strings.Builder
	fmt.Fprintf(&b, "%s = meow.NewFuncWithArity(%q, %d, func(args ...meow.Value) meow.Value {\n\t%s\n",
		goIdent(fn.Name), fn.Name, len(fn.Params), g.genLambdaParamBindings(fn.Params))
	b.WriteString(g.callerPrologue())
	var body strings.Builder
	body.WriteString(g.hoistNestedFuncs(fn.Body))
	for _, stmt := range fn.Body {
		body.WriteString("\t")
		body.WriteString(g.genStmt(stmt))
		body.WriteString("\n")
	}
	if !g.blockAlwaysReturns(fn.Body) {
		body.WriteString("\treturn meow.NewUnit()\n")
	}
	b.WriteString(g.wrapBoxedBody(fn, body.String()))
	b.WriteString("})")
	return b.String()
}

// bindNativeVar records that name is currently held in a native Go variable of
// type t, or that it is not, when t is not a native type.
func (g *Generator) bindNativeVar(name string, t types.Type) {
	if g.nativeVars == nil {
		return
	}
	if t != nil && isNativeType(t) {
		g.nativeVars[name] = t
		return
	}
	delete(g.nativeVars, name)
}

// enterNativeScope starts tracking native variables, returning a function that
// restores the previous set.
func (g *Generator) enterNativeScope() func() {
	prev := g.nativeVars
	g.nativeVars = make(map[string]types.Type, len(prev))
	maps.Copy(g.nativeVars, prev)
	return func() { g.nativeVars = prev }
}

// heldAsValue reports whether name is a variable the enclosing typed function
// keeps in a meow.Value rather than a native Go type.
//
// It answers false outside a typed function body, where nothing is tracked and
// the question does not arise.
func (g *Generator) heldAsValue(name string) bool {
	if g.nativeVars == nil {
		return false
	}
	_, native := g.nativeVars[name]
	return !native
}

// enterBoxedScope opens a scope in which the given names are bound to
// meow.Value variables. Whatever those names meant outside is shadowed, so they
// must stop counting as native — otherwise genIdent would box a value that is
// already boxed. Returns a function that restores the previous set.
func (g *Generator) enterBoxedScope(names ...string) func() {
	restore := g.enterNativeScope()
	for _, name := range names {
		g.bindNativeVar(name, nil)
	}
	return restore
}

type coverBlock struct {
	file                                          string
	startLine, startCol, endLine, endCol, numStmt int
}

var stdPackages = map[string]string{
	"clock":   "github.com/135yshr/meow/runtime/clock",
	"env":     "github.com/135yshr/meow/runtime/env",
	"random":  "github.com/135yshr/meow/runtime/random",
	"testing": "github.com/135yshr/meow/runtime/testing",
}

// knownPackages names Meow's own packages, in order, for an error that has to
// say what there is.
func knownPackages() []string {
	names := make([]string, 0, len(stdPackages))
	for name := range stdPackages {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// resolveImportName resolves name to a real package name, considering aliases.
// Returns (realPkg, true) if the name refers to an imported package,
// or ("", false) if it does not.
func (g *Generator) resolveImportName(name string) (string, bool) {
	if rp, isAlias := g.aliasToPackage[name]; isAlias {
		return rp, true
	}
	if _, imported := g.imports[name]; imported {
		if _, hasAlias := g.packageToAlias[name]; !hasAlias {
			return name, true
		}
		return "", false
	}
	return "", false
}

// capitalizeFirst returns s with its first byte uppercased.
// Returns s unchanged if s is empty.
func capitalizeFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// goName spells a name the way Go writes it when the package's own names are
// not known: new_from_config becomes NewFromConfig. With the names known,
// resolveGoMembers settles a member first and this is only the fallback.
//
// A name already written in Go's own spelling is left alone, which is the way
// out for the ones this cannot reach.
func goName(member string) string { return gopkg.Spell(member) }

// New creates a new code generator.
func New() *Generator {
	return &Generator{}
}

// NewTest creates a code generator in test mode.
func NewTest() *Generator {
	return &Generator{testMode: true}
}

// SetTypeInfo stores type checking results for use in code generation.
func (g *Generator) SetTypeInfo(ti *checker.TypeInfo) {
	g.typeInfo = ti
}

// SetDialect tells the generator which surface language the program was
// written in, so that it reads the test-function prefixes from that dialect's
// table. The default is meow.
func (g *Generator) SetDialect(d *dialect.Dialect) {
	g.dialect = d
}

// prefixes are the test-function prefixes of the generator's dialect.
func (g *Generator) prefixes() dialect.Prefixes {
	if g.dialect == nil {
		return dialect.Meow.Prefixes
	}
	return g.dialect.Prefixes
}

// lineComment is how the generator's dialect opens a line comment, as a
// message shows the `Output:` block it expects.
func (g *Generator) lineComment() string {
	if g.dialect == nil {
		return dialect.Meow.LineComment
	}
	return g.dialect.LineComment
}

// SetCatwalkOutput sets the expected output map for the output-comparing test
// functions (catwalk_ in meow, example_ in Whisker).
func (g *Generator) SetCatwalkOutput(co CatwalkOutput) {
	g.catwalkOutput = co
}

// SetMutations sets the mutation schema for schemata-based mutation testing.
func (g *Generator) SetMutations(m map[ast.Expr][]mutation.MutationEntry) {
	g.mutations = m
}

// SetListMutations sets the list patterns whose length a mutant changes: the
// pattern asks for a rest when it has none, or for none when it has one, while
// one of those mutants runs.
func (g *Generator) SetListMutations(m map[*ast.ListPattern][]mutation.MutantID) {
	g.listMutations = m
}

// listHasRest is the Go bool that says whether a list pattern takes a rest:
// whether it has one, unless a mutant that swaps that is running.
func (g *Generator) listHasRest(p *ast.ListPattern) string {
	ids := g.listMutations[p]
	if len(ids) == 0 {
		return fmt.Sprintf("%t", p.Rest != nil)
	}
	conds := make([]string, len(ids))
	for i, id := range ids {
		conds[i] = fmt.Sprintf("__mutant == %d", id)
	}
	swapped := strings.Join(conds, " || ")
	if p.Rest != nil {
		return "!(" + swapped + ")"
	}
	return "(" + swapped + ")"
}

// EnableCoverage activates statement coverage instrumentation.
func (g *Generator) EnableCoverage(filename string) {
	g.coverEnabled = true
	g.coverFilename = filename
}

// Generate produces Go source code from a Program AST.
func (g *Generator) Generate(prog *ast.Program) (string, error) {
	if err := g.checkGoImportShadowing(prog); err != nil {
		return "", err
	}
	if err := g.resolveGoMembers(prog); err != nil {
		return "", err
	}
	g.collectKittyDefs(prog)
	g.collectContracted(prog)
	for _, stmt := range prog.Stmts {
		switch stmt.(type) {
		case *ast.KittyStmt, *ast.BreedStmt, *ast.CollarStmt:
			continue
		}
		if fn, ok := stmt.(*ast.FuncStmt); ok {
			g.funcs = append(g.funcs, g.genFuncDecl(fn))
		} else {
			code, err := g.genTopLevelStmt(stmt)
			if err != nil {
				return "", err
			}
			if code != "" {
				g.topLevel = append(g.topLevel, code)
			}
		}
	}
	return g.emit(), nil
}

// genTopLevelStmt generates one statement written at the top level of the
// program, hoisting a binding there to package scope.
//
// Top-level bindings used to be generated as locals of the wrapper that runs
// the program, so a function referring to one failed to build with Go's
// "undefined: name" — a constant declared once and read from a function, the
// most ordinary shape there is, did not work. The playground interpreter puts
// them in the global environment and has always resolved them, so this is what
// makes the two backends agree.
func (g *Generator) genTopLevelStmt(stmt ast.Stmt) (string, error) {
	if v, ok := stmt.(*ast.VarStmt); ok && v.Name != "_" && !isGeneratedName(v.Name) {
		g.globalVars = append(g.globalVars, v.Name)
		g.hoistedVar = v
		defer func() { g.hoistedVar = nil }()
	}
	if d, ok := stmt.(*ast.DestructStmt); ok {
		hoist := true
		for _, b := range ast.PatternBindings(d.Pattern) {
			hoist = hoist && !isGeneratedName(b.Name)
		}
		if hoist {
			for _, b := range ast.PatternBindings(d.Pattern) {
				g.globalVars = append(g.globalVars, b.Name)
			}
			g.hoistedDestruct = d
			defer func() { g.hoistedDestruct = nil }()
		}
	}
	return g.genStmtOrError(stmt)
}

// isGeneratedName reports whether a name is one the generator emits itself.
//
// Hoisting such a binding to package scope would redeclare that identifier —
// `nyan main = 5` against the program's own entry point — so it stays a local
// of the wrapper, exactly where it was before hoisting existed. It is then
// invisible to functions, but a binding named after the entry point always was.
func isGeneratedName(name string) bool {
	switch name {
	case "main", "__meow_main", "meow", "init", "__mutant":
		return true
	}
	return strings.HasPrefix(name, "meow_") || strings.HasPrefix(name, "__")
}

// GenerateTest produces Go source code from a Program AST in test mode.
// It auto-imports the testing package and wraps test functions with Run/Report
// and the output-comparing functions (catwalk_, example_) with Catwalk.
func (g *Generator) GenerateTest(prog *ast.Program) (string, error) {
	if err := g.checkGoImportShadowing(prog); err != nil {
		return "", err
	}
	if err := g.resolveGoMembers(prog); err != nil {
		return "", err
	}
	prefixes := g.prefixes()
	g.collectKittyDefs(prog)
	g.collectContracted(prog)
	for _, stmt := range prog.Stmts {
		switch stmt.(type) {
		case *ast.KittyStmt, *ast.BreedStmt, *ast.CollarStmt:
			continue
		}
		if fn, ok := stmt.(*ast.FuncStmt); ok {
			if err := g.refuseRetiredPrefix(fn.Name); err != nil {
				return "", err
			}
			if dialect.HasPrefix(fn.Name, prefixes.Prop) {
				if err := g.addPropFunc(fn); err != nil {
					return "", err
				}
				continue
			}
			g.funcs = append(g.funcs, g.genFuncDecl(fn))
			g.addContractProp(fn)
			if dialect.HasPrefix(fn.Name, prefixes.Test) {
				if len(fn.Params) != 0 {
					return "", fmt.Errorf("test function %s must not take parameters", fn.Name)
				}
				g.testFuncs = append(g.testFuncs, fn.Name)
			} else if dialect.HasPrefix(fn.Name, prefixes.Output) {
				kind := strings.TrimSuffix(prefixes.Output, "_")
				if len(fn.Params) != 0 {
					return "", fmt.Errorf("%s function %s must not take parameters", kind, fn.Name)
				}
				if g.catwalkOutput != nil {
					if _, ok := g.catwalkOutput[fn.Name]; !ok {
						return "", fmt.Errorf("%s function %s has no %s Output: block", kind, fn.Name, g.lineComment())
					}
				}
				g.catwalkFuncs = append(g.catwalkFuncs, fn.Name)
			}
		} else {
			code, err := g.genTopLevelStmt(stmt)
			if err != nil {
				return "", err
			}
			if code != "" {
				g.topLevel = append(g.topLevel, code)
			}
		}
	}
	g.ensureImport("testing")
	return g.emitTest(), nil
}

// refuseRetiredPrefix stops a test function written with a prefix its dialect
// retired. There is no migration period, and the function would otherwise be
// an ordinary one that no test run ever calls, so it is an error that says
// what to rename it to.
func (g *Generator) refuseRetiredPrefix(name string) error {
	if g.dialect == nil {
		return nil
	}
	if renamed, ok := g.dialect.RenamedPrefix(name); ok {
		return fmt.Errorf("Hiss! %s is not run as a test: rename it to %s, nya~", name, renamed)
	}
	return nil
}

func (g *Generator) emitTest() string {
	var b strings.Builder
	b.WriteString("// Code generated by meow compiler. DO NOT EDIT.\n")
	b.WriteString("package main\n\n")
	b.WriteString("import meow \"github.com/135yshr/meow/runtime/meowrt\"\n")
	needsOS := g.coverEnabled || len(g.mutations) > 0
	if needsOS {
		b.WriteString("import \"os\"\n")
	}
	if len(g.mutations) > 0 {
		b.WriteString("import \"strconv\"\n")
	}
	if g.coverEnabled {
		b.WriteString("import meow_coverage \"github.com/135yshr/meow/runtime/coverage\"\n")
	}
	for _, name := range g.usedImports(g.testWrapperImports()...) {
		fmt.Fprintf(&b, "import meow_%s \"%s\"\n", name, g.imports[name])
	}
	g.writeGoImports(&b)
	b.WriteString("\n")

	if len(g.mutations) > 0 {
		b.WriteString("var __mutant int = -1\n\n")
	}

	needsInit := g.coverEnabled || len(g.mutations) > 0
	if needsInit {
		b.WriteString("func init() {\n")
		if len(g.mutations) > 0 {
			b.WriteString("\tif s := os.Getenv(\"MEOW_MUTANT\"); s != \"\" {\n")
			b.WriteString("\t\tif v, err := strconv.Atoi(s); err == nil {\n")
			b.WriteString("\t\t\t__mutant = v\n")
			b.WriteString("\t\t}\n")
			b.WriteString("\t}\n")
		}
		if g.coverEnabled {
			for i, cb := range g.coverBlocks {
				fmt.Fprintf(&b, "\tmeow_coverage.Register(%q, %d, %d, %d, %d, %d) // block %d\n",
					cb.file, cb.startLine, cb.startCol, cb.endLine, cb.endCol, cb.numStmt, i)
			}
		}
		b.WriteString("}\n\n")
	}

	b.WriteString(g.genGlobalDecls())

	for _, fn := range g.funcs {
		b.WriteString(fn)
		b.WriteString("\n\n")
	}

	// Test-mode main wraps top-level work before running the test functions.
	// RunMain turns a failed assertion, a top-level Err and internal panics
	// into clean stderr messages.
	b.WriteString("func main() {\n")
	if len(g.topLevel) > 0 {
		b.WriteString("\tmeow.RunMain(func() meow.Value {\n")
		for _, line := range g.topLevel {
			b.WriteString("\t\t")
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("\t\treturn meow.NewUnit()\n")
		b.WriteString("\t})\n")
	}
	for _, name := range g.testFuncs {
		fmt.Fprintf(&b, "\tmeow_testing.Run(meow.NewString(%q), meow.NewFunc(%q, func(args ...meow.Value) meow.Value {\n", name, name)
		fmt.Fprintf(&b, "\t\treturn %s()\n", name)
		fmt.Fprintf(&b, "\t}))\n")
	}
	for _, pf := range g.propFuncs {
		b.WriteString(g.emitPropCall(pf))
	}
	for _, cp := range g.contractProps {
		b.WriteString(g.emitContractCall(cp))
	}
	for _, name := range g.catwalkFuncs {
		expected := ""
		if g.catwalkOutput != nil {
			expected = g.catwalkOutput[name]
		}
		fmt.Fprintf(&b, "\tmeow_testing.Catwalk(meow.NewString(%q), meow.NewFunc(%q, func(args ...meow.Value) meow.Value {\n", name, name)
		fmt.Fprintf(&b, "\t\treturn %s()\n", name)
		fmt.Fprintf(&b, "\t}), meow.NewString(%q))\n", expected)
	}
	if g.coverEnabled {
		b.WriteString("\tmeow_coverage.Report(os.Stdout)\n")
		b.WriteString("\tif p := os.Getenv(\"MEOW_COVERPROFILE\"); p != \"\" {\n")
		b.WriteString("\t\tmeow_coverage.WriteProfile(p)\n")
		b.WriteString("\t}\n")
	}
	b.WriteString("\tmeow_testing.Report()\n")
	b.WriteString("}\n")
	return b.String()
}

// ensureImport records that the generator itself needs one of Meow's own
// packages, because it is about to emit a selector into it — `meow_testing` for
// an assertion, and nothing else so far.
//
// That is why the package is marked used here rather than where the selector is
// written. A `nab` import is the opposite case: the program asks for the
// package and may never call into it, so usedImports keeps it out of the import
// block until markPackageUsed says a selector was emitted. Registering without
// marking is what left `judge` compiling to `meow_testing.Judge(...)` in a file
// that imported nothing — raw Go, `undefined: meow_testing`, under `meow run`
// while `meow test` worked (#151). Only the test wrapper named the package as
// used, and it did so by hand.
func (g *Generator) ensureImport(name string) {
	if g.imports == nil {
		g.imports = make(map[string]string)
	}
	if _, ok := g.imports[name]; !ok {
		if path, ok := stdPackages[name]; ok {
			g.imports[name] = path
		}
	}
	g.markPackageUsed(name)
}

func (g *Generator) needsMeowImport() bool {
	if len(g.topLevel) > 0 {
		return true
	}
	for _, fn := range g.funcs {
		if strings.Contains(fn, "meow.") {
			return true
		}
	}
	return false
}

// usedImports names the `nab` packages the generated code actually calls, in a
// stable order.
//
// Go rejects an import nothing uses, so `nab "env"` left over from an edit
// failed the build with a Go error naming a generated alias — the abstraction
// leaking again, over something Meow itself has no objection to. Importing only
// what is called keeps that a non-event.
// testWrapperImports names what the test wrapper always calls.
func (g *Generator) testWrapperImports() []string {
	names := []string{"testing"}
	if g.coverEnabled {
		names = append(names, "coverage")
	}
	return names
}

// alsoUsed names packages the wrapper written after the imports calls, which no
// scan of the generated bodies would find.
func (g *Generator) usedImports(alsoUsed ...string) []string {
	if len(g.imports) == 0 {
		return nil
	}
	keep := make(map[string]bool, len(alsoUsed))
	for _, name := range alsoUsed {
		keep[name] = true
	}
	names := make([]string, 0, len(g.imports))
	for name := range g.imports {
		if keep[name] || g.usedPackages[name] {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// markPackageUsed records that a selector into a `nab` package was emitted.
func (g *Generator) markPackageUsed(name string) {
	if g.usedPackages == nil {
		g.usedPackages = make(map[string]bool)
	}
	g.usedPackages[name] = true
}

// genGlobalDecls declares the program's top-level bindings at package scope.
// They are assigned, in source order, where they were written; this only puts
// the names somewhere a function body can see them.
func (g *Generator) genGlobalDecls() string {
	if len(g.globalVars) == 0 {
		return ""
	}
	var b strings.Builder
	for _, name := range g.globalVars {
		// Reaching one from a function that runs before the binding does is a
		// real mistake, and a bare declaration would make it a nil dereference
		// with nothing to read. Starting it as the same placeholder the playground
		// interpreter answers keeps the two backends saying the same thing.
		//
		// It says the binding is not there yet rather than that the name is
		// undefined: the name is defined, further down, and a real undefined
		// name never gets this far — the checker refuses it (#161).
		fmt.Fprintf(&b,
			"var %s meow.Value = meow.NewUnbound(\"Hiss! %s is used before it is bound, nya~\")\n",
			goIdent(name), name)
	}
	b.WriteString("\n")
	return b.String()
}

func (g *Generator) emit() string {
	var b strings.Builder
	b.WriteString("// Code generated by meow compiler. DO NOT EDIT.\n")
	b.WriteString("package main\n\n")
	if g.needsMeowImport() {
		b.WriteString("import meow \"github.com/135yshr/meow/runtime/meowrt\"\n")
	}
	if len(g.mutations) > 0 {
		b.WriteString("import \"os\"\n")
		b.WriteString("import \"strconv\"\n")
	}
	for _, name := range g.usedImports() {
		fmt.Fprintf(&b, "import meow_%s \"%s\"\n", name, g.imports[name])
	}
	g.writeGoImports(&b)
	b.WriteString("\n")

	if len(g.mutations) > 0 {
		b.WriteString("var __mutant int = -1\n\n")
		b.WriteString("func init() {\n")
		b.WriteString("\tif s := os.Getenv(\"MEOW_MUTANT\"); s != \"\" {\n")
		b.WriteString("\t\tif v, err := strconv.Atoi(s); err == nil {\n")
		b.WriteString("\t\t\t__mutant = v\n")
		b.WriteString("\t\t}\n")
		b.WriteString("\t}\n")
		b.WriteString("}\n\n")
	}

	b.WriteString(g.genGlobalDecls())

	for _, fn := range g.funcs {
		b.WriteString(fn)
		b.WriteString("\n\n")
	}

	// Wrap top-level statements in an inner function so that RunMain can run
	// them and turn whatever ends the program early (a failed assertion, a
	// top-level Err, a panic) into a message on stderr and an exit status.
	if len(g.topLevel) > 0 && g.needsMeowImport() {
		b.WriteString("func __meow_main() meow.Value {\n")
		for _, line := range g.topLevel {
			b.WriteString("\t")
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("\treturn meow.NewUnit()\n")
		b.WriteString("}\n\n")
		b.WriteString("func main() {\n")
		// RunMain handles the internal As* panics and a top-level Err
		// (from typed paths), producing a clean stderr message + exit 1.
		b.WriteString("\tmeow.RunMain(__meow_main)\n")
		b.WriteString("}\n")
	} else {
		b.WriteString("func main() {\n")
		for _, line := range g.topLevel {
			b.WriteString("\t")
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("}\n")
	}
	return b.String()
}

func (g *Generator) genFuncDecl(fn *ast.FuncStmt) string {
	if hasContract(fn) {
		return g.genContractedFunc(fn)
	}
	return g.genPlainFuncDecl(fn)
}

// genPlainFuncDecl emits a function's own body, without its contract.
func (g *Generator) genPlainFuncDecl(fn *ast.FuncStmt) string {
	if g.isFullyTypedFunc(fn) {
		return g.genTypedFuncDecl(fn)
	}
	var b strings.Builder
	params := make([]string, len(fn.Params))
	names := make([]string, len(fn.Params))
	for i, p := range fn.Params {
		params[i] = goIdent(p.Name) + " meow.Value"
		names[i] = p.Name
	}
	defer g.enterBoxedScope(names...)()
	defer g.enterNestedScope()()
	loops := g.hasTailCalls(fn)
	if loops {
		for i, p := range fn.Params {
			params[i] = tailParam(p.Name) + " meow.Value"
		}
	}
	fmt.Fprintf(&b, "func %s(%s) meow.Value {\n", goIdent(fn.Name), strings.Join(params, ", "))
	b.WriteString(g.callerPrologue())
	var body strings.Builder
	body.WriteString(g.hoistNestedFuncs(fn.Body))
	defer g.enterTailFn(fn, loops)()
	for _, stmt := range fn.Body {
		body.WriteString("\t")
		body.WriteString(g.genStmt(stmt))
		body.WriteString("\n")
	}
	if !g.blockAlwaysReturns(fn.Body) {
		body.WriteString("\treturn meow.NewUnit()\n")
	}
	if loops {
		b.WriteString(g.genTailLoop(fn, body.String()))
	} else {
		b.WriteString(body.String())
	}
	b.WriteString("}")
	return b.String()
}

// hasTailCalls reports whether fn calls itself in tail position anywhere in
// its body, which the checker has recorded statement by statement.
func (g *Generator) hasTailCalls(fn *ast.FuncStmt) bool {
	if g.typeInfo == nil || len(g.typeInfo.TailCalls) == 0 {
		return false
	}
	found := false
	var visit func([]ast.Stmt)
	visit = func(stmts []ast.Stmt) {
		for _, stmt := range stmts {
			switch s := stmt.(type) {
			case *ast.ReturnStmt:
				found = found || g.typeInfo.TailCalls[s]
				if m := g.tailMatchOf(s); m != nil {
					for _, arm := range m.Arms {
						visit(arm.Tail)
					}
				}
			case *ast.IfStmt:
				visit(s.Body)
				visit(s.ElseBody)
			}
		}
	}
	visit(fn.Body)
	return found
}

// enterTailFn records fn as the function whose tail calls are being turned
// into jumps, for as long as its own body is generated.
func (g *Generator) enterTailFn(fn *ast.FuncStmt, loops bool) func() {
	prev := g.tailFn
	g.tailFn = nil
	if loops {
		g.tailFn = fn
	}
	return func() { g.tailFn = prev }
}

// tailParam names the Go parameter that carries an argument into a function
// whose body is a tail loop. The Meow name is bound afresh from it on every
// turn, so a lambda made on one turn keeps the value it saw rather than the
// one the next turn assigns.
func tailParam(name string) string { return "__tail_" + goIdent(name) }

// genTailLoop wraps a function body that calls itself in tail position in a
// loop. A tail call assigns the new arguments and starts the next turn, which
// is the call with nothing left to return to: the stack stays where it is
// however deep the recursion goes.
//
// The label names this loop, so that a tail call reaches it from wherever in
// the body it is written, however Go constructs nest around it.
func (g *Generator) genTailLoop(fn *ast.FuncStmt, body string) string {
	var b strings.Builder
	b.WriteString("__meow_tail:\n\tfor {\n")
	for _, p := range fn.Params {
		fmt.Fprintf(&b, "\t%s := %s\n\t_ = %s\n", goIdent(p.Name), tailParam(p.Name), goIdent(p.Name))
	}
	b.WriteString(body)
	b.WriteString("\t}\n")
	return b.String()
}

// isTailCall reports whether a return statement is a tail call of the function
// being generated as a loop.
func (g *Generator) isTailCall(s *ast.ReturnStmt) bool {
	return g.tailFn != nil && g.typeInfo != nil && g.typeInfo.TailCalls[s]
}

// genTailCall turns `f(a, b)`, a call f's body ends in, into the next turn of
// f's loop: every argument is worked out first, against the current turn's
// values, and only then assigned, as a call would bind them.
func (g *Generator) genTailCall(s *ast.ReturnStmt, genArg func(ast.Expr) string) string {
	call := s.Value.(*ast.CallExpr)
	targets := make([]string, len(call.Args))
	values := make([]string, len(call.Args))
	for i, a := range call.Args {
		targets[i] = tailParam(g.tailFn.Params[i].Name)
		values[i] = genArg(a)
	}
	if len(targets) == 0 {
		// A function of no arguments has nothing to rebind.
		return "continue __meow_tail"
	}
	return fmt.Sprintf("%s = %s\ncontinue __meow_tail", strings.Join(targets, ", "), strings.Join(values, ", "))
}

func (g *Generator) isFullyTypedFunc(fn *ast.FuncStmt) bool {
	if g.typeInfo == nil {
		return false
	}
	ft, ok := g.typeInfo.FuncTypes[fn.Name]
	if !ok {
		return false
	}
	return isFullyTypedFuncType(ft)
}

func (g *Generator) genTypedFuncDecl(fn *ast.FuncStmt) string {
	ft := g.typeInfo.FuncTypes[fn.Name]
	prevReturnType := g.currentReturnType
	g.currentReturnType = ft.Return
	defer func() { g.currentReturnType = prevReturnType }()
	defer g.enterNativeScope()()
	defer g.enterNestedScope()()
	var b strings.Builder
	loops := g.hasTailCalls(fn)
	params := make([]string, len(fn.Params))
	for i, p := range fn.Params {
		name := goIdent(p.Name)
		if loops {
			name = tailParam(p.Name)
		}
		params[i] = name + " " + goTypeString(ft.Params[i])
		g.bindNativeVar(p.Name, ft.Params[i])
	}
	fmt.Fprintf(&b, "func %s(%s) %s {\n", goIdent(fn.Name), strings.Join(params, ", "), goTypeString(ft.Return))
	b.WriteString(g.callerPrologue())
	var body strings.Builder
	body.WriteString(g.hoistNestedFuncs(fn.Body))
	defer g.enterTailFn(fn, loops)()
	for _, stmt := range fn.Body {
		body.WriteString("\t")
		body.WriteString(g.genTypedStmt(stmt))
		body.WriteString("\n")
	}
	if !loops {
		b.WriteString(body.String())
		b.WriteString("}")
		return b.String()
	}
	if !g.blockAlwaysReturns(fn.Body) {
		// Without the loop, Go would refuse a body that can run off its end
		// ("missing return"). Leaving the loop there keeps that refusal
		// rather than turning it into a loop that never ends.
		body.WriteString("\tbreak __meow_tail\n")
	}
	b.WriteString(g.genTailLoop(fn, body.String()))
	b.WriteString("}")
	return b.String()
}

func goTypeString(t types.Type) string {
	switch t := t.(type) {
	case types.IntType:
		return "int64"
	case types.UIntType:
		return "uint64"
	case types.FloatType:
		return "float64"
	case types.StringType:
		return "string"
	case types.BoolType:
		return "bool"
	case types.AliasType:
		return goTypeString(t.Underlying)
	default:
		return "meow.Value"
	}
}

func (g *Generator) genTypedStmt(stmt ast.Stmt) string {
	switch stmt.(type) {
	case *ast.VarStmt, *ast.ReturnStmt, *ast.ExprStmt, *ast.IfStmt:
		// Anything else goes through genStmt, which records its own coverage.
		return g.coverHit(stmt) + g.located(stmt, g.genTypedStmtInner(stmt))
	}
	return g.located(stmt, g.genTypedStmtInner(stmt))
}

func (g *Generator) genTypedStmtInner(stmt ast.Stmt) string {
	switch s := stmt.(type) {
	case *ast.VarStmt:
		return g.genTypedVarStmt(s)
	case *ast.ReturnStmt:
		return g.genTypedReturnStmt(s)
	case *ast.ExprStmt:
		return g.genTypedExprStmt(s)
	case *ast.IfStmt:
		return g.genTypedIf(s)
	default:
		return g.genStmt(stmt)
	}
}

func (g *Generator) genTypedVarStmt(s *ast.VarStmt) string {
	t := g.getExprType(s.Value)
	if s.Name == "_" {
		if t != nil && !types.IsAny(t) {
			return "_ = " + g.genTypedExpr(s.Value)
		}
		return g.genDiscard(s)
	}
	if t != nil && !types.IsAny(t) {
		// Generate the value before rebinding, so that `nyan x = x + 1` reads
		// the old binding.
		value := g.genTypedExpr(s.Value)
		// A Go named number is held boxed, which is what keeps its type (and its
		// methods); the typed expression is the bare number.
		if numberOf(t) != nil && !isNativeType(types.Unwrap(t)) {
			value = g.genExpr(s.Value)
		}
		code := fmt.Sprintf("var %s %s = %s\n_ = %s", goIdent(s.Name), goTypeString(t), value, goIdent(s.Name))
		g.bindNativeVar(s.Name, t)
		return code
	}
	// A boxed value may be a result. It is a value like any other: only `?`
	// passes a failure on.
	code := fmt.Sprintf("var %s meow.Value = %s\n_ = %s", goIdent(s.Name), g.genExpr(s.Value), goIdent(s.Name))
	code += g.readSpilled(s)
	g.bindNativeVar(s.Name, nil)
	return code
}

// readSpilled is the line that makes a name copied into another be read
// where it is copied. A boxed copy of a name not bound yet carries the
// placeholder along unread, and the mistake goes unreported if the copy is
// never used, or if a ? returns first: the desugaring of ? copies the operands
// written before one into names of their own, so that they are read in order.
// The playground reads the name at the copy, so this keeps the backends alike
// (#288). Reading its type is a defect on the placeholder and nothing on
// anything else.
func (g *Generator) readSpilled(s *ast.VarStmt) string {
	if _, ok := s.Value.(*ast.Ident); !ok {
		return ""
	}
	return fmt.Sprintf("\n_ = (%s).Type()", g.genExpr(s.Value))
}

// genDiscard is `_ = value`: the value is worked out and bound to nothing, so
// it may be written again and again in one scope. A bare name is read, so
// that discarding one not bound yet is reported as using it would be.
func (g *Generator) genDiscard(s *ast.VarStmt) string {
	if _, ok := s.Value.(*ast.Ident); ok {
		return fmt.Sprintf("_ = (%s).Type()", g.genExpr(s.Value))
	}
	return "_ = " + g.genExpr(s.Value)
}

func (g *Generator) genTypedReturnStmt(s *ast.ReturnStmt) string {
	if g.isTailCall(s) {
		return g.genTailCall(s, g.genTypedExpr)
	}
	if m := g.tailMatchOf(s); m != nil {
		return g.genTailMatch(m, true)
	}
	if s.Value == nil {
		return "meow.Here(__caller)\nreturn"
	}
	t := g.getExprType(s.Value)
	if t != nil && !types.IsAny(t) {
		return fmt.Sprintf("return meow.Returning(__caller, %s)", g.genTypedExpr(s.Value))
	}
	// Expression is AnyType (e.g. match expression) but function has a concrete return type.
	// Generate the expression with typed boxing, then unbox the meow.Value result.
	exprCode := g.genTypedExpr(s.Value)
	if g.currentReturnType != nil && !types.IsAny(g.currentReturnType) {
		return fmt.Sprintf("return meow.Returning(__caller, %s)", unboxToNative(exprCode, g.currentReturnType))
	}
	return fmt.Sprintf("return meow.Returning(__caller, %s)", exprCode)
}

func (g *Generator) genTypedExprStmt(s *ast.ExprStmt) string {
	if call, ok := s.Expr.(*ast.CallExpr); ok {
		code := g.genTypedCall(call)
		if t := g.getExprType(call); t == nil || !isNativeType(t) {
			return "_ = " + code
		}
		return code
	}
	// A statement that is not a call has a value too, and discards it; Go
	// would refuse an expression that is not a call as unused.
	return "_ = " + g.genExpr(s.Expr)
}

func (g *Generator) genTypedIf(s *ast.IfStmt) string {
	var b strings.Builder
	condType := g.getExprType(s.Condition)
	if condType != nil && !types.IsAny(condType) {
		fmt.Fprintf(&b, "if %s {\n", g.genTypedExpr(s.Condition))
	} else {
		fmt.Fprintf(&b, "if %s {\n", g.condition(s.Condition))
	}
	b.WriteString(g.genBlockStmts(s.Body, g.genTypedStmt))
	if len(s.ElseBody) > 0 {
		b.WriteString("} else {\n")
		b.WriteString(g.genBlockStmts(s.ElseBody, g.genTypedStmt))
	}
	b.WriteString("}")
	return b.String()
}

func (g *Generator) getExprType(expr ast.Expr) types.Type {
	if g.typeInfo == nil {
		return nil
	}
	return g.typeInfo.ExprTypes[expr]
}

func (g *Generator) genTypedExpr(expr ast.Expr) string {
	if _, ok := expr.(*ast.ResultExpr); ok {
		if _, native := g.nativeVars[resultVar]; native {
			return resultVar
		}
	}
	t := g.getExprType(expr)
	// An expression a mutant replaces is made as a meow.Value, whose branches
	// choose by the running mutant; what the typed code wants is unboxed from
	// it. Without this no mutant would be switched on in a typed function.
	if entries, ok := g.mutations[expr]; ok && len(entries) > 0 {
		code := g.genExpr(expr)
		if t != nil && !types.IsAny(t) && isNativeType(t) {
			return unboxToNative(code, t)
		}
		return code
	}
	// Handle match expressions specially: they always produce meow.Value
	// but may contain typed variables that need boxing.
	if _, isMatch := expr.(*ast.MatchExpr); isMatch {
		matchCode := g.genTypedMatch(expr.(*ast.MatchExpr))
		if t != nil && isNativeType(t) {
			return unboxToNative(matchCode, t)
		}
		return matchCode
	}
	if t == nil || types.IsAny(t) {
		return g.genExprBoxed(expr)
	}
	if e, ok := expr.(*ast.IfStmt); ok && len(e.ElseBody) > 0 && isNativeType(t) && g.branchesNative(e, t) {
		return g.genTypedIfValue(e)
	}
	switch e := expr.(type) {
	case *ast.IntLit:
		return fmt.Sprintf("int64(%d)", e.Value)
	case *ast.UIntLit:
		return fmt.Sprintf("uint64(%d)", e.Value)
	case *ast.FloatLit:
		return fmt.Sprintf("float64(%g)", e.Value)
	case *ast.StringLit:
		return fmt.Sprintf("%q", e.Value)
	case *ast.BoolLit:
		if e.Value {
			return "true"
		}
		return "false"
	case *ast.Ident:
		// A variant named rather than called is a value built where it is
		// written, never a Go variable.
		if g.isVariantRef(e) {
			return g.genIdent(e)
		}
		// Wanted as a native Go value, but stored boxed — unwrap it.
		if g.heldAsValue(e.Name) && isNativeType(t) {
			return unboxToNative(goIdent(e.Name), t)
		}
		return goIdent(e.Name)
	case *ast.UnaryExpr:
		return g.genTypedUnary(e)
	case *ast.BinaryExpr:
		if e.Op == token.COMPOSE_R || e.Op == token.COMPOSE_L {
			// A composed function is a meow.Func, as a lambda is.
			return g.genExprBoxed(e)
		}
		return g.genTypedBinary(e)
	case *ast.CallExpr:
		return g.genTypedCall(e)
	default:
		// Everything else is generated boxed — a member read, a subscript, a
		// pipe. Where the checker knows the result is a native type,
		// the caller wants that type and Go will take nothing else, so it is
		// unboxed here, as a match expression is above.
		//
		// Handing the boxed value back was what made `bring c.name` off a local
		// kitty, `bring xs[0]` off a local list, and `bring 3 |=| double` fail at `go build` inside any fully typed function —
		// valid Meow answered with "cannot use meow.GetMember(...) as string".
		// #153 let a member and a call follow any operand, which made
		// `make().name` one more way to reach it.
		//
		// A Go named type that is read as a number (time.Duration as an int)
		// is that number here too: the bridge handed it over boxed.
		boxed := g.genExprBoxed(expr)
		if n := numberOf(t); n != nil {
			return unboxToNative(boxed, n)
		}
		return boxed
	}
}

// goNumberResult is the native type a binary expression is read as when its
// result is a Go named number: an arithmetic operator on one. It is nil for
// anything else, a comparison included, which is a bool.
func (g *Generator) goNumberResult(e *ast.BinaryExpr) types.Type {
	switch e.Op {
	case token.PLUS, token.MINUS, token.STAR, token.SLASH, token.PERCENT:
	default:
		return nil
	}
	t := g.getExprType(e)
	if t == nil {
		return nil
	}
	if gt, ok := types.Unwrap(t).(types.GoType); !ok || gt.Repr == nil {
		return nil
	}
	return numberOf(t)
}

// numberOf is t when it is a native type, the native type a Go named type is
// read as, and nil for anything else.
func numberOf(t types.Type) types.Type {
	if g, ok := types.Unwrap(t).(types.GoType); ok && g.Repr != nil {
		t = types.Peel(g.Repr)
	}
	if isNativeType(t) {
		return t
	}
	return nil
}

// genExprBoxed generates an expression in untyped (meow.Value) mode. Native Go
// variables referenced anywhere within it are boxed by genIdent, which knows
// which identifiers are actually held natively — the inferred type alone does
// not say that, since a typed function can hold an int-typed local in a
// meow.Value.
func (g *Generator) genExprBoxed(expr ast.Expr) string {
	return g.genExpr(expr)
}

// boxNative wraps a native Go value in its meow.Value constructor.
func (g *Generator) boxNative(name string, t types.Type) string {
	switch types.Unwrap(t).(type) {
	case types.IntType:
		return fmt.Sprintf("meow.NewInt(%s)", name)
	case types.UIntType:
		return fmt.Sprintf("meow.NewUInt(%s)", name)
	case types.FloatType:
		return fmt.Sprintf("meow.NewFloat(%s)", name)
	case types.StringType:
		return fmt.Sprintf("meow.NewString(%s)", name)
	case types.BoolType:
		return fmt.Sprintf("meow.NewBool(%s)", name)
	default:
		return name
	}
}

// genTypedMatch generates a match expression where the subject may be a native type.
// It boxes the subject to meow.Value and returns the match result as meow.Value.
func (g *Generator) genTypedMatch(e *ast.MatchExpr) string {
	if e.Try != nil && e.Try.Exit {
		return g.genTry(e, g.boxValue(e.Subject))
	}
	if takesApart(e) {
		return g.genStructuredMatch(e, g.boxValue(e.Subject), g.boxValue)
	}
	var b strings.Builder
	subject := g.boxValue(e.Subject)
	fmt.Fprintf(&b, "func() meow.Value {\n\t__subject := %s\n\t_ = __subject\n", subject)
	hasCondArm := false
	for i, arm := range e.Arms {
		if _, ok := arm.Pattern.(*ast.WildcardPattern); ok {
			if hasCondArm {
				b.WriteString("\t} else {\n")
				fmt.Fprintf(&b, "\t\treturn %s\n", g.boxValue(arm.Body))
				b.WriteString("\t}\n")
			} else {
				fmt.Fprintf(&b, "\treturn %s\n", g.boxValue(arm.Body))
			}
			b.WriteString("}()")
			return b.String()
		}
		keyword := "if"
		if i > 0 {
			keyword = "} else if"
		}
		hasCondArm = true
		fmt.Fprintf(&b, "\t%s %s {\n", keyword, g.genPatternCond("__subject", arm.Pattern))
		fmt.Fprintf(&b, "\t\treturn %s\n", g.boxValue(arm.Body))
	}
	if hasCondArm {
		b.WriteString("\t}\n")
	}
	b.WriteString("\treturn meow.NoArm()\n}()")
	return b.String()
}

func (g *Generator) genTypedUnary(e *ast.UnaryExpr) string {
	switch e.Op {
	case token.MINUS:
		if t, ok := g.operandKind(e.Right); ok {
			if _, isInt := t.(types.IntType); isInt {
				// A literal is negated where it is written: `-9223372036854775807`
				// is a constant, not a call that can fail.
				if lit, ok := e.Right.(*ast.IntLit); ok {
					return fmt.Sprintf("int64(-%d)", lit.Value)
				}
				return fmt.Sprintf("meow.NegInt(%s)", g.genTypedExpr(e.Right))
			}
		}
		return fmt.Sprintf("(-%s)", g.genTypedExpr(e.Right))
	case token.NOT:
		if _, ok := g.getExprType(e.Right).(types.BoolType); ok {
			return fmt.Sprintf("(!%s)", g.genTypedExpr(e.Right))
		}
		return fmt.Sprintf("(!meow.Cond(%s))", g.boxValue(e.Right))
	}
	return g.genUnary(e)
}

// nilOperand reports whether an operand is catnap — the literal, or a value
// the checker typed as nil.
func (g *Generator) nilOperand(e ast.Expr) bool {
	if _, ok := e.(*ast.UnitLit); ok {
		return true
	}
	t := g.getExprType(e)
	if t == nil {
		return false
	}
	_, ok := types.Unwrap(t).(types.UnitType)
	return ok
}

// operandKind reports an operand's type with aliases resolved, and whether it
// is one the typed path can name a Go type for.
func (g *Generator) operandKind(expr ast.Expr) (types.Type, bool) {
	t := g.getExprType(expr)
	if t != nil {
		t = types.Unwrap(t)
	}
	return t, t != nil && !types.IsAny(t) && isNativeType(t)
}

// genTypedOperands generates both sides of a binary expression as native Go
// values.
//
// A `nab` package call reports `any`, having no declared type, so asking the
// typed generator for it yields a meow.Value — and `clock.nanos() > deadline`
// reached Go as `meow.Value > int64`, which does not build. Where one side is
// native the other is read as that same type; where neither is, the operator is
// applied boxed and the result unboxed once.
func (g *Generator) genTypedOperands(e *ast.BinaryExpr) (left, right string, native bool) {
	// `&&` and `||` take bools. An operand the checker could not type as one
	// (a value from a basket, say) is left to the boxed operator, which refuses
	// at run time whatever is not a bool.
	if e.Op == token.AND || e.Op == token.OR {
		for _, operand := range []ast.Expr{e.Left, e.Right} {
			if t, ok := g.operandKind(operand); !ok {
				return "", "", false
			} else if _, isBool := t.(types.BoolType); !isBool {
				return "", "", false
			}
		}
	}
	lt, lok := g.operandKind(e.Left)
	rt, rok := g.operandKind(e.Right)
	switch {
	case lok && rok:
		return g.genTypedExpr(e.Left), g.genTypedExpr(e.Right), true
	case lok && !rok:
		return g.genTypedExpr(e.Left), unboxToNative(g.genExpr(e.Right), lt), true
	case rok && !lok:
		return unboxToNative(g.genExpr(e.Left), rt), g.genTypedExpr(e.Right), true
	default:
		return "", "", false
	}
}

func (g *Generator) genTypedBinary(e *ast.BinaryExpr) string {
	// catnap never compares natively. NewUnit allocates, so Go's == would weigh
	// two pointers and always answer false; and reading catnap as the other
	// side's Go type would demand a string of it. Either side being catnap goes
	// to the runtime, which knows catnap equals only itself.
	if e.Op == token.EQ || e.Op == token.NEQ {
		if g.nilOperand(e.Left) || g.nilOperand(e.Right) {
			fn := "Equal"
			if e.Op == token.NEQ {
				fn = "NotEqual"
			}
			return fmt.Sprintf("meow.%s(%s, %s).(*meow.Bool).Val", fn, g.boxValue(e.Left), g.boxValue(e.Right))
		}
	}
	// A Go named number (time.Duration) stays that type through arithmetic, and
	// only a meow.Value can say so: native int64 arithmetic would drop the type
	// and with it the type's methods (#324). The boxed operator carries it, and
	// the result is read as the number it is for whatever native context it
	// feeds. A binding of it is boxed again by genTypedVarStmt.
	if n := g.goNumberResult(e); n != nil {
		return unboxToNative(g.genBinary(e), n)
	}
	// An int does not wrap around and does not divide by zero: its arithmetic
	// goes through the runtime's checked helpers, which end the program with
	// a defect where Go would wrap, or panic with a bare runtime error.
	if fn, ok := checkedIntOp(e.Op); ok {
		if t, ok := g.operandKind(e); ok {
			_, isInt := t.(types.IntType)
			_, isUInt := t.(types.UIntType)
			if isInt || isUInt {
				if left, right, native := g.genTypedOperands(e); native {
					if isUInt {
						fn = strings.Replace(fn, "Int", "UInt", 1)
					}
					return fmt.Sprintf("meow.%s(%s, %s)", fn, left, right)
				}
			}
		}
	}
	// Go's own / and % on floats give +Inf or NaN on a zero divisor, where
	// every boxed path says "Division by zero". Unless the divisor is a
	// nonzero literal, ask the runtime operator and unbox its answer. That is
	// decided before any operand is rendered, so nothing is generated twice
	// (a lambda operand's coverage blocks would otherwise be counted once
	// more, never run).
	var left, right string
	native := false
	if (e.Op != token.SLASH && e.Op != token.PERCENT) || nonZeroLiteral(e.Right) {
		left, right, native = g.genTypedOperands(e)
	}
	if !native {
		// Neither side names a Go type. The boxed operators still know what to
		// do, so use them and unbox once for whatever the result feeds into.
		boxed := g.genBinary(e)
		if t, ok := g.operandKind(e); ok {
			return unboxToNative(boxed, t)
		}
		return boxed
	}
	switch e.Op {
	case token.PLUS:
		return fmt.Sprintf("(%s + %s)", left, right)
	case token.MINUS:
		return fmt.Sprintf("(%s - %s)", left, right)
	case token.STAR:
		return fmt.Sprintf("(%s * %s)", left, right)
	case token.SLASH:
		return fmt.Sprintf("(%s / %s)", left, right)
	case token.PERCENT:
		return fmt.Sprintf("(%s %% %s)", left, right)
	case token.EQ:
		return fmt.Sprintf("(%s == %s)", left, right)
	case token.NEQ:
		return fmt.Sprintf("(%s != %s)", left, right)
	case token.LT:
		return fmt.Sprintf("(%s < %s)", left, right)
	case token.GT:
		return fmt.Sprintf("(%s > %s)", left, right)
	case token.LTE:
		return fmt.Sprintf("(%s <= %s)", left, right)
	case token.GTE:
		return fmt.Sprintf("(%s >= %s)", left, right)
	case token.AND:
		return fmt.Sprintf("(%s && %s)", left, right)
	case token.OR:
		return fmt.Sprintf("(%s || %s)", left, right)
	}
	return g.genBinary(e)
}

// checkedIntOp names the runtime helper that does an int operator's work.
func checkedIntOp(op token.TokenType) (string, bool) {
	switch op {
	case token.PLUS:
		return "AddInt", true
	case token.MINUS:
		return "SubInt", true
	case token.STAR:
		return "MulInt", true
	case token.SLASH:
		return "DivInt", true
	case token.PERCENT:
		return "ModInt", true
	}
	return "", false
}

// nonZeroLiteral reports whether e is a numeric literal that is not zero.
func nonZeroLiteral(e ast.Expr) bool {
	switch l := e.(type) {
	case *ast.IntLit:
		return l.Value != 0
	case *ast.UIntLit:
		return l.Value != 0
	case *ast.FloatLit:
		return l.Value != 0
	}
	return false
}

func (g *Generator) genTypedCall(e *ast.CallExpr) string {
	// A member call is boxed: unbox the result if the type is known
	if member, ok := e.Fn.(*ast.MemberExpr); ok {
		call := g.genMemberCall(e, member, e.Args)
		// A Go method's named result (time.Duration) is the number it is read as.
		if t := g.getExprType(e); t != nil && !types.IsAny(t) {
			if n := numberOf(t); n != nil {
				return unboxToNative(call, n)
			}
		}
		return call
	}

	// A call through anything but a name — a lambda written in place, a
	// subscript, another call's result — is dynamically dispatched, so its
	// result comes back boxed and a typed context has to unbox it.
	ident, isIdent := e.Fn.(*ast.Ident)
	if !isIdent {
		return g.genDispatchedCall(e)
	}

	// A name a binding has taken over is not this table's to answer either. It
	// takes the path everything else dynamically dispatched takes, unboxing
	// included: a typed context wants the type the checker knows this call
	// has, not a boxed value that Go will refuse.
	if g.takenByBinding(ident) {
		return g.genDispatchedCall(e)
	}

	// Builtin functions that need boxing
	switch ident.Name {
	case "nya":
		args := make([]string, len(e.Args))
		for i, a := range e.Args {
			args[i] = g.boxValue(a)
		}
		return fmt.Sprintf("meow.Nya(%s)", strings.Join(args, ", "))
	// A status a process cannot report is a defect, raised by Scram itself.
	case "scram":
		args := make([]string, len(e.Args))
		for i, a := range e.Args {
			args[i] = g.boxValue(a)
		}
		return fmt.Sprintf("meow.Scram(%s)", strings.Join(args, ", "))
	case "judge", "expect", "refuse", "betray":
		g.ensureImport("testing")
		fn := capitalizeFirst(ident.Name)
		args := make([]string, len(e.Args))
		for i, a := range e.Args {
			args[i] = g.boxValue(a)
		}
		return fmt.Sprintf("meow_testing.%s(%s)", fn, strings.Join(args, ", "))
	case "voice", "fluff", "chew_int", "chew_float", "clip", "sheathe", "unsheathe", "len",
		"head", "tail", "append", "sift", "lick", "picky", "curl", "pace", "prowl", "knead", "stalk", "snag", "settle",
		"whiff", "track", "shred", "tangle", "nibble",
		"upper", "lower", "trim", "replace", "pad", "sort", "reverse", "scent":
		// Known return types for builtins that produce typed results
		builtinRetTypes := map[string]types.Type{
			"voice":   types.StringType{},
			"fluff":   types.FloatType{},
			"clip":    types.IntType{},
			"len":     types.IntType{},
			"whiff":   types.BoolType{},
			"track":   types.IntType{},
			"tangle":  types.StringType{},
			"nibble":  types.StringType{},
			"upper":   types.StringType{},
			"lower":   types.StringType{},
			"trim":    types.StringType{},
			"replace": types.StringType{},
			"pad":     types.StringType{},
		}
		args := make([]string, len(e.Args))
		for i, a := range e.Args {
			args[i] = g.boxValue(a)
		}
		b, _ := builtins.Lookup(ident.Name)
		call := fmt.Sprintf("%s(%s)", b.Go, strings.Join(args, ", "))
		// If the builtin has a known return type and we're in a typed context, unbox
		if retType, ok := builtinRetTypes[ident.Name]; ok {
			return unboxToNative(call, retType)
		}
		// head, curl and the like give back what the list holds or what the
		// function folds to: the checker knows it from the arguments, and the
		// typed code around wants it as a native value.
		if t := g.getExprType(e); t != nil && isNativeType(t) {
			return unboxToNative(call, t)
		}
		return call
	}

	// Collar constructors
	if _, ok := g.collarDefs[ident.Name]; ok {
		args := make([]string, len(e.Args))
		for i, a := range e.Args {
			args[i] = g.boxValue(a)
		}
		return fmt.Sprintf("meow.NewKitty(%q, []string{\"value\"}, %s)",
			ident.Name, strings.Join(args, ", "))
	}

	// Typed user-defined functions (only for fully native signatures). The name
	// has to still reach the top-level declaration here: a nested `meow` or a
	// binding holding a function shadows one of the same name, and FuncTypes
	// knows only the top-level ones.
	//
	// A shadowed name has not been seen to reach this far — holding a function
	// value pushes the whole body onto the boxed path, which resolves it — but
	// asking here keeps the answer the same wherever a call is written.
	if ft, ok := g.namedFunc(ident); ok {
		if len(e.Args) < len(ft.Params) {
			return g.genPartialCall(ident.Name, ft, e.Args)
		}
		if isFullyTypedFuncType(ft) {
			args := make([]string, len(e.Args))
			for i, a := range e.Args {
				args[i] = g.genTypedExpr(a)
			}
			goType := ""
			if n := len(args); n > 0 && n <= len(ft.Params) {
				goType = goTypeString(ft.Params[n-1])
			}
			return g.siteCall(ident, args, goType)
		}
	}

	return g.genDispatchedCall(e)
}

// genDispatchedCall emits a call that goes through meow.Call and answers with
// a boxed value: a nested `meow`, a lambda, a partial application, or a name a
// binding has taken from a builtin. Where the checker knows what type that
// value has, a typed context wants it unboxed — the same thing the builtin
// table in genTypedCall does.
func (g *Generator) genDispatchedCall(e *ast.CallExpr) string {
	boxed := g.genCall(e)
	if t := g.getExprType(e); t != nil && !types.IsAny(t) {
		return unboxToNative(boxed, t)
	}
	return boxed
}

func (g *Generator) boxValue(expr ast.Expr) string {
	// The inferred type says what a value is, not how it is stored. A lambda
	// parameter is a meow.Value even where the checker knows its type, so
	// boxing on the type alone would wrap it a second time.
	if ident, ok := expr.(*ast.Ident); ok && g.heldAsValue(ident.Name) && !g.isVariantRef(ident) {
		return goIdent(ident.Name)
	}
	t := g.getExprType(expr)
	if t == nil || types.IsAny(t) {
		return g.genExpr(expr)
	}
	typed := g.genTypedExpr(expr)
	switch types.Unwrap(t).(type) {
	case types.IntType:
		return fmt.Sprintf("meow.NewInt(%s)", typed)
	case types.UIntType:
		return fmt.Sprintf("meow.NewUInt(%s)", typed)
	case types.FloatType:
		return fmt.Sprintf("meow.NewFloat(%s)", typed)
	case types.StringType:
		return fmt.Sprintf("meow.NewString(%s)", typed)
	case types.BoolType:
		return fmt.Sprintf("meow.NewBool(%s)", typed)
	default:
		return g.genExpr(expr)
	}
}

// isNativeType reports whether t maps to a native Go type (int64, float64, string, bool).
// ListType and AnyType are NOT native types; they use meow.Value.
func isNativeType(t types.Type) bool {
	switch t.(type) {
	case types.IntType, types.UIntType, types.FloatType, types.StringType, types.BoolType:
		return true
	case types.AliasType:
		return isNativeType(types.Unwrap(t))
	}
	return false
}

func isFullyTypedFuncType(ft types.FuncType) bool {
	if !isNativeType(ft.Return) {
		return false
	}
	for _, p := range ft.Params {
		if !isNativeType(p) {
			return false
		}
	}
	return true
}

func isLiteralExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.IntLit, *ast.UIntLit, *ast.FloatLit, *ast.StringLit, *ast.BoolLit:
		return true
	case *ast.UnaryExpr:
		return isLiteralExpr(e.Right)
	default:
		return false
	}
}

func unboxToNative(boxedExpr string, targetType types.Type) string {
	switch types.Unwrap(targetType).(type) {
	case types.IntType:
		return fmt.Sprintf("meow.AsInt(%s)", boxedExpr)
	case types.UIntType:
		return fmt.Sprintf("meow.AsUInt(%s)", boxedExpr)
	case types.FloatType:
		return fmt.Sprintf("meow.AsFloat(%s)", boxedExpr)
	case types.StringType:
		return fmt.Sprintf("meow.AsString(%s)", boxedExpr)
	case types.BoolType:
		return fmt.Sprintf("meow.AsBool(%s)", boxedExpr)
	default:
		return boxedExpr
	}
}

func boxNativeCall(call string, retType types.Type) string {
	switch types.Unwrap(retType).(type) {
	case types.IntType:
		return fmt.Sprintf("meow.NewInt(%s)", call)
	case types.UIntType:
		return fmt.Sprintf("meow.NewUInt(%s)", call)
	case types.FloatType:
		return fmt.Sprintf("meow.NewFloat(%s)", call)
	case types.StringType:
		return fmt.Sprintf("meow.NewString(%s)", call)
	case types.BoolType:
		return fmt.Sprintf("meow.NewBool(%s)", call)
	default:
		return call
	}
}

func (g *Generator) blockAlwaysReturns(stmts []ast.Stmt) bool {
	if len(stmts) == 0 {
		return false
	}
	switch s := stmts[len(stmts)-1].(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.IfStmt:
		return g.blockAlwaysReturns(s.Body) && g.blockAlwaysReturns(s.ElseBody)
	default:
		return false
	}
}

func (g *Generator) genStmt(stmt ast.Stmt) string {
	return g.coverHit(stmt) + g.located(stmt, g.genStmtInner(stmt))
}

// coverHit registers stmt as a coverage block and returns the statement that
// records its execution, or "" when coverage is off.
func (g *Generator) coverHit(stmt ast.Stmt) string {
	if !g.coverEnabled {
		return ""
	}
	pos := stmt.Pos()
	endLine, endCol := g.estimateEndPos(stmt)
	id := len(g.coverBlocks)
	file := pos.File
	if file == "" {
		file = g.coverFilename
	}
	g.coverBlocks = append(g.coverBlocks, coverBlock{file, pos.Line, pos.Column, endLine, endCol, 1})
	g.markPackageUsed("coverage")
	return fmt.Sprintf("meow_coverage.Hit(%d)\n", id)
}

func (g *Generator) genStmtInner(stmt ast.Stmt) string {
	switch s := stmt.(type) {
	case *ast.VarStmt:
		if s.Name == "_" {
			return g.genDiscard(s)
		}
		// Bind the value to its name.
		//
		// A top-level binding is declared at package level instead, so that
		// functions can read it; only the assignment stays here, keeping
		// the source order of the program.
		code := fmt.Sprintf("var %s meow.Value = %s\n_ = %s", goIdent(s.Name), g.genExpr(s.Value), goIdent(s.Name))
		if s == g.hoistedVar {
			code = fmt.Sprintf("%s = %s", goIdent(s.Name), g.genExpr(s.Value))
		}
		code += g.readSpilled(s)
		g.bindNativeVar(s.Name, nil)
		return code
	case *ast.DestructStmt:
		return g.genDestruct(s)
	case *ast.ReturnStmt:
		if g.isTailCall(s) {
			return g.genTailCall(s, g.genExpr)
		}
		if m := g.tailMatchOf(s); m != nil {
			return g.genTailMatch(m, false)
		}
		if s.Value != nil {
			return fmt.Sprintf("return meow.Returning(__caller, %s)", g.genExpr(s.Value))
		}
		return "return meow.Returning(__caller, meow.NewUnit())"
	case *ast.ExprStmt:
		// Evaluate the expression. The result is dropped: a Result is a value, and an unhandled one is refused by the checker.
		return "_ = " + g.genExpr(s.Expr)
	case *ast.IfStmt:
		return g.genIf(s)
	case *ast.FuncStmt:
		// A `meow` inside another. Left as an unsupported-statement comment,
		// every call to it referred to a name that was never emitted, so a whole
		// construct the playground runs would not compile at all.
		return g.genNestedFunc(s)
	default:
		return fmt.Sprintf("/* unsupported stmt: %T */", stmt)
	}
}

func (g *Generator) estimateEndPos(stmt ast.Stmt) (line, col int) {
	pos := stmt.Pos()
	switch s := stmt.(type) {
	case *ast.IfStmt:
		body := s.ElseBody
		if len(body) == 0 {
			body = s.Body
		}
		if len(body) > 0 {
			last := body[len(body)-1]
			endLine, _ := g.estimateEndPos(last)
			return endLine + 1, 1
		}
		return pos.Line + 1, 1
	default:
		return pos.Line, pos.Column + 1
	}
}

func (g *Generator) collectKittyDefs(prog *ast.Program) {
	g.kittyDefs = make(map[string]*ast.KittyStmt)
	g.collarDefs = make(map[string]*ast.CollarStmt)
	g.variantSum = make(map[string]string)
	for _, stmt := range prog.Stmts {
		if ks, ok := stmt.(*ast.KittyStmt); ok {
			if ks.IsSum() {
				// A sum kitty has no constructor of its own; each variant is one.
				for _, v := range ks.VariantStmts() {
					g.kittyDefs[v.Name] = v
					g.variantSum[v.Name] = ks.Name
				}
				continue
			}
			g.kittyDefs[ks.Name] = ks
		}
		if cs, ok := stmt.(*ast.CollarStmt); ok {
			g.collarDefs[cs.Name] = cs
		}
	}
}

func (g *Generator) genStmtOrError(stmt ast.Stmt) (string, error) {
	switch stmt.(type) {
	case *ast.KittyStmt, *ast.BreedStmt, *ast.CollarStmt:
		return "", nil
	}
	if s, ok := stmt.(*ast.FetchStmt); ok {
		if s.Go {
			return "", g.fetchGoPackage(s)
		}
		path, ok := stdPackages[s.Path]
		if !ok {
			// A name Meow has no package for may well be a Go one, which is
			// what `nab go` is for. Saying so beats saying only that this is
			// not a name, since that is the next thing to try.
			return "", fmt.Errorf(
				"Hiss! Meow has no package %q — it has %s. A Go package is reached "+
					"by its import path, as nab go \"net/url\", nya~",
				s.Path, strings.Join(knownPackages(), ", "))
		}
		if g.imports == nil {
			g.imports = make(map[string]string)
		}
		g.imports[s.Path] = path
		if s.Alias != "" {
			if g.aliasToPackage == nil {
				g.aliasToPackage = make(map[string]string)
			}
			if g.packageToAlias == nil {
				g.packageToAlias = make(map[string]string)
			}
			g.aliasToPackage[s.Alias] = s.Path
			g.packageToAlias[s.Path] = s.Alias
		}
		return "", nil
	}
	return g.genStmt(stmt), nil
}

// fetchGoPackage records an import written as `nab go "path"`.
//
// There is no list to look the path up in, which is the point: any Go package
// can be named, and what it hands back is read or held by the bridge rather
// than by anything written here for it.
func (g *Generator) fetchGoPackage(s *ast.FetchStmt) error {
	name := s.Name()
	if name == "" {
		return fmt.Errorf("cannot tell what to call package %q, so name it with tag", s.Path)
	}
	if g.goImports == nil {
		g.goImports = make(map[string]string)
	}
	// The version a program pinned is the build's business rather than the
	// generated source's, and is read from the program where the build is set
	// up. Holding it here too would be a second answer to the same question.
	g.goImports[name] = s.Path
	return nil
}

// resolveGoImport reads name as one of the program's `nab go` packages.
func (g *Generator) resolveGoImport(name string) (string, bool) {
	_, imported := g.goImports[name]
	return name, imported
}

// writeGoImports writes the `nab go` imports. One a selector was emitted for is
// imported under its name; one nothing calls is imported for its side effects
// alone, as Go's `import _` does, since a package's init may be the whole of
// what it was named for (a SQL driver, an image format).
func (g *Generator) writeGoImports(b *strings.Builder) {
	names := make([]string, 0, len(g.goImports))
	for name := range g.goImports {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if g.usedPackages[name] {
			fmt.Fprintf(b, "import go_%s \"%s\"\n", name, g.goImports[name])
		} else {
			fmt.Fprintf(b, "import _ \"%s\"\n", g.goImports[name])
		}
	}
}

func (g *Generator) genIf(s *ast.IfStmt) string {
	var b strings.Builder
	fmt.Fprintf(&b, "if %s {\n", g.condition(s.Condition))
	b.WriteString(g.genBlockStmts(s.Body, g.genStmt))
	if len(s.ElseBody) > 0 {
		b.WriteString("} else {\n")
		b.WriteString(g.genBlockStmts(s.ElseBody, g.genStmt))
	}
	b.WriteString("}")
	return b.String()
}

func (g *Generator) genExpr(expr ast.Expr) string {
	if entries, ok := g.mutations[expr]; ok && len(entries) > 0 {
		return g.genMutatedExpr(expr, entries)
	}
	switch e := expr.(type) {
	case *ast.IntLit:
		return fmt.Sprintf("meow.NewInt(%d)", e.Value)
	case *ast.UIntLit:
		return fmt.Sprintf("meow.NewUInt(%d)", e.Value)
	case *ast.FloatLit:
		return fmt.Sprintf("meow.NewFloat(%g)", e.Value)
	case *ast.StringLit:
		return fmt.Sprintf("meow.NewString(%q)", e.Value)
	case *ast.BoolLit:
		if e.Value {
			return "meow.NewBool(true)"
		}
		return "meow.NewBool(false)"
	case *ast.UnitLit:
		return "meow.NewUnit()"
	case *ast.Ident:
		return g.genIdent(e)
	case *ast.UnaryExpr:
		return g.genUnary(e)
	case *ast.BinaryExpr:
		return g.genBinary(e)
	case *ast.CallExpr:
		return g.genCall(e)
	case *ast.LambdaExpr:
		return g.genLambda(e)
	case *ast.ListLit:
		return g.genList(e)
	case *ast.TupleLit:
		return g.genTuple(e)
	case *ast.IndexExpr:
		return g.genIndex(e)
	case *ast.PipeExpr:
		return g.genPipe(e)
	case *ast.MapLit:
		return g.genMap(e)
	case *ast.UpdateExpr:
		return g.genUpdate(e)
	case *ast.MatchExpr:
		return g.genMatch(e)
	case *ast.IfStmt:
		return g.genIfValue(e)
	case *ast.BlockExpr:
		return "func() meow.Value {\n" + g.genValueBlock(e.Stmts, false) + "}()"
	case *ast.ResultExpr:
		return g.resultRef()
	case *ast.MemberExpr:
		obj, ok := e.Object.(*ast.Ident)
		if ok {
			if goPkg, ok := g.resolveGoImport(obj.Name); ok {
				g.markPackageUsed(goPkg)
				// Something a Go package holds rather than does: read it if
				// Meow has a shape for it, hold it if not.
				ref := fmt.Sprintf("go_%s.%s", goPkg, g.goMemberName(goPkg, e.Member))
				// A UInt constant is read as a uint64: an untyped one such as
				// math.MaxUint64 would otherwise be converted to an int, which
				// it does not fit. A variable is left as it is, since it has a
				// Go type already (and may be a pointer, which cannot be
				// converted).
				_, isUInt := g.getExprType(e).(types.UIntType)
				if isUInt && g.typeInfo != nil && g.typeInfo.GoConsts[e] {
					ref = "uint64(" + ref + ")"
				}
				return fmt.Sprintf("meow.FromGo(%s)", ref)
			}
			if realPkg, ok := g.resolveImportName(obj.Name); ok {
				g.markPackageUsed(realPkg)
				return fmt.Sprintf("meow_%s.%s", realPkg, capitalizeFirst(e.Member))
			}
			// A binding is written as the generator spells it: a name it had
			// to rename, or one held as a native Go value, is not its own text.
			return fmt.Sprintf("meow.GetMember(%s, %q)", g.genExpr(obj), e.Member)
		}
		return fmt.Sprintf("meow.GetMember(%s, %q)", g.genExpr(e.Object), e.Member)
	default:
		return fmt.Sprintf("/* unsupported expr: %T */", expr)
	}
}

// genIdent emits an identifier in untyped (meow.Value) mode. Inside a
// fully-typed function body the variable may be held in a native Go type, in
// which case it is boxed so it can be used where a meow.Value is expected —
// passing a `s string` parameter to a runtime helper, for instance.
func (g *Generator) genIdent(e *ast.Ident) string {
	if t, ok := g.nativeVars[e.Name]; ok {
		return g.boxNative(goIdent(e.Name), t)
	}
	// A function named rather than called is the function itself. A top-level
	// one is a plain Go function, which nothing taking a meow.Value can be
	// handed, so it is wrapped into the value it has to be — the same wrapper a
	// call with too few arguments already makes, with none of them supplied.
	if ft, ok := g.namedFunc(e); ok {
		return g.genPartialCall(e.Name, ft, nil)
	}
	// So is a builtin named rather than called, and for the same reason: the
	// runtime function behind it is plain Go. Which occurrences still reach the
	// builtin is the checker's answer, a binding of that name having taken it
	// over otherwise.
	if g.typeInfo != nil && g.typeInfo.BuiltinRefs[e] {
		if code, ok := g.genBuiltinValue(e.Name); ok {
			return code
		}
	}
	if g.isVariantRef(e) {
		return g.genVariantValue(e.Name)
	}
	return goIdent(e.Name)
}

// isVariantRef reports whether an identifier names a variant's constructor
// where it is written, so that it is built there rather than read as a Go
// variable.
func (g *Generator) isVariantRef(e *ast.Ident) bool {
	if g.typeInfo == nil || !g.typeInfo.VariantRefs[e] {
		return false
	}
	_, ok := g.kittyDefs[e.Name]
	return ok
}

// namedFunc reports whether an identifier names a top-level meow function
// where it is written, and gives that function's type.
//
// A nested meow is already held in a meow.Value and needs no wrapping. A name a
// local has taken over is the local's, which the checker settles by recording
// the occurrences that reach the top-level declaration — the type cannot say,
// since a local holding a function has the same type as the function it
// shadows.
func (g *Generator) namedFunc(e *ast.Ident) (types.FuncType, bool) {
	if g.typeInfo == nil || g.isNestedFunc(e.Name) || !g.typeInfo.FuncRefs[e] {
		return types.FuncType{}, false
	}
	ft, declared := g.typeInfo.FuncTypes[e.Name]
	return ft, declared
}

func (g *Generator) genUnary(e *ast.UnaryExpr) string {
	switch e.Op {
	case token.MINUS:
		return fmt.Sprintf("meow.Negate(%s)", g.genExpr(e.Right))
	case token.NOT:
		return fmt.Sprintf("meow.Not(%s)", g.genExpr(e.Right))
	default:
		return fmt.Sprintf("/* unsupported unary: %v */", e.Op)
	}
}

func (g *Generator) genBinary(e *ast.BinaryExpr) string {
	l := g.genExpr(e.Left)
	r := g.genExpr(e.Right)
	switch e.Op {
	case token.COMPOSE_R:
		return fmt.Sprintf("meow.Compose(%s, %s)", l, r)
	case token.COMPOSE_L:
		return fmt.Sprintf("meow.Compose(%s, %s)", r, l)
	}
	switch e.Op {
	case token.PLUS:
		return fmt.Sprintf("meow.Add(%s, %s)", l, r)
	case token.MINUS:
		return fmt.Sprintf("meow.Sub(%s, %s)", l, r)
	case token.STAR:
		return fmt.Sprintf("meow.Mul(%s, %s)", l, r)
	case token.SLASH:
		return fmt.Sprintf("meow.Div(%s, %s)", l, r)
	case token.PERCENT:
		return fmt.Sprintf("meow.Mod(%s, %s)", l, r)
	case token.EQ:
		return fmt.Sprintf("meow.Equal(%s, %s)", l, r)
	case token.NEQ:
		return fmt.Sprintf("meow.NotEqual(%s, %s)", l, r)
	case token.LT:
		return fmt.Sprintf("meow.LessThan(%s, %s)", l, r)
	case token.GT:
		return fmt.Sprintf("meow.GreaterThan(%s, %s)", l, r)
	case token.LTE:
		return fmt.Sprintf("meow.LessEqual(%s, %s)", l, r)
	case token.GTE:
		return fmt.Sprintf("meow.GreaterEqual(%s, %s)", l, r)
	case token.AND:
		return shortCircuit(l, r, "!meow.Cond(__l)", "false")
	case token.OR:
		return shortCircuit(l, r, "meow.Cond(__l)", "true")
	default:
		return fmt.Sprintf("/* unsupported op: %v */", e.Op)
	}
}

// shortCircuit builds a boxed && / || that evaluates the right operand only
// when the left one does not already decide the result, which is then result.
// Both operands are bools, and a value that is not one is a defect, as it is in
// meow.And / meow.Or.
func shortCircuit(l, r, stop, result string) string {
	// The operands are arguments, not part of the body: the left is evaluated
	// first, the right only when asked for, and neither is written inside a
	// scope where a temporary of ours could shadow a name of the program's.
	return fmt.Sprintf("func(__l meow.Value, __r func() meow.Value) meow.Value { if %s { return meow.NewBool(%s) }; return meow.NewBool(meow.Cond(__r())) }(%s, func() meow.Value { return %s })", stop, result, l, r)
}

func (g *Generator) genCall(e *ast.CallExpr) string {
	if member, ok := e.Fn.(*ast.MemberExpr); ok {
		return g.genMemberCall(e, member, e.Args)
	}
	ident, isIdent := e.Fn.(*ast.Ident)
	args := make([]string, len(e.Args))
	for i, a := range e.Args {
		args[i] = g.genExpr(a)
	}
	argStr := strings.Join(args, ", ")

	if isIdent {
		// A name a binding has taken over reaches that binding, not the builtin
		// or the constructor it is named after. The checker settles this in the
		// scope the call was written in, because the name alone cannot: `upper`
		// is the builtin's name whether or not a lambda is bound under it.
		if g.takenByBinding(ident) {
			return g.genCallOfBoundName(ident, e.Args, args, argStr)
		}

		// A builtin is called by the Go function pkg/builtins names for it.
		// seed's arguments are arguments there too: meow.Seed answers with
		// catnap and evaluating them is what calling it does (#151).
		if b, ok := builtins.Lookup(ident.Name); ok {
			if strings.HasPrefix(b.Go, "meow_testing.") {
				g.ensureImport("testing")
			}
			return fmt.Sprintf("%s(%s)", b.Go, argStr)
		}
		if ks, ok := g.kittyDefs[ident.Name]; ok {
			return g.genConstruct(ks, argStr)
		}
		if _, ok := g.collarDefs[ident.Name]; ok {
			return fmt.Sprintf("meow.NewKitty(%q, []string{\"value\"}, %s)",
				ident.Name, argStr)
		}
		return g.genCallOfBoundName(ident, e.Args, args, argStr)
	}
	return fmt.Sprintf("meow.Call(%s, %s)", g.genExpr(e.Fn), argStr)
}

// takenByBinding reports whether a bare name in call position has been taken
// over by a binding, so that genCall's builtin switch and its constructor
// lookups are not this call's to answer from.
//
// Without the checker there is nothing to go on, and those tables answer as
// they always did.
func (g *Generator) takenByBinding(ident *ast.Ident) bool {
	return g.typeInfo != nil && g.typeInfo.TakenByBinding[ident]
}

// genCallOfBoundName emits a call of a bare name that is neither a builtin nor
// a constructor here: a top-level function the name still reaches, or a value
// holding a function — a lambda, a partial application, or a binding that has
// taken a builtin's name.
func (g *Generator) genCallOfBoundName(ident *ast.Ident, rawArgs []ast.Expr, args []string, argStr string) string {
	if g.typeInfo != nil {
		if ft, ok := g.namedFunc(ident); ok {
			if len(rawArgs) < len(ft.Params) {
				return g.genPartialCall(ident.Name, ft, rawArgs)
			}
			if len(rawArgs) == len(ft.Params) && isFullyTypedFuncType(ft) {
				nativeArgs := make([]string, len(rawArgs))
				for i, a := range rawArgs {
					if isLiteralExpr(a) {
						nativeArgs[i] = g.genTypedExpr(a)
					} else {
						nativeArgs[i] = unboxToNative(args[i], ft.Params[i])
					}
				}
				goType := ""
				if n := len(nativeArgs); n > 0 {
					goType = goTypeString(ft.Params[n-1])
				}
				return boxNativeCall(g.siteCall(ident, nativeArgs, goType), ft.Return)
			}
		} else {
			// Not in FuncTypes → must be a variable holding a function value
			// (e.g. partial application result or lambda). The checker
			// populates FuncTypes for all `meow` function declarations, so any
			// identifier absent from FuncTypes is a runtime value that requires
			// meow.Call for dispatch.
			if argStr != "" {
				return fmt.Sprintf("meow.Call(%s, %s)", goIdent(ident.Name), argStr)
			}
			return fmt.Sprintf("meow.Call(%s)", goIdent(ident.Name))
		}
	}
	if g.typeInfo != nil {
		if _, ok := g.namedFunc(ident); ok {
			return g.siteCall(ident, args, "meow.Value")
		}
	}
	return fmt.Sprintf("%s(%s)", goIdent(ident.Name), argStr)
}

func (g *Generator) genMemberCall(call *ast.CallExpr, member *ast.MemberExpr, rawArgs []ast.Expr) string {
	args := make([]string, len(rawArgs))
	for i, a := range rawArgs {
		// _ is where a Go function writes its result: the checker has seen to
		// it that it stands in a call to Go, and the bridge makes the target.
		if id, ok := a.(*ast.Ident); ok && id.Name == "_" {
			args[i] = "meow.Out()"
			continue
		}
		args[i] = g.genExpr(a)
	}
	argStr := strings.Join(args, ", ")

	obj, ok := member.Object.(*ast.Ident)
	if !ok {
		return g.genCallMember(fmt.Sprintf("(%s)", g.genExpr(member.Object)), member.Member, argStr)
	}
	if goPkg, ok := g.resolveGoImport(obj.Name); ok {
		g.markPackageUsed(goPkg)
		// A Go type written as a call is converted to, as Go does (#325), not
		// called: the type is no function value.
		if g.typeInfo != nil && g.typeInfo.GoConversions[call] {
			return fmt.Sprintf("meow.ConvertTo[go_%s.%s](%q, %s)",
				goPkg, g.goMemberName(goPkg, member.Member), obj.Name+"."+member.Member, argStr)
		}
		return g.genGoCall(goPkg, obj.Name, member.Member, argStr)
	}
	if realPkg, ok := g.resolveImportName(obj.Name); ok {
		g.markPackageUsed(realPkg)
		return fmt.Sprintf("meow_%s.%s(%s)", realPkg, capitalizeFirst(member.Member), argStr)
	}
	return g.genCallMember(g.genExpr(obj), member.Member, argStr)
}

// genGoCall emits a call on a Go package, made through the bridge.
//
// The Go name is spelled the way a Meow program writes names, and the call is
// named as the program wrote it so that anything going wrong says which call
// it was.
func (g *Generator) genGoCall(pkg, wrote, member, argStr string) string {
	call := fmt.Sprintf("meow.CallGo(%q, go_%s.%s", wrote+"."+member, pkg, g.goMemberName(pkg, member))
	if argStr != "" {
		call += ", " + argStr
	}
	return call + ")"
}

// genCallMember emits a call on a member of something that is not a package:
// a method on a value held from Go, or a field holding a function on a Meow
// object. Which it is, is known where the value is rather than here.
func (g *Generator) genCallMember(objCode, member, argStr string) string {
	if argStr == "" {
		return fmt.Sprintf("meow.CallMember(%s, %q)", objCode, member)
	}
	return fmt.Sprintf("meow.CallMember(%s, %q, %s)", objCode, member, argStr)
}

// genConstruct builds a kitty, or a variant of a sum kitty, from arguments
// already generated as meow.Values.
func (g *Generator) genConstruct(ks *ast.KittyStmt, argStr string) string {
	fieldNames := make([]string, len(ks.Fields))
	for i, f := range ks.Fields {
		fieldNames[i] = fmt.Sprintf("%q", f.Name)
	}
	if sum, ok := g.variantSum[ks.Name]; ok {
		ctor := "meow.NewVariant"
		if argStr == "" {
			return fmt.Sprintf("%s(%q, %q, []string{%s})",
				ctor, sum, ks.Name, strings.Join(fieldNames, ", "))
		}
		return fmt.Sprintf("%s(%q, %q, []string{%s}, %s)",
			ctor, sum, ks.Name, strings.Join(fieldNames, ", "), argStr)
	}
	return fmt.Sprintf("meow.NewKitty(%q, []string{%s}, %s)",
		ks.Name, strings.Join(fieldNames, ", "), argStr)
}

// genVariantValue answers a variant named rather than called: a variant with
// no fields is the value itself, and one with fields is the function that
// builds it.
func (g *Generator) genVariantValue(name string) string {
	ks := g.kittyDefs[name]
	if len(ks.Fields) == 0 {
		return g.genConstruct(ks, "")
	}
	return fmt.Sprintf("meow.NewFuncWithArity(%q, %d, func(args ...meow.Value) meow.Value { return %s })",
		name, len(ks.Fields), g.genConstruct(ks, "args..."))
}

func (g *Generator) genPartialCall(fnName string, ft types.FuncType, suppliedArgs []ast.Expr) string {
	remaining := len(ft.Params) - len(suppliedArgs)

	if isFullyTypedFuncType(ft) {
		// Typed function: generate native-typed partial application
		var captureLines []string
		for i, a := range suppliedArgs {
			captureLines = append(captureLines,
				fmt.Sprintf("__c%d := %s", i, g.genTypedExpr(a)))
		}
		var callArgs []string
		for i := range suppliedArgs {
			callArgs = append(callArgs, fmt.Sprintf("__c%d", i))
		}
		for i := range remaining {
			callArgs = append(callArgs,
				unboxToNative(fmt.Sprintf("args[%d]", i), ft.Params[len(suppliedArgs)+i]))
		}
		call := fmt.Sprintf("%s(%s)", goIdent(fnName), strings.Join(callArgs, ", "))
		boxed := boxNativeCall(call, ft.Return)

		capture := strings.Join(captureLines, "\n\t")
		if capture != "" {
			capture += "\n\t"
		}
		return fmt.Sprintf("func() meow.Value {\n"+
			"\t%sreturn meow.NewFuncWithArity(%q, %d, func(args ...meow.Value) meow.Value {\n"+
			"\t\treturn %s\n"+
			"\t})\n"+
			"}()", capture, fnName, remaining, boxed)
	}

	// Untyped function: box arguments to ensure meow.Value
	var captureLines []string
	for i, a := range suppliedArgs {
		captureLines = append(captureLines,
			fmt.Sprintf("__c%d := %s", i, g.boxValue(a)))
	}
	var callArgs []string
	for i := range suppliedArgs {
		callArgs = append(callArgs, fmt.Sprintf("__c%d", i))
	}
	for i := range remaining {
		callArgs = append(callArgs, fmt.Sprintf("args[%d]", i))
	}
	call := fmt.Sprintf("%s(%s)", goIdent(fnName), strings.Join(callArgs, ", "))

	capture := strings.Join(captureLines, "\n\t")
	if capture != "" {
		capture += "\n\t"
	}
	return fmt.Sprintf("func() meow.Value {\n"+
		"\t%sreturn meow.NewFuncWithArity(%q, %d, func(args ...meow.Value) meow.Value {\n"+
		"\t\treturn %s\n"+
		"\t})\n"+
		"}()", capture, fnName, remaining, call)
}

func (g *Generator) genLambda(e *ast.LambdaExpr) string {
	names := make([]string, len(e.Params))
	for i, p := range e.Params {
		names[i] = p.Name
	}
	defer g.enterBoxedScope(names...)()
	defer g.enterNestedScope()()
	return fmt.Sprintf("meow.NewFuncWithArity(\"lambda\", %d, func(args ...meow.Value) meow.Value {\n"+
		"\t%s\n"+
		"%s"+
		"%s"+
		"})", len(e.Params), g.genLambdaParamBindings(e.Params), g.callerPrologue(), g.genLambdaBody(e))
}

// genLambdaBody emits the closure body. The lambda closure has the same shape
// as an untyped function body — func(...) meow.Value — so a block body reuses
// the ordinary statement generator.
func (g *Generator) genLambdaBody(e *ast.LambdaExpr) string {
	if e.Block == nil {
		// Where the expression is, noted as a block's last line is, so a
		// failure in it is blamed there and not on the call.
		body := "return " + g.genExpr(e.Body)
		if pos := e.Body.Pos(); pos.Line != 0 {
			body = fmt.Sprintf("meow.Here(%q)\n\t%s", pos.String(), body)
		}
		return "\t" + body + "\n"
	}
	var b strings.Builder
	b.WriteString(g.hoistNestedFuncs(e.Block))
	for i, stmt := range e.Block {
		b.WriteString("\t")
		// A trailing expression statement is the lambda's result, mirroring the
		// single-expression form; genStmt would otherwise discard its value.
		if exprStmt, ok := stmt.(*ast.ExprStmt); ok && i == len(e.Block)-1 {
			fmt.Fprintf(&b, "%s\n", g.located(exprStmt, "return "+g.genExpr(exprStmt.Expr)))
			return b.String()
		}
		b.WriteString(g.genStmt(stmt))
		b.WriteString("\n")
	}
	if !g.blockAlwaysReturns(e.Block) {
		b.WriteString("\treturn meow.NewUnit()\n")
	}
	return b.String()
}

func (g *Generator) genLambdaParamBindings(params []ast.Param) string {
	var lines []string
	for i, p := range params {
		lines = append(lines, fmt.Sprintf("%s := args[%d]", goIdent(p.Name), i))
		lines = append(lines, fmt.Sprintf("_ = %s", goIdent(p.Name)))
	}
	return strings.Join(lines, "\n\t")
}

func (g *Generator) genList(e *ast.ListLit) string {
	items := make([]string, len(e.Items))
	for i, item := range e.Items {
		items[i] = g.genExpr(item)
	}
	return fmt.Sprintf("meow.NewList(%s)", strings.Join(items, ", "))
}

func (g *Generator) genTuple(e *ast.TupleLit) string {
	elems := make([]string, len(e.Elems))
	for i, el := range e.Elems {
		elems[i] = g.genExpr(el)
	}
	return fmt.Sprintf("meow.NewTuple(%s)", strings.Join(elems, ", "))
}

// genDestruct generates a binding that takes a tuple apart: the value is
// worked out once, and each name is bound to its element in the order they are
// written. A top-level one assigns the package-level variables that
// genTopLevelStmt declared for its names.
func (g *Generator) genDestruct(s *ast.DestructStmt) string {
	g.destructN++
	root := fmt.Sprintf("__d%d", g.destructN)
	var b strings.Builder
	fmt.Fprintf(&b, "var %s meow.Value = %s\n_ = %s\n", root, g.genExpr(s.Value), root)
	hoisted := s == g.hoistedDestruct
	var bind func(subject string, p ast.Pattern)
	bind = func(subject string, p ast.Pattern) {
		switch q := p.(type) {
		case *ast.BindPattern:
			name := goIdent(q.Name)
			if hoisted {
				fmt.Fprintf(&b, "%s = %s\n", name, subject)
			} else {
				fmt.Fprintf(&b, "var %s meow.Value = %s\n_ = %s\n", name, subject, name)
			}
			g.bindNativeVar(q.Name, nil)
		case *ast.TuplePattern:
			tuple := fmt.Sprintf("__d%d", g.destructN+1)
			g.destructN++
			fmt.Fprintf(&b, "%s := meow.TupleOf(%s, %d)\n_ = %s\n", tuple, subject, len(q.Elems), tuple)
			for i, e := range q.Elems {
				bind(fmt.Sprintf("meow.TupleElem(%s, %d)", tuple, i), e)
			}
		}
	}
	fmt.Fprintf(&b, "%s = meow.TupleOf(%s, %d)\n", root, root, len(s.Pattern.Elems))
	for i, e := range s.Pattern.Elems {
		bind(fmt.Sprintf("meow.TupleElem(%s, %d)", root, i), e)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func (g *Generator) genMap(e *ast.MapLit) string {
	if len(e.Keys) == 0 {
		return "meow.NewMap(map[string]meow.Value{})"
	}
	entries := make([]string, len(e.Keys))
	for i := range e.Keys {
		key, ok := e.Keys[i].(*ast.StringLit)
		if !ok {
			entries[i] = fmt.Sprintf("/* unsupported map key: %T */", e.Keys[i])
			continue
		}
		entries[i] = fmt.Sprintf("%q: %s", key.Value, g.genExpr(e.Vals[i]))
	}
	return fmt.Sprintf("meow.NewMap(map[string]meow.Value{%s})", strings.Join(entries, ", "))
}

// genUpdate emits `{ base | f: v }`: a copy of the kitty with the fields
// replaced, made by the runtime, which is also where an unknown field is a
// defect. A kitty is always a meow.Value, so there is no typed form.
func (g *Generator) genUpdate(e *ast.UpdateExpr) string {
	names := make([]string, len(e.Fields))
	vals := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		names[i] = fmt.Sprintf("%q", f.Name)
		vals[i] = g.genExpr(f.Value)
	}
	return fmt.Sprintf("meow.UpdateKitty(%s, []string{%s}, %s)", g.genExpr(e.Base), strings.Join(names, ", "), strings.Join(vals, ", "))
}

func (g *Generator) genIndex(e *ast.IndexExpr) string {
	return fmt.Sprintf("meow.Index(%s, %s)", g.genExpr(e.Left), g.genExpr(e.Index))
}

func (g *Generator) genPipe(e *ast.PipeExpr) string {
	var fn ast.Expr
	var args []ast.Expr

	if call, ok := e.Right.(*ast.CallExpr); ok {
		fn = call.Fn
		args = make([]ast.Expr, 0, len(call.Args)+1)
		args = append(args, e.Left)
		args = append(args, call.Args...)
	} else {
		fn = e.Right
		args = []ast.Expr{e.Left}
	}

	return g.genCall(&ast.CallExpr{Token: e.Token, Fn: fn, Args: args})
}

// genTry writes the exit form of `x?` and `x ? f`, where there is no function
// to return from: the value inside an Ok or a Some, or the end of the program
// (or the test) with the error reported, which is f of the error for `x ? f`.
func (g *Generator) genTry(e *ast.MatchExpr, subject string) string {
	failure := "meow.TryError(__try)"
	if e.Try.Map != nil {
		failure = fmt.Sprintf("meow.TryMapped(__try, %s)", g.genExpr(e.Try.Map))
	}
	return fmt.Sprintf("func() meow.Value {\n\t__try := %s\n\tif meow.TryIsErr(__try) {\n\t\tmeow.TryEnd(%s)\n\t}\n\treturn meow.TryValue(__try)\n}()", subject, failure)
}

func (g *Generator) genMatch(e *ast.MatchExpr) string {
	if e.Try != nil && e.Try.Exit {
		return g.genTry(e, g.genExpr(e.Subject))
	}
	if takesApart(e) {
		return g.genStructuredMatch(e, g.genExpr(e.Subject), g.genExpr)
	}
	var b strings.Builder
	subject := g.genExpr(e.Subject)
	fmt.Fprintf(&b, "func() meow.Value {\n\t__subject := %s\n\t_ = __subject\n", subject)
	hasCondArm := false
	for i, arm := range e.Arms {
		if _, ok := arm.Pattern.(*ast.WildcardPattern); ok {
			if hasCondArm {
				b.WriteString("\t} else {\n")
				fmt.Fprintf(&b, "\t\treturn %s\n", g.genExpr(arm.Body))
				b.WriteString("\t}\n")
			} else {
				fmt.Fprintf(&b, "\treturn %s\n", g.genExpr(arm.Body))
			}
			b.WriteString("}()")
			return b.String()
		}
		keyword := "if"
		if i > 0 {
			keyword = "} else if"
		}
		hasCondArm = true
		fmt.Fprintf(&b, "\t%s %s {\n", keyword, g.genPatternCond("__subject", arm.Pattern))
		fmt.Fprintf(&b, "\t\treturn %s\n", g.genExpr(arm.Body))
	}
	if hasCondArm {
		b.WriteString("\t}\n")
	}
	b.WriteString("\treturn meow.NoArm()\n}()")
	return b.String()
}

func (g *Generator) genMutatedExpr(original ast.Expr, entries []mutation.MutationEntry) string {
	// Remove this expression's entries to avoid self-recursion
	delete(g.mutations, original)

	var b strings.Builder
	b.WriteString("func() meow.Value {\n")

	// Mutation branches: generate without child mutations
	// (each branch represents only its specific mutation, not combinations)
	saved := g.mutations
	g.mutations = nil
	for _, entry := range entries {
		fmt.Fprintf(&b, "\t\tif __mutant == %d { return %s }\n", entry.ID, g.genExpr(entry.Expr))
	}
	g.mutations = saved

	// Default branch: child mutations remain active
	fmt.Fprintf(&b, "\t\treturn %s\n", g.genExpr(original))
	b.WriteString("\t}()")

	// Restore this entry
	g.mutations[original] = entries
	return b.String()
}

// takesApart reports whether a peek binds names or has a guard, which an
// if/else-if chain cannot express: a binding has to be made between the test
// and the body, and a failed guard has to fall through to the next arm.
func takesApart(e *ast.MatchExpr) bool {
	for _, arm := range e.Arms {
		if arm.Guard != nil {
			return true
		}
		switch arm.Pattern.(type) {
		case *ast.ConstructorPattern, *ast.ListPattern, *ast.TuplePattern:
			return true
		}
	}
	return false
}

// genStructuredMatch generates a peek whose arms take their subject apart.
// Each arm is tested on its own and falls through to the next when it does not
// match. Within an arm the tests and the bindings nest in the order they are
// written, so a value compared in a later field can use a name bound in an
// earlier one, as it can in the interpreter; the guard is tested last.
func (g *Generator) genStructuredMatch(e *ast.MatchExpr, subject string, genBody func(ast.Expr) string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "func() meow.Value {\n\t__subject := %s\n\t_ = __subject\n", subject)
	for _, arm := range e.Arms {
		binds := ast.PatternBindings(arm.Pattern)
		// A binding shadows the outer name from where it is made, not from the
		// top of the arm: a field compared before it still reads the outer one.
		restore := g.enterNativeScope()
		code := g.genArmPattern("__subject", arm.Pattern, func() string {
			if arm.Guard != nil {
				return fmt.Sprintf("if %s {\nreturn %s\n}\n", g.condition(arm.Guard), genBody(arm.Body))
			}
			return fmt.Sprintf("return %s\n", genBody(arm.Body))
		})
		restore()
		fmt.Fprintf(&b, "\t{\n%s\t}\n", code)
		if irrefutablePattern(arm.Pattern) && arm.Guard == nil && len(binds) == 0 {
			// Nothing to test and nothing to bind: this arm is taken, and the
			// ones after it never are.
			b.WriteString("}()")
			return b.String()
		}
	}
	b.WriteString("\treturn meow.NoArm()\n}()")
	return b.String()
}

func irrefutablePattern(p ast.Pattern) bool {
	switch p.(type) {
	case *ast.WildcardPattern, *ast.BindPattern:
		return true
	}
	return false
}

// genArmPattern generates the test of one pattern against subject, wrapped
// around what inner generates once it has matched. A constructor's fields are
// visited left to right, each one's test and binding enclosing the next.
func (g *Generator) genArmPattern(subject string, pattern ast.Pattern, inner func() string) string {
	switch p := pattern.(type) {
	case *ast.WildcardPattern:
		return inner()
	case *ast.BindPattern:
		name := goIdent(p.Name)
		g.bindNativeVar(p.Name, nil)
		return fmt.Sprintf("%s := %s\n_ = %s\n%s", name, subject, name, inner())
	case *ast.ConstructorPattern:
		var fields func(i int) string
		fields = func(i int) string {
			if i == len(p.Args) {
				return inner()
			}
			field := fmt.Sprintf("meow.ConstructorField(%s, %d)", subject, i)
			return g.genArmPattern(field, p.Args[i], func() string { return fields(i + 1) })
		}
		return fmt.Sprintf("if meow.MatchConstructor(%s, %q, %d) {\n%s}\n", subject, p.Name, len(p.Args), fields(0))
	case *ast.ListPattern:
		var elems func(i int) string
		elems = func(i int) string {
			if i < len(p.Elems) {
				elem := fmt.Sprintf("meow.ListElem(%s, %d)", subject, i)
				return g.genArmPattern(elem, p.Elems[i], func() string { return elems(i + 1) })
			}
			if p.Rest == nil {
				return inner()
			}
			rest := fmt.Sprintf("meow.ListRest(%s, %d)", subject, len(p.Elems))
			return g.genArmPattern(rest, p.Rest, inner)
		}
		return fmt.Sprintf("if meow.MatchList(%s, %d, %s) {\n%s}\n", subject, len(p.Elems), g.listHasRest(p), elems(0))
	case *ast.TuplePattern:
		var elems func(i int) string
		elems = func(i int) string {
			if i == len(p.Elems) {
				return inner()
			}
			elem := fmt.Sprintf("meow.TupleElem(%s, %d)", subject, i)
			return g.genArmPattern(elem, p.Elems[i], func() string { return elems(i + 1) })
		}
		return fmt.Sprintf("if meow.MatchTuple(%s, %d) {\n%s}\n", subject, len(p.Elems), elems(0))
	default:
		return fmt.Sprintf("if %s {\n%s}\n", g.genPatternCond(subject, pattern), inner())
	}
}

func (g *Generator) genPatternCond(subject string, pattern ast.Pattern) string {
	switch p := pattern.(type) {
	case *ast.ConstructorPattern:
		conds := []string{fmt.Sprintf("meow.MatchConstructor(%s, %q, %d)", subject, p.Name, len(p.Args))}
		for i, a := range p.Args {
			field := fmt.Sprintf("meow.ConstructorField(%s, %d)", subject, i)
			c := g.genPatternCond(field, a)
			if c != "true" {
				conds = append(conds, c)
			}
		}
		return strings.Join(conds, " && ")
	case *ast.ListPattern:
		conds := []string{fmt.Sprintf("meow.MatchList(%s, %d, %s)", subject, len(p.Elems), g.listHasRest(p))}
		for i, a := range p.Elems {
			c := g.genPatternCond(fmt.Sprintf("meow.ListElem(%s, %d)", subject, i), a)
			if c != "true" {
				conds = append(conds, c)
			}
		}
		return strings.Join(conds, " && ")
	case *ast.TuplePattern:
		conds := []string{fmt.Sprintf("meow.MatchTuple(%s, %d)", subject, len(p.Elems))}
		for i, a := range p.Elems {
			c := g.genPatternCond(fmt.Sprintf("meow.TupleElem(%s, %d)", subject, i), a)
			if c != "true" {
				conds = append(conds, c)
			}
		}
		return strings.Join(conds, " && ")
	case *ast.BindPattern:
		return "true"
	case *ast.LiteralPattern:
		return fmt.Sprintf("meow.MatchValue(%s, %s)", subject, g.genExpr(p.Value))
	case *ast.RangePattern:
		return fmt.Sprintf("meow.MatchRangeValue(%s, %s, %s)", subject, g.genExpr(p.Low), g.genExpr(p.High))
	case *ast.WildcardPattern:
		return "true"
	default:
		return "true"
	}
}

// genBlockStmts emits the statements of a block, declaring any `meow` written
// in it first.
//
// Every block gets its own pass, because a nested function is visible where it
// was written and nowhere else — the interpreter gives a `sniff` body
// its own scope too. Without one, a nested function inside such a block was
// assigned to a variable that had never been declared and the build failed.
// genBlockStmts emits the statements of one braced block.
//
// The block gets its own view of which names are held as native Go values. A
// binding made inside it does not outlive the closing brace in Go, so the
// generator must stop believing in it there too — otherwise a body that
// shadowed an int64 parameter with a boxed value left the code after it
// reaching for the shadow, and the Go compiler rejected what was valid Meow.
func (g *Generator) genBlockStmts(stmts []ast.Stmt, gen func(ast.Stmt) string) string {
	defer g.enterNestedScope()()
	defer g.enterNativeScope()()
	var b strings.Builder
	b.WriteString(g.hoistNestedFuncs(stmts))
	for _, stmt := range stmts {
		b.WriteString("\t")
		b.WriteString(gen(stmt))
		b.WriteString("\n")
	}
	return b.String()
}

// located prefixes a statement with a note of where it came from, so that a
// failure raised while it runs can say where the program was.
//
// A statement with no position of its own — one the generator made up rather
// than read — is left alone, so it does not claim the file's first line.
func (g *Generator) located(stmt ast.Stmt, code string) string {
	pos := stmt.Pos()
	if pos.Line == 0 {
		return code
	}
	return fmt.Sprintf("meow.Here(%q)\n%s", pos.String(), code)
}

// callerPrologue opens a callable body by remembering where it was called from.
//
// Every return hands that position back, so a call which succeeds leaves the
// program where the call was made rather than inside the function it came back
// from. A body that never returns normally — one that fails — never restores it,
// which is what keeps a failure reported against the line it happened on.
func (g *Generator) callerPrologue() string {
	return "\t__caller := meow.Where()\n\t_ = __caller\n"
}
