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
	os.Exit(runVerify(args, os.Stdout, os.Stderr))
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
// unless a function has a counterexample or the solver could not decide.
func runVerify(args []string, stdout, stderr io.Writer) int {
	timeout := verify.DefaultTimeout
	var patterns []string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-timeout":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "Hiss! -timeout needs a value, nya~")
				return 1
			}
			i++
			t, err := parseTimeout(args[i])
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			timeout = t
		case strings.HasPrefix(args[i], "-timeout="):
			t, err := parseTimeout(strings.TrimPrefix(args[i], "-timeout="))
			if err != nil {
				fmt.Fprintln(stderr, err)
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
		fmt.Fprintln(stderr, err)
		return 1
	}

	files, err := resolveLintPaths(patterns)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if len(files) == 0 {
		fmt.Fprintln(stderr, say("Hiss! No .nyan files found, nya~"))
		return 1
	}

	status := 0
	verified := 0
	for _, f := range files {
		source, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintf(stderr, "Hiss! Cannot read %s, nya~: %v\n", f, err)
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
		info, terrs := checker.NewWithDialect(d).Check(prog)
		if len(terrs) > 0 {
			for _, e := range terrs {
				fmt.Fprintln(stderr, e)
			}
			status = 1
			continue
		}
		for _, stmt := range prog.Stmts {
			fn, ok := stmt.(*ast.FuncStmt)
			if !ok || !fn.Pure || (len(fn.Requires) == 0 && len(fn.Ensures) == 0) {
				continue
			}
			verified++
			v, err := verify.Translate(prog, info, fn)
			var unsupported *verify.Unsupported
			if errors.As(err, &unsupported) {
				fmt.Fprintf(stdout, "skipped: %s (%s)\n", fn.Name, unsupported.Reason)
				continue
			}
			if err != nil {
				fmt.Fprintln(stderr, err)
				status = 1
				continue
			}
			rep, err := verify.Run(v, z3, timeout)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			switch rep.Status {
			case verify.Proved:
				fmt.Fprintf(stdout, "proved: %s\n", rep.Func)
			case verify.Counterexample:
				fmt.Fprintf(stdout, "counterexample: %s (%s)\n  breaks: %s\n", rep.Func, rep.Detail, rep.Violates)
				status = 1
			default:
				fmt.Fprintf(stdout, "unknown: %s (%s)\n", rep.Func, rep.Detail)
				status = 1
			}
		}
	}
	if verified == 0 {
		fmt.Fprintln(stdout, "No functions to verify: a function needs to be pure and to have a contract, nya~")
	}
	return status
}
