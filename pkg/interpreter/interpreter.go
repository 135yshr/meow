package interpreter

import (
	"errors"
	"fmt"
	"io"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/builtins"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
	"github.com/135yshr/meow/runtime/meowrt"
)

// failTop ends the run with the failure f, which reached the top of the
// program with nothing to pass it on to. RunSafe's deferred recover surfaces
// this as the program's error result.
func failTop(f *meowrt.Furball) {
	panic(topFailure{f})
}

// topFailure is the panic failTop raises: the failure that ended the run.
type topFailure struct {
	failure *meowrt.Furball
}

// tailCallSignal carries the arguments of a call a function makes to itself
// in tail position (see checker.TypeInfo.TailCalls). callUserFunc answers it by
// running the body again with them, so the recursion takes no stack.
type tailCallSignal struct {
	Args []meowrt.Value
}

// returnSignal is used to implement bring (return) via panic/recover.
type returnSignal struct {
	Value meowrt.Value
}

// stepLimitExceeded signals that the step limit was reached.
type stepLimitExceeded struct{}

// boltSignal signals that the loop should be left, and slinkSignal that this
// turn is over. They are raised where they are written and caught by the
// enclosing loop, the way bring is caught by the enclosing function.
type boltSignal struct{}

type slinkSignal struct{}

// Interpreter executes a Meow AST directly.
type Interpreter struct {
	globals  *Environment
	typeInfo *checker.TypeInfo
	// dialect is the dialect the program was written in, for messages that
	// say part of it back; nil is meow.
	dialect   *dialect.Dialect
	output    io.Writer
	kittyDefs map[string]*ast.KittyStmt
	// variantSum names the sum kitty each variant constructor belongs to;
	// the variants are in kittyDefs as the kitties they build.
	variantSum map[string]string
	collarDefs map[string]*ast.CollarStmt
	funcDefs   map[string]*ast.FuncStmt
	// topLevelBindings names what a `nyan` binds at the top level of the
	// program, known before any of it runs; see notYetBound.
	topLevelBindings map[string]bool
	stepCount        int64
	stepLimit        int64
	exitCode         int
	// depth counts the user functions being run, one inside another, and
	// depthLimit is how many may be before the next call fails. Go's own stack
	// limit is fatal and cannot be recovered from, so the interpreter has to
	// stop first.
	depth      int
	depthLimit int
	// topLevelFuncs holds the declarations written at the top level.
	topLevelFuncs map[*ast.FuncStmt]bool
}

// New creates a new Interpreter that writes output to w.
func New(w io.Writer) *Interpreter {
	return &Interpreter{
		globals:          NewEnvironment(),
		output:           w,
		kittyDefs:        make(map[string]*ast.KittyStmt),
		variantSum:       make(map[string]string),
		collarDefs:       make(map[string]*ast.CollarStmt),
		funcDefs:         make(map[string]*ast.FuncStmt),
		topLevelFuncs:    make(map[*ast.FuncStmt]bool),
		topLevelBindings: make(map[string]bool),
		stepLimit:        10_000_000,
		depthLimit:       250_000,
	}
}

// SetDepthLimit sets how deeply user functions may call one another (0 or less
// means no limit beyond Go's own).
func (interp *Interpreter) SetDepthLimit(limit int) {
	interp.depthLimit = limit
}

// SetDialect tells the interpreter which dialect the program is written in,
// so a message that says part of the program back says it the way the
// program wrote it. Without it, meow.
func (interp *Interpreter) SetDialect(d *dialect.Dialect) {
	interp.dialect = d
}

// runtimeWords is the word table the runtime's messages use while this
// interpreter runs: its dialect's, or nil — meow's — when it has none.
func (interp *Interpreter) runtimeWords() map[string]string {
	if interp.dialect == nil {
		return nil
	}
	return interp.dialect.RuntimeWords()
}

// SetTypeInfo sets the checker type information (optional).
func (interp *Interpreter) SetTypeInfo(ti *checker.TypeInfo) {
	interp.typeInfo = ti
}

// SetStepLimit sets the maximum number of evaluation steps.
func (interp *Interpreter) SetStepLimit(limit int64) {
	interp.stepLimit = limit
}

// RunSafe executes the program and returns any error (including panics).
func (interp *Interpreter) RunSafe(prog *ast.Program) (err error) {
	defer func() {
		if r := recover(); r != nil {
			switch rec := r.(type) {
			case *meowrt.Violation:
				// A broken contract is a defect: the run stops with its report
				// and the status a compiled program would end with. There is no
				// process to end here, so the status is read with ExitCode and
				// the error says it was a defect, not an error.
				interp.exitCode = meowrt.ExitContract
				err = &ViolationError{Violation: rec}
			case stepLimitExceeded:
				err = fmt.Errorf("%s", meowrt.Located(
					fmt.Sprintf("Hiss! step limit exceeded (%d steps), nya~", interp.stepLimit)))
			default:
				// Prefixed with where the program was, the way a compiled one
				// reports a failure, so the same program reads the same either
				// side of the playground.
				switch v := r.(type) {
				case string:
					err = fmt.Errorf("%s", meowrt.Located(v))
				case topFailure:
					err = fmt.Errorf("%s", meowrt.Located(v.failure.Msg()))
				case meowrt.AssertionFailure:
					err = fmt.Errorf("%s", meowrt.Located(v.Message))
				default:
					err = fmt.Errorf("internal error: %v", r)
				}
			}
		}
	}()
	interp.Run(prog)
	return nil
}

// ViolationError is what RunSafe answers with when the program stopped at a
// broken contract. Its text is the report a compiled program prints, so that
// the same program says the same either side of the playground; the type is
// how a caller tells a defect from an error.
type ViolationError struct {
	Violation *meowrt.Violation
}

func (e *ViolationError) Error() string { return e.Violation.Report() }

// Failure is how a run that ended in an error or a defect is shown to the
// playground.
type Failure struct {
	// Message is what to print, in the program's voice.
	Message string
	// Defect is set when the run stopped at a broken contract.
	Defect bool
	// Heading names a defect, in the dialect's voice, to stand above its report
	// wherever it is shown; it is empty for an error.
	Heading string
}

// Describe says how a run's error is shown. An error is put in the dialect's
// voice as a whole. A defect's report already is: its framing is written in the
// dialect's words, and its values are the program's own, so it is left as it is
// — passing it through the dialect's voice would rewrite a string value that
// happens to hold "Hiss!" or "nya~".
func Describe(err error, d *dialect.Dialect) Failure {
	if d == nil {
		d = dialect.Meow
	}
	if _, defect := errors.AsType[*ViolationError](err); defect {
		return Failure{Message: err.Error(), Defect: true, Heading: defectHeading(d)}
	}
	return Failure{Message: d.Say(err.Error())}
}

// defectHeading is the line a defect's report stands under: meow says it as it
// says everything, Whisker with its own plain words for a contract.
func defectHeading(d *dialect.Dialect) string {
	if lead := d.Term("Yowl!"); lead != "Yowl!" {
		return "--- " + lead + " the program stopped (status 3) ---"
	}
	return "--- Yowl! A contract was broken and the program stopped (status 3), nya~ ---"
}

// ExitCode reports the status the last run asked to end with. A run that
// reached the end on its own reports 0, as a process that ran out of statements
// does.
func (interp *Interpreter) ExitCode() int {
	return interp.exitCode
}

// Run executes the program. Panics propagate to the caller, except the one
// scram raises: a program asking to end is not a failure, so the run stops
// where it asked to and keeps whatever it printed on the way.
func (interp *Interpreter) Run(prog *ast.Program) {
	meowrt.ClearMethods()
	interp.stepCount = 0
	interp.exitCode = 0
	// The playground runs one program after another in the same process, so a
	// position left over from the last one must not be reported against this.
	meowrt.Here("")
	// The runtime's word table is the process's too: each run installs its own
	// interpreter's, so a meow program never speaks the last Whisker one's.
	meowrt.UseWords(interp.runtimeWords())

	defer func() {
		if r := recover(); r != nil {
			if sig, ok := r.(returnSignal); ok {
				// A ? at the top of the program has no function to return from.
				if f, ok := sig.Value.(*meowrt.Furball); ok {
					failTop(f)
				}
			}
			sig, ok := r.(meowrt.ScramSignal)
			if !ok {
				panic(r)
			}
			interp.exitCode = sig.Code
		}
	}()

	// Pass 1: collect declarations
	for _, stmt := range prog.Stmts {
		switch s := stmt.(type) {
		case *ast.KittyStmt:
			if s.IsSum() {
				for _, v := range s.VariantStmts() {
					interp.kittyDefs[v.Name] = v
					interp.variantSum[v.Name] = s.Name
				}
				continue
			}
			interp.kittyDefs[s.Name] = s
		case *ast.CollarStmt:
			interp.collarDefs[s.Name] = s
		case *ast.FuncStmt:
			interp.registerFunc(s, interp.globals)
		case *ast.LearnStmt:
			interp.registerLearnMethods(s)
		case *ast.VarStmt:
			interp.topLevelBindings[s.Name] = true
		case *ast.BreedStmt, *ast.TrickStmt:
			// type-level declarations, nothing to do at runtime
		}
	}

	// Pass 2: execute top-level statements
	for _, stmt := range prog.Stmts {
		switch stmt.(type) {
		case *ast.KittyStmt, *ast.CollarStmt, *ast.FuncStmt,
			*ast.LearnStmt, *ast.BreedStmt, *ast.TrickStmt:
			continue
		}
		interp.execStmt(stmt, interp.globals)
	}
}

func (interp *Interpreter) checkStep() {
	interp.stepCount++
	if interp.stepCount > interp.stepLimit {
		panic(stepLimitExceeded{})
	}
}

// --- Statement Execution ---

func (interp *Interpreter) execStmt(stmt ast.Stmt, env *Environment) {
	// Record where the program is, so that a failure raised while this
	// statement runs can say where. Generated code makes the same note in the
	// same place, so both backends report a failure identically.
	//
	// Noted before the step limit is checked, because reaching the limit is
	// itself a failure worth a position — a program that will not stop is
	// exactly the one whose reader needs to know which line it is going round.
	if pos := stmt.Pos(); pos.Line != 0 {
		meowrt.Here(pos.String())
	}
	interp.checkStep()
	switch s := stmt.(type) {
	case *ast.VarStmt:
		env.Define(s.Name, interp.evalExpr(s.Value, env))
	case *ast.ExprStmt:
		interp.evalExpr(s.Expr, env)
	case *ast.ReturnStmt:
		if interp.typeInfo != nil && interp.typeInfo.TailCalls[s] {
			// Every argument is worked out first, in this call's environment,
			// and only then does the next turn begin.
			call := s.Value.(*ast.CallExpr)
			args := make([]meowrt.Value, len(call.Args))
			for i, a := range call.Args {
				args[i] = interp.evalExpr(a, env)
			}
			panic(tailCallSignal{Args: args})
		}
		var val meowrt.Value
		if s.Value != nil {
			val = interp.evalExpr(s.Value, env)
		} else {
			val = meowrt.NewNil()
		}
		panic(returnSignal{Value: val})
	case *ast.IfStmt:
		interp.execIf(s, env)
	case *ast.RangeStmt:
		interp.execRange(s, env)
	case *ast.WhileStmt:
		interp.execWhile(s, env)
	case *ast.BoltStmt:
		panic(boltSignal{})
	case *ast.SlinkStmt:
		panic(slinkSignal{})
	case *ast.FuncStmt:
		// Nested function definition
		interp.registerFunc(s, env)
	case *ast.FetchStmt:
		// The playground has no Go toolchain, so an import of any kind — one of
		// Meow's own packages or, with `go`, a Go one — is out of reach here.
		spec := s.Path
		if s.Version != "" {
			// The pin was written inside the string, so it belongs back inside
			// it — an import said back without it is a different import.
			spec += "@" + s.Version
		}
		panic(meowrt.Defect("Hiss! %s is not supported in the playground, nya~", interp.importAsWritten(s, spec)))
	default:
		// KittyStmt, CollarStmt, etc. already handled in Pass 1
	}
}

func (interp *Interpreter) execBlock(stmts []ast.Stmt, env *Environment) {
	for _, stmt := range stmts {
		interp.execStmt(stmt, env)
	}
}

func (interp *Interpreter) execIf(s *ast.IfStmt, env *Environment) {
	cond := interp.evalExpr(s.Condition, env)
	if cond.IsTruthy() {
		child := env.Child()
		interp.execBlock(s.Body, child)
	} else if len(s.ElseBody) > 0 {
		child := env.Child()
		interp.execBlock(s.ElseBody, child)
	}
}

// isWalkable reports whether a value is walked element by element rather than
// counted to.
func isWalkable(v meowrt.Value) bool {
	switch v.(type) {
	case *meowrt.List, *meowrt.Map:
		return true
	}
	return false
}

func (interp *Interpreter) execRange(s *ast.RangeStmt, env *Environment) {
	endVal := interp.evalExpr(s.End, env)

	// Elementwise iteration: a litter's elements, or a basket's keys. The same
	// runtime iterators the compiler emits are used here, so a program walks
	// them in the same order — a basket by sorted key — whichever backend runs.
	if s.Start == nil && !s.Inclusive && isWalkable(endVal) {
		if s.IndexVar != "" {
			for a, b := range meowrt.RangePair(endVal) {
				interp.checkStep()
				child := env.Child()
				child.Define(s.IndexVar, a)
				child.Define(s.Var, b)
				if interp.runLoopBody(s.Body, child) {
					break
				}
			}
			return
		}
		for elem := range meowrt.RangeSolo(endVal) {
			interp.checkStep()
			child := env.Child()
			child.Define(s.Var, elem)
			if interp.runLoopBody(s.Body, child) {
				break
			}
		}
		return
	}

	var start int64
	if s.Start != nil {
		start = meowrt.AsInt(interp.evalExpr(s.Start, env))
	}
	end := meowrt.AsInt(endVal)

	switch {
	case s.Start == nil:
		// count form: purr i (n) → i = 0..n-1
		for i := range end {
			interp.checkStep()
			child := env.Child()
			child.Define(s.Var, meowrt.NewInt(i))
			if interp.runLoopBody(s.Body, child) {
				break
			}
		}
	case s.Inclusive:
		// range form inclusive: purr i (a..b) → i = a..b
		for i := start; i <= end; i++ {
			interp.checkStep()
			child := env.Child()
			child.Define(s.Var, meowrt.NewInt(i))
			if interp.runLoopBody(s.Body, child) {
				break
			}
		}
	default:
		// range form exclusive
		for i := start; i < end; i++ {
			interp.checkStep()
			child := env.Child()
			child.Define(s.Var, meowrt.NewInt(i))
			if interp.runLoopBody(s.Body, child) {
				break
			}
		}
	}
}

// --- Function Registration ---

func (interp *Interpreter) registerFunc(fn *ast.FuncStmt, env *Environment) {
	interp.funcDefs[fn.Name] = fn
	if env == interp.globals {
		interp.topLevelFuncs[fn] = true
	}
	captured := env
	fnVal := meowrt.NewFuncWithArity(fn.Name, len(fn.Params), func(args ...meowrt.Value) meowrt.Value {
		return interp.callUserFunc(fn, args, captured)
	})
	env.Define(fn.Name, fnVal)
}

func (interp *Interpreter) callUserFunc(fn *ast.FuncStmt, args []meowrt.Value, closure *Environment) meowrt.Value {
	// Where this call was made from, read before anything the function runs can
	// move the program: a precondition that fails is reported there.
	site := meowrt.TakeSite()
	if len(args) < len(fn.Params) {
		// Partial application: capture supplied args and return a new function
		captured := make([]meowrt.Value, len(args))
		copy(captured, args)
		remaining := len(fn.Params) - len(args)
		return meowrt.NewFuncWithArity(fn.Name, remaining, func(moreArgs ...meowrt.Value) meowrt.Value {
			allArgs := make([]meowrt.Value, 0, len(captured)+len(moreArgs))
			allArgs = append(allArgs, captured...)
			allArgs = append(allArgs, moreArgs...)
			return interp.callUserFunc(fn, allArgs, closure)
		})
	}

	if interp.depthLimit > 0 && interp.depth >= interp.depthLimit {
		return meowrt.Defect("Hiss! recursion depth exceeded (%d calls deep), nya~", interp.depthLimit)
	}
	interp.depth++
	defer func() { interp.depth-- }()

	// Where the call was made from. A call that comes back leaves the program
	// here rather than inside the function it returned from, so a failure later
	// in the same statement is not blamed on the callee's last line. A call that
	// fails never reaches the restore, which is what keeps a failure reported
	// against the line it happened on.
	caller := meowrt.Where()

	var result meowrt.Value
	for turn := true; turn; {
		turn = false
		// Each turn binds its arguments in an environment of its own, as a
		// call would, so a lambda made on one turn keeps what it saw.
		child := closure.Child()
		for i, p := range fn.Params {
			if i < len(args) {
				child.Define(p.Name, interp.sizedParam(fn, i, args[i]))
			} else {
				child.Define(p.Name, meowrt.NewNil())
			}
		}
		if f := interp.checkRequires(fn, child, site); f != nil {
			// A precondition that fails ends the call before the body runs.
			result = f
			break
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					switch sig := r.(type) {
					case returnSignal:
						result = sig.Value
					case tailCallSignal:
						args = sig.Args
						turn = true
					default:
						panic(r)
					}
				}
			}()
			interp.execBlock(fn.Body, child)
		}()
	}

	if result == nil {
		result = meowrt.NewNil()
	}
	// Held to its declared type first, so a mismatch is blamed on the line that
	// returned it; only a call that succeeded goes back to where it was called
	// from. One that answers with a Furball has failed, and the line it failed
	// on is the one worth reporting — the same rule the compiled path follows,
	// where a failure raises before it can restore anything.
	result = interp.checkTypedReturn(fn, result)
	if _, failed := meowrt.AsFurball(result); !failed {
		result = interp.checkEnsures(fn, closure, args, result)
	}
	if _, failed := meowrt.AsFurball(result); !failed {
		meowrt.Here(caller)
	}
	return result
}

// resultName is the name the returned value is bound under while a function's
// ensures clauses are checked. No program can write it, so a binding the program
// calls result is never taken for the value.
const resultName = "\x00result"

// checkRequires holds a call's arguments, bound in env, to the function's
// preconditions. It answers the Furball for a clause that is itself a failure,
// and nil when all hold; one that does not hold is a defect, reported at site,
// the call that broke it.
func (interp *Interpreter) checkRequires(fn *ast.FuncStmt, env *Environment, site string) *meowrt.Furball {
	for _, e := range fn.Requires {
		if f := interp.contractFailure(e, env, func() {
			interp.violated(meowrt.KindBeg, fn, e, site, env)
		}); f != nil {
			return f
		}
	}
	return nil
}

// checkEnsures holds the value a function is about to return to its
// postconditions, with `result` bound to it. It answers the value itself when
// all hold, and a Furball when a clause is itself a failure; one that does not
// hold is a defect, reported at the function.
func (interp *Interpreter) checkEnsures(fn *ast.FuncStmt, closure *Environment, args []meowrt.Value, result meowrt.Value) meowrt.Value {
	if len(fn.Ensures) == 0 {
		return result
	}
	env := closure.Child()
	for i, p := range fn.Params {
		if i < len(args) {
			env.Define(p.Name, interp.sizedParam(fn, i, args[i]))
		}
	}
	env.Define(resultName, result)
	for _, e := range fn.Ensures {
		if f := interp.contractFailure(e, env, func() {
			interp.violated(meowrt.KindVow, fn, e, fn.Pos().String(), env)
		}); f != nil {
			return f
		}
	}
	return result
}

// contractFailure evaluates one clause. It is nil when the clause holds, the
// Furball the clause itself became when evaluating it failed, and when it is
// false it calls violated, which does not return.
func (interp *Interpreter) contractFailure(e ast.Expr, env *Environment, violated func()) *meowrt.Furball {
	v := interp.evalExpr(e, env)
	if f, ok := meowrt.AsFurball(v); ok {
		return f
	}
	if !v.IsTruthy() {
		violated()
	}
	return nil
}

// resultWord is how the program's dialect writes the returned value in a
// clause.
func (interp *Interpreter) resultWord() string {
	if interp.dialect == nil {
		return dialect.Meow.Term("prey")
	}
	return interp.dialect.Term("prey")
}

// violated reports a clause of fn that did not hold, as the compiled program
// does: the clause in the program's words, and the value of each name in it
// that the function has one for, in env.
func (interp *Interpreter) violated(kind string, fn *ast.FuncStmt, e ast.Expr, pos string, env *Environment) {
	params := make(map[string]bool, len(fn.Params))
	for _, p := range fn.Params {
		params[p.Name] = true
	}
	var kv []any
	for _, name := range ast.ClauseNames(e) {
		switch {
		case name == "result" && kind == meowrt.KindVow:
			kv = append(kv, interp.resultWord(), env.Get(resultName))
		case name == "self" && env.Has("self"):
			kv = append(kv, name, env.Get("self"))
		case params[name] && env.Has(name):
			kv = append(kv, name, env.Get(name))
		}
	}
	meowrt.Violated(kind, fn.Name, ast.ExprStringIn(e, interp.dialect), pos, kv...)
}

// checkTypedReturn holds a fully native-typed function to its declared return
// type, as the compiled program does when it unboxes the result: a `peek` with
// no matching arm, say, answers catnap, which an `int` function cannot return.
// A value that is not of that type is a defect, as it is there; a failure is
// passed through untouched.
func (interp *Interpreter) checkTypedReturn(fn *ast.FuncStmt, result meowrt.Value) meowrt.Value {
	if interp.typeInfo == nil {
		return result
	}
	// Only a top-level function has a typed signature in the compiled program; a
	// nested one is a boxed closure, and FuncTypes knows just the top-level
	// declarations — a nested `pick` must not be held to the outer `pick`'s type.
	if !interp.topLevelFuncs[fn] {
		return result
	}
	ft, ok := interp.typeInfo.FuncTypes[fn.Name]
	if !ok || !nativeSig(ft) {
		return result
	}
	// A failure it returns is its result, not a mismatch.
	if _, failed := meowrt.AsFurball(result); failed {
		return result
	}
	var f *meowrt.Furball
	switch rt := types.Unwrap(ft.Return).(type) {
	case types.NumType:
		return coerceSized(result, rt)
	case types.IntType:
		_, f = meowrt.TryAsInt(result)
	case types.ByteType:
		_, f = meowrt.TryAsByte(result)
	case types.FloatType:
		_, f = meowrt.TryAsFloat(result)
	case types.StringType:
		_, f = meowrt.TryAsString(result)
	case types.BoolType:
		_, f = meowrt.TryAsBool(result)
	}
	if f != nil {
		return meowrt.Defect("%s", f.Msg())
	}
	return result
}

func nativeSig(ft types.FuncType) bool {
	native := func(t types.Type) bool {
		switch types.Unwrap(t).(type) {
		case types.IntType, types.ByteType, types.FloatType, types.StringType, types.BoolType, types.NumType:
			return true
		}
		return false
	}
	if !native(ft.Return) {
		return false
	}
	for _, p := range ft.Params {
		if !native(p) {
			return false
		}
	}
	return true
}

func (interp *Interpreter) registerLearnMethods(ls *ast.LearnStmt) {
	for i := range ls.Methods {
		m := &ls.Methods[i]
		typeName := ls.TypeName
		method := m
		meowrt.RegisterMethod(typeName, method.Name, func(args ...meowrt.Value) meowrt.Value {
			site := meowrt.TakeSite()
			child := interp.globals.Child()
			if len(args) > 0 {
				child.Define("self", args[0])
			}
			for j, p := range method.Params {
				if j+1 < len(args) {
					child.Define(p.Name, args[j+1])
				} else {
					child.Define(p.Name, meowrt.NewNil())
				}
			}

			if f := interp.checkRequires(method, child, site); f != nil {
				return f
			}
			var result meowrt.Value
			func() {
				defer func() {
					if r := recover(); r != nil {
						if sig, ok := r.(returnSignal); ok {
							result = sig.Value
						} else {
							panic(r)
						}
					}
				}()
				interp.execBlock(method.Body, child)
			}()

			if result == nil {
				result = meowrt.NewNil()
			}
			if _, failed := meowrt.AsFurball(result); failed || len(method.Ensures) == 0 {
				return result
			}
			env := interp.globals.Child()
			if len(args) > 0 {
				env.Define("self", args[0])
			}
			for j, p := range method.Params {
				if j+1 < len(args) {
					env.Define(p.Name, args[j+1])
				}
			}
			env.Define(resultName, result)
			for _, e := range method.Ensures {
				if f := interp.contractFailure(e, env, func() {
					interp.violated(meowrt.KindVow, method, e, method.Pos().String(), env)
				}); f != nil {
					return f
				}
			}
			return result
		})
	}
}

// --- Expression Evaluation ---

func (interp *Interpreter) evalExpr(expr ast.Expr, env *Environment) meowrt.Value {
	interp.checkStep()
	switch e := expr.(type) {
	case *ast.IntLit:
		if v, ok := interp.sizedConst(e); ok {
			return v
		}
		return meowrt.NewInt(e.Value)
	case *ast.FloatLit:
		if v, ok := interp.sizedConst(e); ok {
			return v
		}
		return meowrt.NewFloat(e.Value)
	case *ast.StringLit:
		return meowrt.NewString(e.Value)
	case *ast.BoolLit:
		return meowrt.NewBool(e.Value)
	case *ast.NilLit:
		return meowrt.NewNil()
	case *ast.Ident:
		// A binding takes the name in value position, so it is asked first;
		// only a name nothing has bound reaches the builtin. A top-level
		// binding has the name before its line has run, too. The one
		// exception is a name the checker found naming a builtin: in Whisker
		// it has rewritten print to nya, and a binding the program calls nya
		// must not answer for it.
		if interp.typeInfo != nil && interp.typeInfo.BuiltinRefs[e] {
			if fn, ok := interp.builtinValue(e.Name); ok {
				return fn
			}
		}
		if !env.Has(e.Name) {
			if f, ok := interp.notYetBound(e.Name); ok {
				return f
			}
			if fn, ok := interp.builtinValue(e.Name); ok {
				return fn
			}
			if v, ok := interp.variantValue(e.Name); ok {
				return v
			}
		}
		return env.Get(e.Name)
	case *ast.SelfExpr:
		return env.Get("self")
	case *ast.ResultExpr:
		return env.Get(resultName)
	case *ast.UnaryExpr:
		return interp.evalUnary(e, env)
	case *ast.BinaryExpr:
		return interp.evalBinary(e, env)
	case *ast.CallExpr:
		return interp.evalCall(e, env)
	case *ast.LambdaExpr:
		return interp.evalLambda(e, env)
	case *ast.ListLit:
		return interp.evalList(e, env)
	case *ast.MapLit:
		return interp.evalMap(e, env)
	case *ast.IndexExpr:
		return interp.evalIndex(e, env)
	case *ast.MemberExpr:
		return interp.evalMember(e, env)
	case *ast.PipeExpr:
		return interp.evalPipe(e, env)
	case *ast.CatchExpr:
		return interp.evalCatch(e, env)
	case *ast.TryExpr:
		// x? is x; a failure it holds is returned from the function that
		// holds the ?, as bring would return it. At the top of the program
		// that function is the run itself, which Run ends with the failure.
		v := interp.evalExpr(e.X, env)
		if f, ok := v.(*meowrt.Furball); ok {
			panic(returnSignal{Value: f})
		}
		return v
	case *ast.MatchExpr:
		return interp.evalMatch(e, env)
	default:
		panic(meowrt.Defect("Hiss! unsupported expression: %T, nya~", expr))
	}
}

func (interp *Interpreter) evalUnary(e *ast.UnaryExpr, env *Environment) meowrt.Value {
	right := interp.evalExpr(e.Right, env)
	switch e.Op {
	case token.MINUS:
		return meowrt.Negate(right)
	case token.NOT:
		return meowrt.Not(right)
	default:
		panic(meowrt.Defect("Hiss! unsupported unary operator: %v, nya~", e.Op))
	}
}

func (interp *Interpreter) evalBinary(e *ast.BinaryExpr, env *Environment) meowrt.Value {
	// Short-circuit for AND/OR
	if e.Op == token.AND {
		left := interp.evalExpr(e.Left, env)
		if !left.IsTruthy() {
			return left
		}
		return interp.evalExpr(e.Right, env)
	}
	if e.Op == token.OR {
		left := interp.evalExpr(e.Left, env)
		if left.IsTruthy() {
			return left
		}
		return interp.evalExpr(e.Right, env)
	}

	left := interp.evalExpr(e.Left, env)
	right := interp.evalExpr(e.Right, env)

	switch e.Op {
	case token.PLUS:
		return meowrt.Add(left, right)
	case token.MINUS:
		return meowrt.Sub(left, right)
	case token.STAR:
		return meowrt.Mul(left, right)
	case token.SLASH:
		return meowrt.Div(left, right)
	case token.PERCENT:
		return meowrt.Mod(left, right)
	case token.EQ:
		return meowrt.Equal(left, right)
	case token.NEQ:
		return meowrt.NotEqual(left, right)
	case token.LT:
		return meowrt.LessThan(left, right)
	case token.GT:
		return meowrt.GreaterThan(left, right)
	case token.LTE:
		return meowrt.LessEqual(left, right)
	case token.GTE:
		return meowrt.GreaterEqual(left, right)
	default:
		panic(meowrt.Defect("Hiss! unsupported binary operator: %v, nya~", e.Op))
	}
}

// --- Builtin Helpers ---

// builtinValue answers with a builtin named rather than called, as the value
// it has to be for anything holding a function to take it.
//
// It forwards to the same dispatch table a call goes through, so the builtin
// held as a value is the builtin — the arity check and the wording of its
// failure are the ones a direct call gets, and there is no second reading of
// what the name means to drift out of step.
func (interp *Interpreter) builtinValue(name string) (*meowrt.Func, bool) {
	fn, ok := builtinTable[name]
	if !ok {
		return nil, false
	}
	return meowrt.NewFunc(name, func(args ...meowrt.Value) meowrt.Value {
		return fn(interp, args)
	}), true
}

func requireArgs(name string, args []meowrt.Value, count int) {
	if len(args) != count {
		failArity(name, count, len(args))
	}
}

// builtinFn is what a builtin name does. The interpreter is handed along so
// that the few builtins with something to say — nya writes to the run's
// captured output — can reach it; the rest ignore it.
type builtinFn func(interp *Interpreter, args []meowrt.Value) meowrt.Value

// builtinTable is every function a program can use without a nab, keyed by the
// name it is written under.
//
// It is read off the one table in pkg/builtins, which names the runtime
// function each builtin is — the same function a compiled program calls — and
// how many arguments it takes. Only the few builtins with something of the
// interpreter's own to do are written here: nya writes to the run's captured
// output, and scram leaves by panicking.
//
// The assertions are the very functions the compiled path calls, rather than
// a second reading of what they ought to mean: an assertion that fails answers
// with a Furball carrying the message `meow test` would print after FAIL. The
// playground has no test harness to report into, so that Furball is left to
// propagate like any other.
//
// seed is the runtime's own function too, so that an argument which failed is
// passed on the way codegen passes it on (#151).
var builtinTable = func() map[string]builtinFn {
	table := make(map[string]builtinFn)
	for _, name := range builtins.Names() {
		b, _ := builtins.Lookup(name)
		table[name] = fromTable(b)
	}
	table["nya"] = func(interp *Interpreter, args []meowrt.Value) meowrt.Value {
		return interp.builtinNya(args)
	}
	table["scram"] = func(_ *Interpreter, args []meowrt.Value) meowrt.Value {
		code, fb := meowrt.ScramCode(args...)
		if fb != nil {
			return fb
		}
		panic(meowrt.ScramSignal{Code: code})
	}
	return table
}()

// fromTable wraps a builtin's runtime function, checking a fixed count before
// it is handed its arguments. A variadic builtin decides for itself.
func fromTable(b builtins.Builtin) builtinFn {
	return func(_ *Interpreter, args []meowrt.Value) meowrt.Value {
		if b.Arity != builtins.Variadic {
			requireArgs(b.Name, args, b.Arity)
		}
		return b.Run(args...)
	}
}

func (interp *Interpreter) dispatchBuiltin(name string, args []meowrt.Value) (meowrt.Value, bool) {
	fn, ok := builtinTable[name]
	if !ok {
		return nil, false
	}
	return fn(interp, args), true
}

// --- Call Expression ---

func (interp *Interpreter) evalCall(e *ast.CallExpr, env *Environment) meowrt.Value {
	if target, ok := interp.conversion(e); ok {
		return interp.evalConversion(e, target, env)
	}
	// Handle member calls (method dispatch and stdlib)
	if member, ok := e.Fn.(*ast.MemberExpr); ok {
		return interp.evalMemberCall(member, e.Args, env)
	}

	// Evaluate arguments
	args := make([]meowrt.Value, len(e.Args))
	for i, a := range e.Args {
		args[i] = interp.evalExpr(a, env)
	}

	// A bare name here is resolved in one place, the same place a bare name
	// piped into is resolved. Two copies of that question is what let the
	// backends drift: the pipe's copy read the name as a variable and so could
	// not see a builtin at all.
	if ident, ok := e.Fn.(*ast.Ident); ok {
		interp.noteSite(ident, len(args))
		return interp.evalCallByName(ident, args, env)
	}

	// First-class function call (e.g. variable holding a Func)
	//
	// A callee that evaluated to a Furball is handed on, as the compiled
	// program's meow.Call does, rather than refused as something that cannot
	// be called: `[later][0]()` reached before `nyan later` has run has to say
	// that later is not bound yet, on both backends (#161).
	fnVal := interp.evalExpr(e.Fn, env)
	if f, ok := fnVal.(*meowrt.Furball); ok {
		return f
	}
	if fn, ok := fnVal.(*meowrt.Func); ok {
		return meowrt.Call(fn, args...)
	}
	return failNotCallable(fnVal)
}

// noteSite tells a function with a precondition where it is called from, now
// that the arguments are worked out, to report it if the call breaks it. It is
// the position of the name the call is written with, which is where the
// compiled program notes it too. A call that supplies fewer arguments than the
// function takes is a partial application: the function is not entered, and it
// is completed by a call through a function value, which is reported at the
// statement it is in.
func (interp *Interpreter) noteSite(ident *ast.Ident, nargs int) {
	if fn, has := interp.funcDefs[ident.Name]; has && len(fn.Requires) > 0 && nargs >= len(fn.Params) {
		meowrt.NoteSite(ident.Pos().String())
	}
}

func (interp *Interpreter) evalMemberCall(member *ast.MemberExpr, rawArgs []ast.Expr, env *Environment) meowrt.Value {
	// The receiver is worked out before the arguments, as the compiled program
	// does.
	obj := interp.evalExpr(member.Object, env)
	args := make([]meowrt.Value, len(rawArgs))
	for i, a := range rawArgs {
		args[i] = interp.evalExpr(a, env)
	}

	// Method dispatch via registry
	if k, ok := obj.(*meowrt.Kitty); ok {
		if meowrt.HasMethod(k, member.Member) {
			return meowrt.DispatchMethod(obj, member.Member, args...)
		}
		// Kitty field that is a function
		field := k.GetField(member.Member)
		if fn, ok := field.(*meowrt.Func); ok {
			return meowrt.Call(fn, args...)
		}
		return failMemberNotCallable(k.TypeName, member.Member)
	}

	return failNoMethod(member.Member, obj)
}

// --- Lambda ---

func (interp *Interpreter) evalLambda(e *ast.LambdaExpr, env *Environment) meowrt.Value {
	captured := env
	arity := len(e.Params)
	evalWithArgs := func(args []meowrt.Value) meowrt.Value {
		child := captured.Child()
		for i, p := range e.Params {
			if i < len(args) {
				child.Define(p.Name, args[i])
			} else {
				child.Define(p.Name, meowrt.NewNil())
			}
		}
		if e.Block == nil {
			return interp.evalLambdaExpr(e.Body, child)
		}
		return interp.evalLambdaBlock(e.Block, child)
	}
	return meowrt.NewFuncWithArity("lambda", arity, func(args ...meowrt.Value) meowrt.Value {
		if len(args) < arity {
			return meowrt.PartialApply(
				meowrt.NewFuncWithArity("lambda", arity, func(allArgs ...meowrt.Value) meowrt.Value {
					return evalWithArgs(allArgs)
				}),
				args...,
			)
		}
		return evalWithArgs(args)
	})
}

// evalLambdaExpr runs a lambda whose body is one expression. A `?` in it
// returns from the lambda.
func (interp *Interpreter) evalLambdaExpr(body ast.Expr, env *Environment) (result meowrt.Value) {
	defer func() {
		if r := recover(); r != nil {
			sig, ok := r.(returnSignal)
			if !ok {
				panic(r)
			}
			result = sig.Value
		}
	}()
	return interp.evalExpr(body, env)
}

// evalLambdaBlock runs a block-bodied lambda. A trailing expression statement
// is the result, mirroring the single-expression form; otherwise the value is
// whatever `bring` returned, or catnap.
func (interp *Interpreter) evalLambdaBlock(stmts []ast.Stmt, env *Environment) meowrt.Value {
	var result meowrt.Value
	func() {
		defer func() {
			if r := recover(); r != nil {
				sig, ok := r.(returnSignal)
				if !ok {
					panic(r)
				}
				result = sig.Value
			}
		}()
		for i, stmt := range stmts {
			if exprStmt, ok := stmt.(*ast.ExprStmt); ok && i == len(stmts)-1 {
				if pos := exprStmt.Pos(); pos.Line != 0 {
					meowrt.Here(pos.String())
				}
				result = interp.evalExpr(exprStmt.Expr, env)
				return
			}
			interp.execStmt(stmt, env)
		}
	}()

	if result != nil {
		return result
	}
	return meowrt.NewNil()
}

// --- Collections ---

func (interp *Interpreter) evalList(e *ast.ListLit, env *Environment) meowrt.Value {
	items := make([]meowrt.Value, len(e.Items))
	for i, item := range e.Items {
		items[i] = interp.evalExpr(item, env)
	}
	return meowrt.NewList(items...)
}

func (interp *Interpreter) evalMap(e *ast.MapLit, env *Environment) meowrt.Value {
	items := make(map[string]meowrt.Value, len(e.Keys))
	for i := range e.Keys {
		key := interp.evalExpr(e.Keys[i], env)
		val := interp.evalExpr(e.Vals[i], env)
		items[meowrt.AsString(key)] = val
	}
	return meowrt.NewMap(items)
}

func (interp *Interpreter) evalIndex(e *ast.IndexExpr, env *Environment) meowrt.Value {
	left := interp.evalExpr(e.Left, env)
	index := interp.evalExpr(e.Index, env)

	return meowrt.Index(left, index)
}

// --- Member Access ---

func (interp *Interpreter) evalMember(e *ast.MemberExpr, env *Environment) meowrt.Value {
	obj := interp.evalExpr(e.Object, env)
	// A member read rather than called is the same question in both backends,
	// so it is the same answer: what a kitty holds, or the method bound to it.
	return meowrt.GetMember(obj, e.Member)
}

// --- Pipe ---

func (interp *Interpreter) evalPipe(e *ast.PipeExpr, env *Environment) meowrt.Value {
	left := interp.evalExpr(e.Left, env)

	// x |=| f(y) → f(x, y)
	if call, ok := e.Right.(*ast.CallExpr); ok {
		// `"42" |> int()` converts the piped value.
		if target, ok := interp.conversion(call); ok {
			if len(call.Args) != 0 {
				return meowrt.NewFurball("Hiss! a conversion takes one argument, nya~")
			}
			return convertTo(left, target)
		}
		args := make([]meowrt.Value, 0, len(call.Args)+1)
		args = append(args, left)
		for _, a := range call.Args {
			args = append(args, interp.evalExpr(a, env))
		}

		// Handle member call
		if member, ok := call.Fn.(*ast.MemberExpr); ok {
			obj := interp.evalExpr(member.Object, env)
			if k, ok := obj.(*meowrt.Kitty); ok {
				if meowrt.HasMethod(k, member.Member) {
					return meowrt.DispatchMethod(obj, member.Member, args...)
				}
			}
		}

		// Handle ident call
		if ident, ok := call.Fn.(*ast.Ident); ok {
			interp.noteSite(ident, len(args))
			return interp.evalCallByName(ident, args, env)
		}

		// A Furball target is handed on, as evalCall does.
		fnVal := interp.evalExpr(call.Fn, env)
		if f, ok := fnVal.(*meowrt.Furball); ok {
			return f
		}
		if fn, ok := fnVal.(*meowrt.Func); ok {
			return meowrt.Call(fn, args...)
		}
		panic(meowrt.Defect("Hiss! pipe target is not callable, nya~"))
	}

	// x |=| f → f(x).
	//
	// A bare name here is resolved the way a name in a call position is, not as
	// a variable read: a builtin is a builtin whether it is called or piped
	// into, and so is a kitty or collar constructor. Reading it as a variable
	// is what made `nums |=| nya` — the form the tutorial teaches throughout —
	// die with "undefined variable nya", because a builtin lives in the call
	// dispatch and never in the environment.
	if ident, ok := e.Right.(*ast.Ident); ok {
		interp.noteSite(ident, 1)
		return interp.evalCallByName(ident, []meowrt.Value{left}, env)
	}

	// A Furball target is handed on, as evalCall does.
	fnVal := interp.evalExpr(e.Right, env)
	if f, ok := fnVal.(*meowrt.Furball); ok {
		return f
	}
	if fn, ok := fnVal.(*meowrt.Func); ok {
		return meowrt.Call(fn, left)
	}
	return failNotCallable(fnVal)
}

func (interp *Interpreter) evalCallByName(ident *ast.Ident, args []meowrt.Value, env *Environment) meowrt.Value {
	name := ident.Name

	// A name a binding has taken over reaches that binding, and neither the
	// builtin nor the constructor it is named after. Both backends used to
	// answer from their own tables first, leaving `nyan upper = paw(s) {...}`
	// unreachable (#154); the checker settles it once, in the scope the call
	// was written in, and codegen reads the same answer.
	if interp.typeInfo == nil || !interp.typeInfo.TakenByBinding[ident] {
		if val, ok := interp.dispatchBuiltin(name, args); ok {
			return val
		}

		// Kitty constructor
		if ks, ok := interp.kittyDefs[name]; ok {
			return interp.construct(ks, args)
		}

		// Collar constructor
		if _, ok := interp.collarDefs[name]; ok {
			return meowrt.NewKitty(name, []string{"value"}, args...)
		}
	}

	if env.Has(name) {
		fnVal := env.Get(name)
		if fn, ok := fnVal.(*meowrt.Func); ok {
			return meowrt.Call(fn, args...)
		}
		return failNotCallable(fnVal)
	}

	if f, ok := interp.notYetBound(name); ok {
		return f
	}

	return failUndefinedFunc(name)
}

// notYetBound answers a name that a top-level `nyan` binds but that has not
// been bound yet, because the program reached it before the binding's line
// ran — from a function called too early, or from the top level above it.
//
// The name is defined, further down, so saying it is undefined sent the reader
// looking for a missing declaration rather than at the order of the lines, and
// a call said "undefined function" where the compiled program said "undefined
// variable" (#161). The compiled program starts every top-level binding as
// this Furball, so it is a value here too, one `~>` can catch.
//
// It is asked only once the environment has nothing under the name: anything
// bound in the meantime, at any depth, is what the name reaches.
func (interp *Interpreter) notYetBound(name string) (meowrt.Value, bool) {
	if !interp.topLevelBindings[name] {
		return nil, false
	}
	return meowrt.Defect("Hiss! %s is used before it is bound, nya~", name), true
}

// --- Catch ---

func (interp *Interpreter) evalCatch(e *ast.CatchExpr, env *Environment) meowrt.Value {
	left := interp.evalExpr(e.Left, env)
	// `x catch e { ... }` calls the handler with the error. `x catch value`
	// yields the value as it stands: a function there is not called.
	if e.Handler != nil {
		return meowrt.RecoverWith(left, interp.evalExpr(e.Handler, env))
	}
	return meowrt.Recover(left, interp.evalExpr(e.Right, env))
}

// --- Pattern Match ---

func (interp *Interpreter) evalMatch(e *ast.MatchExpr, env *Environment) meowrt.Value {
	subject := interp.evalExpr(e.Subject, env)
	for _, arm := range e.Arms {
		// An arm's bindings belong to that arm alone.
		armEnv := env
		if len(ast.PatternBindings(arm.Pattern)) > 0 {
			armEnv = env.Child()
		}
		if !interp.matchPattern(subject, arm.Pattern, armEnv) {
			continue
		}
		if arm.Guard != nil && !interp.evalExpr(arm.Guard, armEnv).IsTruthy() {
			continue
		}
		return interp.evalExpr(arm.Body, armEnv)
	}
	return meowrt.NewNil()
}

// matchPattern tests subject against a pattern, defining what the pattern
// binds in env as it goes.
func (interp *Interpreter) matchPattern(subject meowrt.Value, pattern ast.Pattern, env *Environment) bool {
	switch p := pattern.(type) {
	case *ast.WildcardPattern:
		return true
	case *ast.BindPattern:
		env.Define(p.Name, subject)
		return true
	case *ast.LiteralPattern:
		patternVal := interp.evalExpr(p.Value, env)
		return meowrt.MatchValue(subject, patternVal)
	case *ast.RangePattern:
		return meowrt.MatchRangeValue(subject, interp.evalExpr(p.Low, env), interp.evalExpr(p.High, env))
	case *ast.ConstructorPattern:
		if !meowrt.MatchConstructor(subject, p.Name, len(p.Args)) {
			return false
		}
		for i, a := range p.Args {
			if !interp.matchPattern(meowrt.ConstructorField(subject, i), a, env) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// construct builds a kitty, or a variant of a sum kitty, from its arguments.
func (interp *Interpreter) construct(ks *ast.KittyStmt, args []meowrt.Value) meowrt.Value {
	fieldNames := make([]string, len(ks.Fields))
	for i, f := range ks.Fields {
		fieldNames[i] = f.Name
	}
	if sum, ok := interp.variantSum[ks.Name]; ok {
		return meowrt.NewVariant(sum, ks.Name, fieldNames, args...)
	}
	return meowrt.NewKitty(ks.Name, fieldNames, args...)
}

// variantValue answers a variant named rather than called: one with no fields
// is the value itself, and one with fields is the function that builds it.
func (interp *Interpreter) variantValue(name string) (meowrt.Value, bool) {
	if _, ok := interp.variantSum[name]; !ok {
		return nil, false
	}
	ks := interp.kittyDefs[name]
	if len(ks.Fields) == 0 {
		return interp.construct(ks, nil), true
	}
	return meowrt.NewFuncWithArity(name, len(ks.Fields), func(args ...meowrt.Value) meowrt.Value {
		return interp.construct(ks, args)
	}), true
}

// --- Builtin nya (output capture) ---

func (interp *Interpreter) builtinNya(args []meowrt.Value) meowrt.Value {
	parts := make([]string, len(args))
	for i, v := range args {
		parts[i] = v.String()
	}
	for i, p := range parts {
		if i > 0 {
			fmt.Fprint(interp.output, " ")
		}
		fmt.Fprint(interp.output, p)
	}
	fmt.Fprintln(interp.output)
	return meowrt.NewNil()
}

// execWhile runs the conditional form of purr.
//
// The condition is checked for failure rather than only for truthiness: read as
// a plain truthiness test a Furball is false, which would end the loop quietly
// and let the program carry on as though the condition had stopped holding.
func (interp *Interpreter) execWhile(s *ast.WhileStmt, env *Environment) {
	for {
		interp.checkStep()
		cond := interp.evalExpr(s.Cond, env)
		if !cond.IsTruthy() {
			return
		}
		if interp.runLoopBody(s.Body, env.Child()) {
			return
		}
	}
}

// runLoopBody runs one turn of a loop, reporting whether the loop should stop.
//
// bolt and slink are raised where they are written, so this is where they are
// caught — the same shape as bring, which the enclosing function catches.
func (interp *Interpreter) runLoopBody(stmts []ast.Stmt, env *Environment) (stop bool) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		switch r.(type) {
		case boltSignal:
			stop = true
		case slinkSignal:
			// This turn is over; the next one starts as usual.
		default:
			panic(r)
		}
	}()
	interp.execBlock(stmts, env)
	return false
}

// importAsWritten says an import back the way its dialect writes it: meow's
// `nab go "path" tag name`, Whisker's `import go name "path"`.
func (interp *Interpreter) importAsWritten(s *ast.FetchStmt, spec string) string {
	if interp.dialect != nil && interp.dialect != dialect.Meow {
		what := "import "
		if s.Go {
			what += "go "
		}
		if s.Alias != "" {
			what += s.Alias + " "
		}
		return what + fmt.Sprintf("%q", spec)
	}
	what := fmt.Sprintf("nab %q", spec)
	if s.Go {
		what = fmt.Sprintf("nab go %q", spec)
	}
	if s.Alias != "" {
		what += fmt.Sprintf(" tag %s", s.Alias)
	}
	return what
}

// The failures below are kept out of the callers on purpose: a call frame that
// carries the arguments of a message is larger for every call made, and the
// depth limit counts on frames being small.

//go:noinline
func failNotCallable(v meowrt.Value) meowrt.Value {
	return meowrt.Defect("Hiss! %s is not callable, nya~", v.Type())
}

//go:noinline
func failMemberNotCallable(typeName, member string) meowrt.Value {
	return meowrt.Defect("Hiss! %s.%s is not callable, nya~", typeName, member)
}

//go:noinline
func failNoMethod(member string, obj meowrt.Value) meowrt.Value {
	return meowrt.Defect("Hiss! cannot call method %s on %s, nya~", member, obj.Type())
}

//go:noinline
func failUndefinedFunc(name string) meowrt.Value {
	return meowrt.Defect("Hiss! undefined function %s, nya~", name)
}

//go:noinline
func failArity(name string, want, got int) {
	meowrt.Defect("Hiss! %s requires %d argument(s), got %d, nya~", name, want, got)
}
