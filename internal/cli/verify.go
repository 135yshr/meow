package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/verify"
)

func runVerifyCommand(args []string) {
	os.Exit(runVerify(args, outOut, errOut))
}

// parseTimeout reads -timeout: a Go duration (10s, 500ms) or a bare number of
// seconds.
func parseTimeout(s string) (time.Duration, error) {
	if n, err := strconv.ParseFloat(s, 64); err == nil {
		s = strconv.FormatFloat(n, 'f', -1, 64) + "s"
	}
	dur, err := time.ParseDuration(s)
	if err != nil || dur <= 0 {
		return 0, fmt.Errorf("Hiss! -timeout must be a positive duration such as 10s, got %q, nya~", s)
	}
	return dur, nil
}

// runVerify proves, for each pure function that has a contract, that no input
// breaks it, by handing its SMT-LIB form to z3. It answers the exit status: 0
// unless a function has a counterexample or the solver could not decide. With
// -strict, every pure function is verified, not only those with a contract: one
// with none is proved for its divisions and for the requires of what it calls.
// A skipped (not translated, so not proved) function with a contract is a
// failure too under -strict; one without a contract is only reported.
func runVerify(args []string, stdout, stderr io.Writer) int {
	timeout := verify.DefaultTimeout
	strict := false
	var patterns []string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-strict":
			strict = true
		case args[i] == "-timeout":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "Hiss! -timeout needs a value, nya~")
				return 1
			}
			i++
			t, err := parseTimeout(args[i])
			if err != nil {
				report(stderr, err)
				return 1
			}
			timeout = t
		case strings.HasPrefix(args[i], "-timeout="):
			t, err := parseTimeout(strings.TrimPrefix(args[i], "-timeout="))
			if err != nil {
				report(stderr, err)
				return 1
			}
			timeout = t
		case strings.HasPrefix(args[i], "-"):
			fmt.Fprintf(stderr, "Hiss! Unknown flag for verify: %s, nya~\n", args[i])
			return 1
		default:
			patterns = append(patterns, args[i])
		}
	}

	z3, err := verify.FindSolver()
	if err != nil {
		report(stderr, err)
		return 1
	}

	files, err := resolveLintPaths(patterns)
	if err != nil {
		report(stderr, err)
		return 1
	}
	if len(files) == 0 {
		fmt.Fprintln(stderr, say("Hiss! No .nyan files found, nya~"))
		return 1
	}

	status := 0
	verified := 0
	refused := false
	for _, f := range files {
		source, err := os.ReadFile(f)
		if err != nil {
			cannotRead(stderr, f, err)
			return 1
		}
		checkSource(f)
		prog, perrs := parseFile(string(source), f)
		if len(perrs) > 0 {
			for _, e := range perrs {
				fmt.Fprintln(stderr, e)
			}
			status = 1
			continue
		}
		var opts []checker.Option
		if strict {
			opts = append(opts, checker.WithStrict())
		}
		info, terrs := checker.NewWithDialect(d, opts...).Check(prog)
		if len(terrs) > 0 {
			for _, e := range terrs {
				fmt.Fprintln(stderr, e)
			}
			status = 1
			continue
		}
		var order []*ast.FuncStmt
		for _, stmt := range prog.Stmts {
			fn, ok := stmt.(*ast.FuncStmt)
			if ok && !fn.Effect && (strict || hasContract(fn)) {
				order = append(order, fn)
			}
		}
		verified += len(order)
		outcomes, fatal := verifyAll(prog, info, order, z3, timeout)
		if fatal != nil {
			fmt.Fprintln(stderr, fatal)
			return 1
		}
		for _, fn := range order {
			o := outcomes[fn.Name]
			switch {
			case o.err != nil:
				fmt.Fprintln(stderr, o.err)
				status = 1
			case o.skipped != "":
				fmt.Fprintf(stdout, "skipped: %s (%s)\n", fn.Name, o.skipped)
				// A function with no contract has nothing that a skip would
				// leave unproved, so its skip is only reported.
				if strict && hasContract(fn) {
					status = 1
					refused = true
				}
			case o.rep.Status == verify.Proved:
				fmt.Fprintf(stdout, "proved: %s\n", fn.Name)
			case o.rep.Status == verify.Counterexample:
				fmt.Fprintf(stdout, "counterexample: %s (%s)\n  breaks: %s\n", fn.Name, o.rep.Detail, o.rep.Violates)
				status = 1
			default:
				fmt.Fprintf(stdout, "unknown: %s (%s)\n", fn.Name, o.rep.Detail)
				status = 1
			}
		}
	}
	if verified == 0 {
		if strict {
			fmt.Fprintln(stdout, "No functions to verify: a function needs to be pure, nya~")
		} else {
			fmt.Fprintln(stdout, "No functions to verify: a function needs to be pure and to have a contract, nya~")
		}
	}
	if refused {
		fmt.Fprintln(stderr, say("Hiss! -strict refuses the skipped functions, they were not proved, nya~"))
	}
	return status
}

// hasContract reports whether fn states a requires or an ensures clause.
func hasContract(fn *ast.FuncStmt) bool {
	return len(fn.Requires) > 0 || len(fn.Ensures) > 0
}

// outcome is what became of one function.
type outcome struct {
	rep     verify.Report
	skipped string // the reason, when the function is out of scope
	err     error
}

// verifyAll verifies each function of a file. A proof takes the `ensures` of the
// functions it calls on trust, so it only stands if theirs do: a function whose
// callee was skipped, disproved, undecided, or is part of a cycle of such
// assumptions is not reported as proved, but as unknown, saying which. The error
// is one that stops the whole run.
func verifyAll(prog *ast.Program, info *checker.TypeInfo, order []*ast.FuncStmt, z3 string, timeout time.Duration) (map[string]*outcome, error) {
	// A callee is looked up among every pure function, not only those with a
	// contract: one with none is verified too, for what it divides by and the
	// contracts it calls, before a caller may rely on it.
	byName := map[string]*ast.FuncStmt{}
	for _, stmt := range prog.Stmts {
		if fn, ok := stmt.(*ast.FuncStmt); ok && !fn.Effect {
			byName[fn.Name] = fn
		}
	}
	done := map[string]*outcome{}
	visiting := map[string]bool{}
	var fatal error
	var resolve func(fn *ast.FuncStmt) *outcome
	resolve = func(fn *ast.FuncStmt) *outcome {
		if o, ok := done[fn.Name]; ok {
			return o
		}
		visiting[fn.Name] = true
		defer func() { visiting[fn.Name] = false }()
		o := &outcome{}
		done[fn.Name] = o
		v, err := verify.Translate(prog, info, fn)
		var unsupported *verify.Unsupported
		switch {
		case errors.As(err, &unsupported):
			o.skipped = unsupported.Reason
			return o
		case err != nil:
			o.err = err
			return o
		}
		rep, err := verify.Run(v, z3, timeout)
		if err != nil {
			fatal = err
			return o
		}
		o.rep = rep
		if rep.Status != verify.Proved {
			return o
		}
		for _, callee := range v.Calls {
			cf, ok := byName[callee]
			var reason string
			switch {
			case !ok:
				continue
			case visiting[callee]:
				reason = fmt.Sprintf("it and %s each rest on the other's contract", callee)
			default:
				if c := resolve(cf); c.err != nil || c.skipped != "" || c.rep.Status != verify.Proved {
					reason = fmt.Sprintf("it relies on the contract of %s, which is not proved", callee)
				}
			}
			if reason != "" {
				o.rep = verify.Report{Func: fn.Name, Status: verify.Unknown, Detail: reason}
				break
			}
		}
		return o
	}
	for _, fn := range order {
		resolve(fn)
	}
	return done, fatal
}
