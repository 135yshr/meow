package verify

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/big"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Status is what became of verifying one function.
type Status string

const (
	// Proved: no input breaks the contract.
	Proved Status = "proved"
	// Counterexample: the solver found an input that does.
	Counterexample Status = "counterexample"
	// Unknown: the solver gave no answer, or not in time.
	Unknown Status = "unknown"
	// Skipped: the function is outside what is translated.
	Skipped Status = "skipped"
)

// Report is the outcome for one function.
type Report struct {
	Func   string
	Status Status
	// Detail is, for a counterexample, the input that breaks the contract
	// (`x = -9223372036854775808`); for unknown and skipped, the reason.
	Detail string
	// Violates says which obligation the counterexample breaks.
	Violates string
}

// DefaultTimeout is how long the solver is given for each obligation.
const DefaultTimeout = 10 * time.Second

// ErrNoSolver is returned when z3 cannot be found.
var ErrNoSolver = errors.New("Hiss! z3 was not found on your PATH, nya~\n" +
	"  verify needs the z3 solver. Install it, then try again:\n" +
	"    macOS:           brew install z3\n" +
	"    Debian, Ubuntu:  apt install z3\n" +
	"    anywhere:        pip install z3-solver")

// FindSolver looks z3 up on the PATH.
func FindSolver() (string, error) {
	path, err := exec.LookPath("z3")
	if err != nil {
		return "", ErrNoSolver
	}
	return path, nil
}

// Run puts every obligation of v to the solver at z3, each given at most
// timeout. The function is proved when every obligation is unsatisfiable; a
// satisfiable one is a counterexample, and the model is read back as the
// parameters' values.
func Run(v *Verification, z3 string, timeout time.Duration) (Report, error) {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	rep := Report{Func: v.Func, Status: Proved}
	for _, o := range v.Obligations {
		verdict, model, err := solve(z3, o.Script, v.Params, timeout)
		if err != nil {
			return Report{}, err
		}
		switch verdict {
		case "unsat":
		case "sat":
			for _, p := range v.Params {
				if _, ok := model[p.Sym]; !ok {
					return Report{Func: v.Func, Status: Unknown, Violates: o.Description,
						Detail: "the solver found a violation but did not give a complete input for it"}, nil
				}
			}
			if len(v.Calls) > 0 {
				// The solver was given what the callees promise, not what they
				// do, so the input it found may make a callee do something it
				// never does.
				return Report{Func: v.Func, Status: Unknown, Violates: o.Description,
					Detail: fmt.Sprintf("the solver found %s, but it relies on the contract of %s and not on what it does, so this may not be a real counterexample",
						formatModel(v.Params, model), strings.Join(v.Calls, ", "))}, nil
			}
			return Report{Func: v.Func, Status: Counterexample, Detail: formatModel(v.Params, model), Violates: o.Description}, nil
		default:
			if rep.Status == Proved {
				rep = Report{Func: v.Func, Status: Unknown, Violates: o.Description,
					Detail: fmt.Sprintf("the solver did not answer within %s", timeout)}
				if verdict != "timeout" {
					rep.Detail = "the solver answered unknown"
				}
			}
		}
	}
	return rep, nil
}

func solve(z3, script string, params []Param, timeout time.Duration) (verdict string, model map[string]string, err error) {
	var sb strings.Builder
	sb.WriteString(script)
	if len(params) > 0 {
		syms := make([]string, len(params))
		for i, p := range params {
			syms[i] = p.Sym
		}
		fmt.Fprintf(&sb, "(get-value (%s))\n", strings.Join(syms, " "))
	}
	// z3 stops itself at -t, in milliseconds; the context is the backstop for a
	// solver that does not.
	ctx, cancel := context.WithTimeout(context.Background(), timeout+2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, z3, fmt.Sprintf("-t:%d", timeout.Milliseconds()), "-in")
	cmd.Stdin = strings.NewReader(sb.String())
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	runErr := cmd.Run()
	text := out.String()
	first, rest, _ := strings.Cut(strings.TrimSpace(text), "\n")
	first = strings.TrimSpace(first)
	switch first {
	case "sat", "unsat", "unknown", "timeout":
		return first, parseModel(rest), nil
	}
	if ctx.Err() != nil {
		return "timeout", nil, nil
	}
	if runErr != nil || strings.Contains(text, "error") {
		return "", nil, fmt.Errorf("Hiss! z3 could not read the script, nya~: %s", strings.TrimSpace(text))
	}
	return "unknown", nil, nil
}

var valueRe = regexp.MustCompile(`\(\s*([^\s()]+)\s+(#x[0-9a-fA-F]+|#b[01]+|true|false)\s*\)`)

// parseModel reads z3's `((x #x...) (y #b...))` into symbol → literal.
func parseModel(text string) map[string]string {
	m := map[string]string{}
	for _, g := range valueRe.FindAllStringSubmatch(text, -1) {
		m[g[1]] = g[2]
	}
	return m
}

// formatModel writes a counterexample's parameters as `x = 1, y = -2`, each
// value read as signed or unsigned the way its type is.
func formatModel(params []Param, model map[string]string) string {
	parts := make([]string, 0, len(params))
	for _, p := range params {
		lit, ok := model[p.Sym]
		if !ok {
			// z3 leaves out a value that does not matter: any will do.
			lit = "#x0"
		}
		parts = append(parts, fmt.Sprintf("%s = %s", p.Name, decode(lit, p)))
	}
	return strings.Join(parts, ", ")
}

func decode(lit string, p Param) string {
	if lit == "true" || lit == "false" {
		return lit
	}
	n := new(big.Int)
	switch {
	case strings.HasPrefix(lit, "#x"):
		n.SetString(lit[2:], 16)
	case strings.HasPrefix(lit, "#b"):
		n.SetString(lit[2:], 2)
	}
	if p.Signed && p.Bits > 0 && n.Bit(int(p.Bits)-1) == 1 {
		n.Sub(n, new(big.Int).Lsh(big.NewInt(1), uint(p.Bits)))
	}
	return n.String()
}
